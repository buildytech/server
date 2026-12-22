package export_test

import (
	"context"
	"errors"
	"testing"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/export"
)

type stubExporter struct{ id string }

func (s stubExporter) Target() domain.TargetInfo {
	return domain.TargetInfo{ID: s.id, Name: "Stub " + s.id, Stack: "custom"}
}

func (s stubExporter) Export(_ context.Context, p domain.Project, _ export.Options) (*domain.ExportResult, error) {
	zipBytes, sum, err := export.BuildDeterministicZIP(map[string][]byte{
		"b.txt": []byte("two"),
		"a.txt": []byte("one:" + p.ID),
	})
	if err != nil {
		return nil, err
	}
	return &domain.ExportResult{
		Target:    s.id,
		Filename:  p.ID + "-" + s.id + ".zip",
		SHA256:    sum,
		SizeBytes: len(zipBytes),
		FileCount: 2,
		Archive:   zipBytes,
	}, nil
}

func TestRegistryOpenClosedPluginAndDeterminism(t *testing.T) {
	reg := export.NewRegistry()
	if err := reg.Register(stubExporter{id: "php-laravel"}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if err := reg.Register(stubExporter{id: "react-vite"}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	targets := reg.List()
	if len(targets) != 2 || targets[0].ID != "php-laravel" || targets[1].ID != "react-vite" {
		t.Fatalf("unexpected targets: %+v", targets)
	}

	proj := domain.Project{ID: "demo", Name: "Demo"}
	r1, err := reg.Export(context.Background(), "react-vite", proj, export.Options{})
	if err != nil {
		t.Fatalf("Export 1 failed: %v", err)
	}
	r2, err := reg.Export(context.Background(), "react-vite", proj, export.Options{})
	if err != nil {
		t.Fatalf("Export 2 failed: %v", err)
	}
	if r1.SHA256 != r2.SHA256 {
		t.Fatalf("non-deterministic ZIP: %s != %s", r1.SHA256, r2.SHA256)
	}

	if _, err := reg.Export(context.Background(), "unknown", proj, export.Options{}); !errors.Is(err, export.ErrUnknownTarget) {
		t.Fatalf("expected ErrUnknownTarget, got %v", err)
	}
}
