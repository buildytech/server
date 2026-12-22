package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/export/laravelgo"
	"github.com/buildytech/server/internal/export/vitesvelte"
	"github.com/buildytech/server/internal/media"
	"github.com/buildytech/server/internal/service"
	"github.com/buildytech/server/internal/store"
)

func newTestService() *service.BuilderService {
	gate := entity.NewGate()
	expReg := export.NewRegistry()
	_ = expReg.Register(laravelgo.NewExporter(gate))
	_ = expReg.Register(vitesvelte.NewExporter(gate))
	return service.NewBuilderService(
		store.NewMemoryStore(),
		catalog.NewDefaultRegistry(),
		gate,
		expReg,
		media.NewMemoryStore(),
	)
}

func TestBuilderServiceLifecycleAndFailClosedEntityUpdate(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	proj, err := svc.UpsertProject(ctx, domain.Project{
		ID:   "demo",
		Name: "Demo",
		Page: domain.PageSpec{
			Title: "Home",
			Blocks: []domain.BlockNode{
				{ID: "h1", ItemID: "hero-simple", Variant: "centered", Props: map[string]any{"headline": "Hello"}},
			},
		},
	})
	if err != nil {
		t.Fatalf("UpsertProject: %v", err)
	}

	report, err := svc.ValidateProject(ctx, proj.ID)
	if err != nil || !report.Valid {
		t.Fatalf("ValidateProject failed: report=%+v err=%v", report, err)
	}

	_, err = svc.UpdateProjectEntity(ctx, proj.ID, &domain.EntityExtension{Model: []byte("{}")})
	var vfe *service.ValidationFailedError
	if !errors.As(err, &vfe) || len(vfe.Issues) == 0 {
		t.Fatalf("expected ValidationFailedError, got %v", err)
	}

	res, err := svc.ExportProject(ctx, proj.ID, laravelgo.TargetID, export.Options{})
	if err != nil || len(res.Archive) == 0 {
		t.Fatalf("ExportProject failed: res=%+v err=%v", res, err)
	}
}
