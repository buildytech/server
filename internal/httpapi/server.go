package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/media"
	"github.com/buildytech/server/internal/provider"
	"github.com/buildytech/server/internal/runtime"
	"github.com/buildytech/server/internal/service"
	"github.com/buildytech/server/internal/store"
)

const (
	Version       = "0.2.0"
	maxJSONBytes  = 4 << 20  // 4 MiB
	maxMediaBytes = 16 << 20 // 16 MiB
)

// Server exposes the client-agnostic HTTP /v1/* REST API, compatible /runtime/v1/* alias, and optional /mcp handler.
type Server struct {
	svc        *service.BuilderService
	rt         *runtime.Service
	mcpHandler http.Handler
	auth       AuthConfig
	handler    http.Handler
}

// NewServer constructs an HTTP Server backed by BuilderService and optional runtime.Service.
func NewServer(svc *service.BuilderService, rt *runtime.Service, mcpHandler http.Handler, auth AuthConfig) *Server {
	s := &Server{
		svc:        svc,
		rt:         rt,
		mcpHandler: mcpHandler,
		auth:       auth,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /v1/capabilities", s.handleCapabilities)
	mux.HandleFunc("GET /v1/catalog/blocks", s.handleListBlocks)
	mux.HandleFunc("POST /v1/catalog/blocks", s.handleRegisterBlock)
	mux.HandleFunc("GET /v1/projects", s.handleListProjects)
	mux.HandleFunc("POST /v1/projects", s.handleCreateProject)
	mux.HandleFunc("GET /v1/projects/{id}", s.handleGetProject)
	mux.HandleFunc("PUT /v1/projects/{id}", s.handlePutProject)
	mux.HandleFunc("DELETE /v1/projects/{id}", s.handleDeleteProject)
	mux.HandleFunc("PUT /v1/projects/{id}/entity", s.handlePutProjectEntity)
	mux.HandleFunc("POST /v1/projects/{id}/validate", s.handleValidateProject)
	mux.HandleFunc("GET /v1/exporters", s.handleListExporters)
	mux.HandleFunc("POST /v1/projects/{id}/export", s.handleExportProject)
	mux.HandleFunc("POST /v1/media", s.handlePutMedia)
	mux.HandleFunc("GET /v1/media/{digest}", s.handleGetMedia)

	// Canonical AI runtime routes + compatible /runtime/v1/* aliases (DRY).
	for _, prefix := range []string{"/v1/runtime", "/runtime/v1"} {
		mux.HandleFunc("GET "+prefix+"/status", s.handleRuntimeStatus)
		mux.HandleFunc("GET "+prefix+"/discover", s.handleRuntimeDiscover)
		mux.HandleFunc("POST "+prefix+"/run", s.handleRuntimeRun)
	}

	if mcpHandler != nil {
		mux.Handle("/mcp", mcpHandler)
	}
	s.handler = authMiddleware(auth, mux)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": Version})
}

func (s *Server) handleCapabilities(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":      "buildytech/server",
		"version":   Version,
		"protocol":  "v1",
		"runtime":   s.rt != nil,
		"mcp":       s.mcpHandler != nil,
		"exporters": s.svc.ListExporters(),
	})
}

func (s *Server) handleListBlocks(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"blocks": s.svc.ListBlocks()})
}

func (s *Server) handleRegisterBlock(w http.ResponseWriter, r *http.Request) {
	var def catalog.BlockDefinition
	if err := decodeJSON(r, &def); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := s.svc.RegisterBlock(def); err != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, "invalid_block", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, def)
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := s.svc.ListProjects(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "store_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var p domain.Project
	if err := decodeJSON(r, &p); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	saved, err := s.svc.UpsertProject(r.Context(), p)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "upsert_error", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetProject(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "store_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handlePutProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var p domain.Project
	if err := decodeJSON(r, &p); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	p.ID = id
	saved, err := s.svc.UpsertProject(r.Context(), p)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "upsert_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := s.svc.DeleteProject(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "store_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePutProjectEntity(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var ext domain.EntityExtension
	if err := decodeJSON(r, &ext); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	saved, err := s.svc.UpdateProjectEntity(r.Context(), id, &ext)
	if errors.Is(err, store.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
		return
	}
	var vfe *service.ValidationFailedError
	if errors.As(err, &vfe) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "entity_invalid",
			"issues": vfe.Issues,
		})
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "update_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleValidateProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	report, err := s.svc.ValidateProject(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "validate_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleListExporters(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"exporters": s.svc.ListExporters()})
}

func (s *Server) handleExportProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	target := strings.TrimSpace(r.URL.Query().Get("target"))
	if target == "" {
		writeJSONError(w, http.StatusBadRequest, "missing_target", "query parameter target is required")
		return
	}
	res, err := s.svc.ExportProject(r.Context(), id, target, export.Options{})
	if errors.Is(err, store.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
		return
	}
	if errors.Is(err, export.ErrUnknownTarget) {
		writeJSONError(w, http.StatusBadRequest, "unknown_target", err.Error())
		return
	}
	var ve *export.ValidationError
	if errors.As(err, &ve) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "export_blocked",
			"issues": ve.Issues,
		})
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "export_error", err.Error())
		return
	}

	if r.URL.Query().Get("format") == "json" || strings.Contains(r.Header.Get("Accept"), "application/json") {
		writeJSON(w, http.StatusOK, res)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+res.Filename+"\"")
	w.Header().Set("X-Export-SHA256", res.SHA256)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(res.Archive)
}

func (s *Server) handlePutMedia(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(io.LimitReader(r.Body, maxMediaBytes+1))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "read_error", err.Error())
		return
	}
	if len(data) == 0 || len(data) > maxMediaBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_payload", "media payload must be between 1 byte and 16 MiB")
		return
	}
	ct := r.Header.Get("Content-Type")
	blob, err := s.svc.PutMedia(r.Context(), ct, data)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "media_error", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, blob)
}

func (s *Server) handleGetMedia(w http.ResponseWriter, r *http.Request) {
	digest := r.PathValue("digest")
	blob, err := s.svc.GetMedia(r.Context(), digest)
	if errors.Is(err, media.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "not_found", "media blob not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "media_error", err.Error())
		return
	}
	w.Header().Set("Content-Type", blob.ContentType)
	w.Header().Set("ETag", "\""+blob.Digest+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(blob.Data)
}

func (s *Server) handleRuntimeStatus(w http.ResponseWriter, r *http.Request) {
	if s.rt == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "runtime_unavailable", "AI runtime is not enabled")
		return
	}
	writeJSON(w, http.StatusOK, s.rt.Status(r.Context()))
}

func (s *Server) handleRuntimeDiscover(w http.ResponseWriter, r *http.Request) {
	if s.rt == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "runtime_unavailable", "AI runtime is not enabled")
		return
	}
	prov := strings.TrimSpace(r.URL.Query().Get("provider"))
	report, err := s.rt.Discover(r.Context(), prov)
	if errors.Is(err, provider.ErrUnknownProvider) {
		writeJSONError(w, http.StatusBadRequest, "unknown_provider", err.Error())
		return
	}
	if errors.Is(err, provider.ErrNotConfigured) {
		writeJSONError(w, http.StatusServiceUnavailable, "provider_unconfigured", err.Error())
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "discover_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleRuntimeRun(w http.ResponseWriter, r *http.Request) {
	if s.rt == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "runtime_unavailable", "AI runtime is not enabled")
		return
	}
	var req runtime.RunRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	res, err := s.rt.Run(r.Context(), req)
	var ve *runtime.ValidationError
	if errors.As(err, &ve) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":    "proposal_invalid",
			"issues":   ve.Issues,
			"response": ve.Response,
		})
		return
	}
	if errors.Is(err, provider.ErrUnknownRole) || errors.Is(err, provider.ErrUnknownProvider) {
		writeJSONError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if errors.Is(err, provider.ErrNotConfigured) || errors.Is(err, provider.ErrNoProviderAvailable) {
		writeJSONError(w, http.StatusServiceUnavailable, "provider_unavailable", err.Error())
		return
	}
	if errors.Is(err, provider.ErrUpstreamFailure) {
		writeJSONError(w, http.StatusBadGateway, "upstream_error", err.Error())
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "runtime_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, maxJSONBytes))
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error":   code,
		"message": message,
	})
}
