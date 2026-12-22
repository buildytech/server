package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/runtime"
	"github.com/buildytech/server/internal/service"
)

const ProtocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Handler exposes BuilderService and optional runtime.Service over JSON-RPC 2.0 MCP (/mcp).
type Handler struct {
	svc *service.BuilderService
	rt  *runtime.Service
}

// NewHandler creates an MCP HTTP handler backed by BuilderService and optional runtime.Service.
func NewHandler(svc *service.BuilderService, rt *runtime.Service) *Handler {
	return &Handler{svc: svc, rt: rt}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
		return
	}

	switch req.Method {
	case "initialize":
		writeRPC(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "buildytech/server", "version": "0.2.0"},
			},
		})
	case "tools/list":
		writeRPC(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": h.toolList()},
		})
	case "tools/call":
		h.handleToolCall(w, r.Context(), req)
	default:
		writeRPC(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		})
	}
}

func (h *Handler) toolList() []toolDefinition {
	tools := []toolDefinition{
		{
			Name:        "catalog_list_blocks",
			Description: "List all registered UI8Kit blocks and design variants.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "project_list",
			Description: "List all projects stored on the server.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "project_get",
			Description: "Retrieve a project by id.",
			InputSchema: map[string]any{
				"type":       "object",
				"required":   []string{"id"},
				"properties": map[string]any{"id": map[string]any{"type": "string"}},
			},
		},
		{
			Name:        "project_upsert",
			Description: "Create or update a project.",
			InputSchema: map[string]any{
				"type":       "object",
				"required":   []string{"project"},
				"properties": map[string]any{"project": map[string]any{"type": "object"}},
			},
		},
		{
			Name:        "entity_validate",
			Description: "Validate an Entity v3 extension (model, fingerprint, siteGraph, mutations) offline.",
			InputSchema: map[string]any{
				"type":       "object",
				"required":   []string{"entity"},
				"properties": map[string]any{"entity": map[string]any{"type": "object"}},
			},
		},
		{
			Name:        "export_targets",
			Description: "List registered stack export targets.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "project_export",
			Description: "Export a project to a registered stack target and return deterministic metadata (SHA-256, size, file count).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"id", "target"},
				"properties": map[string]any{
					"id":     map[string]any{"type": "string"},
					"target": map[string]any{"type": "string"},
				},
			},
		},
		{
			Name:        "runtime_status",
			Description: "Inspect AI runtime provider readiness and role routing table (never exposes secret values).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "runtime_run",
			Description: "Execute a role-routed AI turn (ask, build, design, media) with fail-closed UI8Kit & Entity Gate validation.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"role"},
				"properties": map[string]any{
					"role":      map[string]any{"type": "string"},
					"provider":  map[string]any{"type": "string"},
					"model":     map[string]any{"type": "string"},
					"projectId": map[string]any{"type": "string"},
					"apply":     map[string]any{"type": "boolean"},
					"prompt":    map[string]any{"type": "string"},
				},
			},
		},
	}
	return tools
}

func (h *Handler) handleToolCall(w http.ResponseWriter, ctx context.Context, req rpcRequest) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}})
		return
	}

	var result any
	var err error

	switch params.Name {
	case "catalog_list_blocks":
		result = map[string]any{"blocks": h.svc.ListBlocks()}
	case "project_list":
		var list []domain.Project
		list, err = h.svc.ListProjects(ctx)
		result = map[string]any{"projects": list}
	case "project_get":
		var args struct {
			ID string `json:"id"`
		}
		if err = json.Unmarshal(params.Arguments, &args); err == nil {
			result, err = h.svc.GetProject(ctx, args.ID)
		}
	case "project_upsert":
		var args struct {
			Project domain.Project `json:"project"`
		}
		if err = json.Unmarshal(params.Arguments, &args); err == nil {
			result, err = h.svc.UpsertProject(ctx, args.Project)
		}
	case "entity_validate":
		var args struct {
			Entity *domain.EntityExtension `json:"entity"`
		}
		if err = json.Unmarshal(params.Arguments, &args); err == nil {
			result = h.svc.ValidateEntity(args.Entity)
		}
	case "export_targets":
		result = map[string]any{"targets": h.svc.ListExporters()}
	case "project_export":
		var args struct {
			ID     string `json:"id"`
			Target string `json:"target"`
		}
		if err = json.Unmarshal(params.Arguments, &args); err == nil {
			result, err = h.svc.ExportProject(ctx, args.ID, args.Target, export.Options{})
		}
	case "runtime_status":
		if h.rt == nil {
			err = errors.New("AI runtime is not enabled")
		} else {
			result = h.rt.Status(ctx)
		}
	case "runtime_run":
		if h.rt == nil {
			err = errors.New("AI runtime is not enabled")
		} else {
			var args runtime.RunRequest
			if err = json.Unmarshal(params.Arguments, &args); err == nil {
				result, err = h.rt.Run(ctx, args)
			}
		}
	default:
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "unknown tool: " + params.Name}})
		return
	}

	if err != nil {
		writeRPC(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"isError": true,
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
			},
		})
		return
	}

	encoded, _ := json.Marshal(result)
	writeRPC(w, rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"isError": false,
			"content": []map[string]any{{"type": "text", "text": string(encoded)}},
		},
	})
}

func writeRPC(w http.ResponseWriter, resp rpcResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
