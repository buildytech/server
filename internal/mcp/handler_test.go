package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/export/laravelgo"
	"github.com/buildytech/server/internal/export/vitesvelte"
	"github.com/buildytech/server/internal/mcp"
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

func callMCP(t *testing.T, h http.Handler, payload map[string]any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(payload)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(raw)))
	if rec.Code != http.StatusOK {
		t.Fatalf("MCP HTTP status = %d", rec.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode MCP response: %v", err)
	}
	return out
}

func TestMCPInitializeToolsListAndCallFlow(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":   "grok-4.20-0309-non-reasoning",
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": "mcp-ok"}}},
		})
	}))
	defer upstream.Close()

	gate := entity.NewGate()
	cat := catalog.NewDefaultRegistry()
	ps := store.NewMemoryStore()
	expReg := export.NewRegistry()
	_ = expReg.Register(laravelgo.NewExporter(gate))
	_ = expReg.Register(vitesvelte.NewExporter(gate))
	svc := service.NewBuilderService(ps, cat, gate, expReg, media.NewMemoryStore())

	router := provider.NewRoleRouter()
	_ = router.Register(provider.NewXAIProvider(mapSecrets{"XAI_API_KEY": "k"}, provider.WithBaseURL(upstream.URL)))
	rt := runtime.NewService(router, cat, gate, ps)

	h := mcp.NewHandler(svc, rt)

	initResp := callMCP(t, h, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if initResp["error"] != nil {
		t.Fatalf("initialize error: %+v", initResp)
	}

	listResp := callMCP(t, h, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	tools := listResp["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 9 {
		t.Fatalf("expected 9 MCP tools, got %d", len(tools))
	}

	upsertResp := callMCP(t, h, map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "project_upsert",
			"arguments": map[string]any{
				"project": map[string]any{
					"id":   "mcp-site",
					"name": "MCP Site",
					"page": map[string]any{"title": "MCP Home"},
				},
			},
		},
	})
	if upsertResp["result"].(map[string]any)["isError"] == true {
		t.Fatalf("project_upsert failed: %+v", upsertResp)
	}

	expResp := callMCP(t, h, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "project_export",
			"arguments": map[string]any{"id": "mcp-site", "target": laravelgo.TargetID},
		},
	})
	if expResp["result"].(map[string]any)["isError"] == true {
		t.Fatalf("project_export failed: %+v", expResp)
	}

	stResp := callMCP(t, h, map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "tools/call",
		"params":  map[string]any{"name": "runtime_status", "arguments": map[string]any{}},
	})
	if stResp["result"].(map[string]any)["isError"] == true {
		t.Fatalf("runtime_status failed: %+v", stResp)
	}

	runResp := callMCP(t, h, map[string]any{
		"jsonrpc": "2.0",
		"id":      6,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "runtime_run",
			"arguments": map[string]any{"role": "ask", "prompt": "Say hi"},
		},
	})
	if runResp["result"].(map[string]any)["isError"] == true {
		t.Fatalf("runtime_run failed: %+v", runResp)
	}
}
