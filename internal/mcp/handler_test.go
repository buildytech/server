package mcp_test

import (
	"bytes"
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
	"github.com/buildytech/server/internal/service"
	"github.com/buildytech/server/internal/store"
)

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
	h := mcp.NewHandler(svc)

	initResp := callMCP(t, h, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if initResp["error"] != nil {
		t.Fatalf("initialize error: %+v", initResp)
	}

	listResp := callMCP(t, h, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	tools := listResp["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 7 {
		t.Fatalf("expected 7 MCP tools, got %d", len(tools))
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
	resMap := expResp["result"].(map[string]any)
	if resMap["isError"] == true {
		t.Fatalf("project_export failed: %+v", expResp)
	}
}
