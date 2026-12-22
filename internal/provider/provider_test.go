package provider_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/buildytech/server/internal/provider"
	"github.com/buildytech/server/internal/secrets"
)

type mapSecrets map[string]string

func (m mapSecrets) Get(_ context.Context, name string) (string, error) {
	if v, ok := m[name]; ok && v != "" {
		return v, nil
	}
	return "", secrets.ErrSecretNotFound
}

func mockOpenAIServer(t *testing.T, expectedKey string, failWithEcho bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+expectedKey {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("invalid key: " + strings.TrimPrefix(auth, "Bearer ")))
			return
		}
		if failWithEcho {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("upstream exploded with key " + expectedKey))
			return
		}
		switch r.URL.Path {
		case "/models":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": "grok-4.20-0309-non-reasoning"},
					{"id": "grok-imagine-image"},
				},
			})
		case "/chat/completions":
			var req struct {
				Model string `json:"model"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": req.Model,
				"choices": []map[string]any{
					{"message": map[string]any{"role": "assistant", "content": "hello from " + req.Model}},
				},
				"usage": map[string]any{
					"prompt_tokens":     12,
					"completion_tokens": 5,
					"total_tokens":      17,
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestXAIAndOpenRouterCompletionAndDiscovery(t *testing.T) {
	xaiSrv := mockOpenAIServer(t, "xai-secret-123", false)
	defer xaiSrv.Close()
	orSrv := mockOpenAIServer(t, "or-secret-456", false)
	defer orSrv.Close()

	sec := mapSecrets{
		"XAI_API_KEY":        "xai-secret-123",
		"OPENROUTER_API_KEY": "or-secret-456",
	}

	xai := provider.NewXAIProvider(sec, provider.WithBaseURL(xaiSrv.URL))
	or := provider.NewOpenRouterProvider(sec, provider.WithBaseURL(orSrv.URL))

	ctx := context.Background()
	if !xai.Configured(ctx) || !or.Configured(ctx) {
		t.Fatal("expected both providers to be configured")
	}

	models, err := xai.ListModels(ctx)
	if err != nil || len(models) != 2 {
		t.Fatalf("ListModels failed: models=%+v err=%v", models, err)
	}
	if models[0].Category != "chat" || models[1].Category != "image" {
		t.Fatalf("unexpected model categories: %+v", models)
	}

	resp, err := or.Complete(ctx, provider.CompletionRequest{
		Messages: []provider.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("OpenRouter Complete failed: %v", err)
	}
	if resp.Provider != "openrouter" || resp.Usage.TotalTokens != 17 {
		t.Fatalf("unexpected completion response: %+v", resp)
	}
}

func TestSecretNeverLeaksInErrorsAndUnconfiguredIsGraceful(t *testing.T) {
	const rawSecret = "super-sensitive-xai-token-999"
	srv := mockOpenAIServer(t, rawSecret, true)
	defer srv.Close()

	xai := provider.NewXAIProvider(mapSecrets{"XAI_API_KEY": rawSecret}, provider.WithBaseURL(srv.URL))
	_, err := xai.Complete(context.Background(), provider.CompletionRequest{
		Messages: []provider.Message{{Role: "user", Content: "test"}},
	})
	if !errors.Is(err, provider.ErrUpstreamFailure) {
		t.Fatalf("expected ErrUpstreamFailure, got %v", err)
	}
	if strings.Contains(err.Error(), rawSecret) {
		t.Fatalf("secret leaked in error message: %s", err.Error())
	}

	unconf := provider.NewXAIProvider(mapSecrets{}, provider.WithBaseURL(srv.URL))
	if unconf.Configured(context.Background()) {
		t.Fatal("expected unconfigured provider")
	}
	if _, err := unconf.ListModels(context.Background()); !errors.Is(err, provider.ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}

func TestRoleRouterFallbackAndEnvOverride(t *testing.T) {
	orSrv := mockOpenAIServer(t, "or-only-key", false)
	defer orSrv.Close()

	sec := mapSecrets{
		"OPENROUTER_API_KEY": "or-only-key",
		"BUILDY_ROLE_DESIGN": "openrouter:x-ai/grok-4",
	}

	router := provider.NewRoleRouter()
	_ = router.Register(provider.NewXAIProvider(sec))
	_ = router.Register(provider.NewOpenRouterProvider(sec, provider.WithBaseURL(orSrv.URL)))
	router.ConfigureFromEnv(context.Background(), sec)

	// Ask falls back from unconfigured xai -> configured openrouter
	c, _, err := router.Resolve(context.Background(), provider.RoleAsk, "", "")
	if err != nil || c.Name() != "openrouter" {
		t.Fatalf("expected fallback to openrouter, got c=%v err=%v", c, err)
	}

	// Design honors BUILDY_ROLE_DESIGN env override
	c2, m2, err := router.Resolve(context.Background(), provider.RoleDesign, "", "")
	if err != nil || c2.Name() != "openrouter" || m2 != "x-ai/grok-4" {
		t.Fatalf("expected openrouter:x-ai/grok-4, got %v %q %v", c2, m2, err)
	}
}

func TestUpstreamTimeoutHonorsContextCancellation(t *testing.T) {
	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer slowSrv.Close()

	xai := provider.NewXAIProvider(mapSecrets{"XAI_API_KEY": "k"}, provider.WithBaseURL(slowSrv.URL), provider.WithTimeout(50*time.Millisecond))
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()

	_, err := xai.Complete(ctx, provider.CompletionRequest{
		Messages: []provider.Message{{Role: "user", Content: "slow"}},
	})
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
