package runtime_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/provider"
	"github.com/buildytech/server/internal/runtime"
	"github.com/buildytech/server/internal/secrets"
	"github.com/buildytech/server/internal/store"
)

type mapSecrets map[string]string

func (m mapSecrets) Get(_ context.Context, name string) (string, error) {
	if v, ok := m[name]; ok && v != "" {
		return v, nil
	}
	return "", secrets.ErrSecretNotFound
}

func newMockRuntime(t *testing.T, replyContent string, sec mapSecrets) (*runtime.Service, *store.MemoryStore, func()) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/models":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"id": "grok-4.20-0309-non-reasoning"}},
			})
		case "/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "grok-4.20-0309-non-reasoning",
				"choices": []map[string]any{
					{"message": map[string]any{"role": "assistant", "content": replyContent}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))

	router := provider.NewRoleRouter()
	_ = router.Register(provider.NewXAIProvider(sec, provider.WithBaseURL(srv.URL)))
	_ = router.Register(provider.NewOpenRouterProvider(sec, provider.WithBaseURL(srv.URL)))
	ps := store.NewMemoryStore()
	svc := runtime.NewService(router, catalog.NewDefaultRegistry(), entity.NewGate(), ps)
	return svc, ps, srv.Close
}

func TestRuntimeStatusAndDiscover(t *testing.T) {
	svc, _, closeFn := newMockRuntime(t, "hello", mapSecrets{"XAI_API_KEY": "k-xai"})
	defer closeFn()

	st := svc.Status(context.Background())
	if !st.Ready || len(st.Providers) != 2 || len(st.Roles) != 4 {
		t.Fatalf("unexpected status: %+v", st)
	}

	disc, err := svc.Discover(context.Background(), "")
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}
	if len(disc.Providers["xai"]) != 1 {
		t.Fatalf("expected 1 xai model, got %+v", disc.Providers)
	}
}

func TestRuntimeBuildProposalValidatesAndApplies(t *testing.T) {
	rawEntity, err := os.ReadFile(filepath.Join("..", "entity", "testdata", "starter-cms.entity.json"))
	if err != nil {
		t.Fatalf("read starter-cms: %v", err)
	}
	prop := runtime.BuildProposal{
		Page: &domain.PageSpec{
			Title: "Nordic Coffee",
			Blocks: []domain.BlockNode{
				{ID: "h1", ItemID: "hero-simple", Variant: "centered", Props: map[string]any{"headline": "Fresh Coffee"}},
			},
		},
		Entity: &domain.EntityExtension{
			Model: json.RawMessage(rawEntity),
			SiteGraph: &domain.SiteGraphV1{
				SchemaVersion: 1,
				HomePath:      "/",
				Routes:        []domain.SiteRoute{{Path: "/", PageSlug: "home", Title: "Home", Kind: "static"}},
				Navigation:    []domain.SiteNavItem{{Label: "Home", Path: "/", Order: 1}},
			},
		},
	}
	propJSON, _ := json.Marshal(prop)

	svc, ps, closeFn := newMockRuntime(t, string(propJSON), mapSecrets{"XAI_API_KEY": "k-xai"})
	defer closeFn()

	res, err := svc.Run(context.Background(), runtime.RunRequest{
		Role:      provider.RoleBuild,
		ProjectID: "coffee-1",
		Apply:     true,
		Prompt:    "Build a coffee shop site",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !res.Applied || res.Validation == nil || !res.Validation.Valid {
		t.Fatalf("expected valid applied proposal, got %+v", res)
	}

	stored, err := ps.Get(context.Background(), "coffee-1")
	if err != nil || stored.Page.Title != "Nordic Coffee" || stored.Entity == nil || stored.Entity.Fingerprint == "" {
		t.Fatalf("project not persisted cleanly: %+v err=%v", stored, err)
	}
}

func TestRuntimeBuildProposalFailsClosedOnCatalogAndEntityErrors(t *testing.T) {
	badProposal := `{
		"page": {
			"title": "Bad Site",
			"blocks": [{"id": "b1", "itemId": "nonexistent-block"}]
		},
		"entity": {
			"model": {}
		}
	}`

	svc, ps, closeFn := newMockRuntime(t, badProposal, mapSecrets{"XAI_API_KEY": "k-xai"})
	defer closeFn()

	_, err := svc.Run(context.Background(), runtime.RunRequest{
		Role:      provider.RoleBuild,
		ProjectID: "should-not-save",
		Apply:     true,
		Prompt:    "Build broken site",
	})
	var ve *runtime.ValidationError
	if !errors.As(err, &ve) || len(ve.Issues) < 2 {
		t.Fatalf("expected ValidationError with >=2 issues, got %v", err)
	}
	if _, err := ps.Get(context.Background(), "should-not-save"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("invalid proposal must never be persisted, got err=%v", err)
	}
}
