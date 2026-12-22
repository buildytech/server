package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/export/laravelgo"
	"github.com/buildytech/server/internal/export/vitesvelte"
	"github.com/buildytech/server/internal/httpapi"
	"github.com/buildytech/server/internal/mcp"
	"github.com/buildytech/server/internal/media"
	"github.com/buildytech/server/internal/provider"
	"github.com/buildytech/server/internal/runtime"
	"github.com/buildytech/server/internal/secrets"
	"github.com/buildytech/server/internal/service"
	"github.com/buildytech/server/internal/store"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "serve":
		if err := runServe(os.Args[2:]); err != nil {
			log.Fatalf("buildy-server: %v", err)
		}
	case "version":
		fmt.Println("buildy-server " + httpapi.Version)
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: buildy-server <serve|version> [flags]")
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	listen := fs.String("listen", "127.0.0.1:18150", "HTTP listen address")
	dataDir := fs.String("data-dir", "./data", "Directory for durable project and media storage (empty for in-memory)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var projStore store.ProjectStore
	var mediaStore media.MediaStore
	if *dataDir == "" {
		projStore = store.NewMemoryStore()
		mediaStore = media.NewMemoryStore()
	} else {
		var err error
		projStore, err = store.NewDiskStore(filepath.Join(*dataDir, "projects"))
		if err != nil {
			return err
		}
		mediaStore, err = media.NewDiskStore(filepath.Join(*dataDir, "media"))
		if err != nil {
			return err
		}
	}

	ctx := context.Background()
	gate := entity.NewGate()
	cat := catalog.NewDefaultRegistry()
	expReg := export.NewRegistry()
	if err := expReg.Register(laravelgo.NewExporter(gate)); err != nil {
		return err
	}
	if err := expReg.Register(vitesvelte.NewExporter(gate)); err != nil {
		return err
	}

	envSecrets := secrets.NewEnvProvider("")
	roleRouter := provider.NewRoleRouter()
	if err := roleRouter.Register(provider.NewXAIProvider(envSecrets)); err != nil {
		return err
	}
	if err := roleRouter.Register(provider.NewOpenRouterProvider(envSecrets)); err != nil {
		return err
	}
	roleRouter.ConfigureFromEnv(ctx, envSecrets)

	svc := service.NewBuilderService(projStore, cat, gate, expReg, mediaStore)
	rt := runtime.NewService(roleRouter, cat, gate, projStore)
	mcpHandler := mcp.NewHandler(svc, rt)

	serverSecrets := secrets.NewEnvProvider("BUILDY_SERVER_")
	bearer, _ := serverSecrets.Get(ctx, "BEARER_TOKEN")
	basicUser, _ := serverSecrets.Get(ctx, "BASIC_AUTH_USER")
	basicPass, _ := serverSecrets.Get(ctx, "BASIC_AUTH_PASSWORD")

	api := httpapi.NewServer(svc, rt, mcpHandler, httpapi.AuthConfig{
		BearerToken: bearer,
		BasicUser:   basicUser,
		BasicPass:   basicPass,
	})

	httpSrv := &http.Server{
		Addr:              *listen,
		Handler:           api,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("buildy-server %s listening on http://%s (data-dir=%q)", httpapi.Version, *listen, *dataDir)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutdownCtx)
	}
}
