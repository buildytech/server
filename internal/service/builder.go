package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/media"
	"github.com/buildytech/server/internal/store"
)

// ValidationFailedError is returned when fail-closed validation rejects a mutation.
type ValidationFailedError struct {
	Issues []domain.ValidationIssue
}

func (e *ValidationFailedError) Error() string {
	return fmt.Sprintf("validation failed with %d issue(s)", len(e.Issues))
}

// BuilderService orchestrates all domain operations across HTTP /v1/* and /mcp (DRY).
type BuilderService struct {
	projects  store.ProjectStore
	catalog   catalog.Registry
	gate      *entity.Gate
	exporters *export.Registry
	media     media.MediaStore
}

// NewBuilderService constructs a BuilderService from injected SOLID ports.
func NewBuilderService(
	projects store.ProjectStore,
	cat catalog.Registry,
	gate *entity.Gate,
	exporters *export.Registry,
	mediaStore media.MediaStore,
) *BuilderService {
	if gate == nil {
		gate = entity.NewGate()
	}
	return &BuilderService{
		projects:  projects,
		catalog:   cat,
		gate:      gate,
		exporters: exporters,
		media:     mediaStore,
	}
}

func (s *BuilderService) ListBlocks() []catalog.BlockDefinition {
	return s.catalog.List()
}

func (s *BuilderService) RegisterBlock(def catalog.BlockDefinition) error {
	return s.catalog.Register(def)
}

func (s *BuilderService) ListProjects(ctx context.Context) ([]domain.Project, error) {
	return s.projects.List(ctx)
}

func (s *BuilderService) GetProject(ctx context.Context, id string) (domain.Project, error) {
	return s.projects.Get(ctx, id)
}

func (s *BuilderService) UpsertProject(ctx context.Context, p domain.Project) (domain.Project, error) {
	if strings.TrimSpace(p.ID) == "" {
		return domain.Project{}, errors.New("project id must be non-empty")
	}
	if strings.TrimSpace(p.Name) == "" {
		p.Name = p.ID
	}
	if p.Entity != nil && len(p.Entity.Model) > 0 && p.Entity.Fingerprint == "" {
		if fp, err := entity.FingerprintV3(p.Entity.Model); err == nil {
			p.Entity.Fingerprint = fp
		}
	}
	return s.projects.Upsert(ctx, p)
}

func (s *BuilderService) DeleteProject(ctx context.Context, id string) error {
	return s.projects.Delete(ctx, id)
}

// UpdateProjectEntity validates and attaches ext.entity to an existing project (fail-closed).
func (s *BuilderService) UpdateProjectEntity(ctx context.Context, id string, ext *domain.EntityExtension) (domain.Project, error) {
	proj, err := s.projects.Get(ctx, id)
	if err != nil {
		return domain.Project{}, err
	}
	if ext != nil {
		if issues := s.gate.ValidateExtension(ext); len(issues) > 0 {
			return domain.Project{}, &ValidationFailedError{Issues: issues}
		}
		if ext.Fingerprint == "" && len(ext.Model) > 0 {
			if fp, err := entity.FingerprintV3(ext.Model); err == nil {
				ext.Fingerprint = fp
			}
		}
	}
	proj.Entity = ext
	return s.projects.Upsert(ctx, proj)
}

// ValidateProject runs both UI8Kit catalog validation and Entity v3 Gate validation.
func (s *BuilderService) ValidateProject(ctx context.Context, id string) (domain.ValidationReport, error) {
	proj, err := s.projects.Get(ctx, id)
	if err != nil {
		return domain.ValidationReport{}, err
	}
	return s.ValidateProjectSpec(proj), nil
}

// ValidateProjectSpec validates an in-memory Project against UI8Kit catalog and Entity Gate.
func (s *BuilderService) ValidateProjectSpec(proj domain.Project) domain.ValidationReport {
	var issues []domain.ValidationIssue
	issues = append(issues, s.catalog.ValidatePage(proj.Page)...)
	if proj.Entity != nil {
		issues = append(issues, s.gate.ValidateExtension(proj.Entity)...)
	}
	if issues == nil {
		issues = []domain.ValidationIssue{}
	}
	return domain.ValidationReport{
		Valid:  len(issues) == 0,
		Issues: issues,
	}
}

// ValidateEntity validates an EntityExtension directly without requiring a stored project.
func (s *BuilderService) ValidateEntity(ext *domain.EntityExtension) domain.ValidationReport {
	issues := s.gate.ValidateExtension(ext)
	if issues == nil {
		issues = []domain.ValidationIssue{}
	}
	return domain.ValidationReport{
		Valid:  len(issues) == 0,
		Issues: issues,
	}
}

func (s *BuilderService) ListExporters() []domain.TargetInfo {
	return s.exporters.List()
}

func (s *BuilderService) ExportProject(ctx context.Context, id, target string, opts export.Options) (*domain.ExportResult, error) {
	proj, err := s.projects.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.exporters.Export(ctx, target, proj, opts)
}

func (s *BuilderService) PutMedia(ctx context.Context, contentType string, data []byte) (media.Blob, error) {
	return s.media.Put(ctx, contentType, data)
}

func (s *BuilderService) GetMedia(ctx context.Context, digest string) (media.Blob, error) {
	return s.media.Get(ctx, digest)
}
