package export

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/buildytech/server/internal/domain"
)

// ErrUnknownTarget is returned when an export target is not registered.
var ErrUnknownTarget = errors.New("unknown export target")

// ValidationError is returned when fail-closed Entity Gate validation blocks export.
type ValidationError struct {
	Issues []domain.ValidationIssue
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("export blocked by %d validation issue(s)", len(e.Issues))
}

// Options configures a single export invocation.
type Options struct {
	ModulePath string
}

// Exporter is the Open/Closed extension point for stack exporters
// (e.g., laravel-go-ssr, vite-svelte-spa, react-vite, php-laravel).
type Exporter interface {
	Target() domain.TargetInfo
	Export(ctx context.Context, project domain.Project, opts Options) (*domain.ExportResult, error)
}

// Registry manages registered Exporters by target ID.
type Registry struct {
	mu        sync.RWMutex
	exporters map[string]Exporter
}

// NewRegistry creates an empty Exporter Registry.
func NewRegistry() *Registry {
	return &Registry{exporters: make(map[string]Exporter)}
}

// Register adds an Exporter to the Registry.
func (r *Registry) Register(exp Exporter) error {
	if exp == nil {
		return errors.New("exporter must not be nil")
	}
	info := exp.Target()
	if strings.TrimSpace(info.ID) == "" {
		return errors.New("exporter target ID must be non-empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.exporters[info.ID] = exp
	return nil
}

// List returns metadata for all registered exporters sorted by ID.
func (r *Registry) List() []domain.TargetInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.TargetInfo, 0, len(r.exporters))
	for _, exp := range r.exporters {
		out = append(out, exp.Target())
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

// Export runs the exporter identified by targetID.
func (r *Registry) Export(ctx context.Context, targetID string, project domain.Project, opts Options) (*domain.ExportResult, error) {
	r.mu.RLock()
	exp, ok := r.exporters[targetID]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownTarget, targetID)
	}
	return exp.Export(ctx, project, opts)
}
