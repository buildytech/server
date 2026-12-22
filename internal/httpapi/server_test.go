package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/export/laravelgo"
	"github.com/buildytech/server/internal/export/vitesvelte"
	"github.com/buildytech/server/internal/httpapi"
	"github.com/buildytech/server/internal/media"
	"github.com/buildytech/server/internal/provider"
	"github.com/buildytech/server/internal/runtime"
	"github.com/buildytech/server/internal/secrets"
	"github.com/buildytech/server/internal/service"
	"github.com/buildytech/server/internal/store"
)

type mapSecrets map[string]string

func (m mapSecrets) Get(_ context.Context, name string) (string, error) {
	if v, ok := m[name]; ok && v != "" {
		return v, nil
	}
	return "", secrets.ErrSecretNotFound
}

func newHTTPServer(auth httpapi.AuthConfig, rt *runtime.Service) *httpapi.Server {
	gate := entity.NewGate()
	expReg := export.NewRegistry()
	_ = expReg.Register(laravelgo.NewExporter(gate))
	_ = expReg.Register(vitesvelte.NewExporter(gate))
	svc := service.NewBuilderService(
		store.NewMemoryStore(),
		catalog.NewDefaultRegistry(),
		gate,
		expReg,
		media.NewMemoryStore(),
	)
	return httpapi.NewServer(svc, rt, nil, auth)
}

func TestHTTPAPIEndToEndCRUDValidateExportAndMedia(t *testing.T) {
	srv := newHTTPServer(httpapi.AuthConfig{}, nil)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rec.Code)
	}

	blockBody := []byte(`{"itemId":"cta-banner","category":"cta","name":"CTA Banner","variants":["solid","outline"]}`)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/catalog/blocks", bytes.NewReader(blockBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/catalog/blocks = %d: %s", rec.Code, rec.Body.String())
	}

	projBody, _ := json.Marshal(domain.Project{
		ID:   "shop-demo",
		Name: "Shop Demo",
		Page: domain.PageSpec{
			Title: "Shop Demo",
			Blocks: []domain.BlockNode{
				{ID: "b1", ItemID: "cta-banner", Variant: "solid"},
			},
		},
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/projects", bytes.NewReader(projBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/projects = %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/projects/shop-demo/validate", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /v1/projects/shop-demo/validate = %d", rec.Code)
	}
	var report domain.ValidationReport
	_ = json.Unmarshal(rec.Body.Bytes(), &report)
	if !report.Valid {
		t.Fatalf("expected valid report, got %+v", report)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/projects/shop-demo/export?target=laravel-go-ssr", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Export-SHA256") == "" {
		t.Fatalf("POST export ZIP failed: code=%d sha=%q", rec.Code, rec.Header().Get("X-Export-SHA256"))
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/projects/shop-demo/export?target=vite-svelte-spa&format=json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST export JSON = %d", rec.Code)
	}

	mediaReq := httptest.NewRequest(http.MethodPost, "/v1/media", bytes.NewReader([]byte("hello-media")))
	mediaReq.Header.Set("Content-Type", "text/plain")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, mediaReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/media = %d", rec.Code)
	}
	var blob media.Blob
	_ = json.Unmarshal(rec.Body.Bytes(), &blob)

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/media/"+blob.Digest, nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "hello-media" {
		t.Fatalf("GET /v1/media/%s = %d body=%q", blob.Digest, rec.Code, rec.Body.String())
	}
}

func TestHTTPAPIRuntimeCanonicalAndCompatibleAlias(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/models":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "grok-4.20-0309-non-reasoning"}}})
		case "/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":   "grok-4.20-0309-non-reasoning",
				"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": "answer"}}},
			})
		}
	}))
	defer upstream.Close()

	sec := mapSecrets{"XAI_API_KEY": "test-key"}
	router := provider.NewRoleRouter()
	_ = router.Register(provider.NewXAIProvider(sec, provider.WithBaseURL(upstream.URL)))
	rt := runtime.NewService(router, catalog.NewDefaultRegistry(), entity.NewGate(), store.NewMemoryStore())
	srv := newHTTPServer(httpapi.AuthConfig{}, rt)

	for _, prefix := range []string{"/v1/runtime", "/runtime/v1"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, prefix+"/status", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s/status = %d", prefix, rec.Code)
		}

		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, prefix+"/discover", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s/discover = %d", prefix, rec.Code)
		}

		body := []byte(`{"role":"ask","prompt":"Hello"}`)
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, prefix+"/run", bytes.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("POST %s/run = %d: %s", prefix, rec.Code, rec.Body.String())
		}
	}
}

func TestHTTPAPIAuthMiddleware(t *testing.T) {
	srv := newHTTPServer(httpapi.AuthConfig{BearerToken: "secret-token"}, nil)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/projects", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with bearer token, got %d", rec.Code)
	}
}
