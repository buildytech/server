package httpapi_test

import (
	"bytes"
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
	"github.com/buildytech/server/internal/service"
	"github.com/buildytech/server/internal/store"
)

func newHTTPServer(auth httpapi.AuthConfig) *httpapi.Server {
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
	return httpapi.NewServer(svc, nil, auth)
}

func TestHTTPAPIEndToEndCRUDValidateExportAndMedia(t *testing.T) {
	srv := newHTTPServer(httpapi.AuthConfig{})

	// Health & capabilities
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rec.Code)
	}

	// Register custom block declaratively
	blockBody := []byte(`{"itemId":"cta-banner","category":"cta","name":"CTA Banner","variants":["solid","outline"]}`)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/catalog/blocks", bytes.NewReader(blockBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/catalog/blocks = %d: %s", rec.Code, rec.Body.String())
	}

	// Create project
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

	// Validate project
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

	// Export ZIP
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/projects/shop-demo/export?target=laravel-go-ssr", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Export-SHA256") == "" {
		t.Fatalf("POST export ZIP failed: code=%d sha=%q", rec.Code, rec.Header().Get("X-Export-SHA256"))
	}

	// Export JSON metadata
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/projects/shop-demo/export?target=vite-svelte-spa&format=json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST export JSON = %d", rec.Code)
	}

	// Media PUT & GET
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

func TestHTTPAPIAuthMiddleware(t *testing.T) {
	srv := newHTTPServer(httpapi.AuthConfig{BearerToken: "secret-token"})

	// Healthz bypasses auth
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rec.Code)
	}

	// Unauthenticated request rejected
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/projects", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Authenticated request succeeds
	req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with bearer token, got %d", rec.Code)
	}
}
