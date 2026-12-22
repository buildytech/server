package vitesvelte_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/export/vitesvelte"
)

func TestViteSvelteExporterDeterministicBundle(t *testing.T) {
	exp := vitesvelte.NewExporter(entity.NewGate())
	proj := domain.Project{
		ID:   "acme-spa",
		Name: "Acme SPA",
		Page: domain.PageSpec{Title: "Welcome"},
	}

	r1, err := exp.Export(context.Background(), proj, export.Options{})
	if err != nil {
		t.Fatalf("Export 1: %v", err)
	}
	r2, err := exp.Export(context.Background(), proj, export.Options{})
	if err != nil {
		t.Fatalf("Export 2: %v", err)
	}
	if r1.SHA256 != r2.SHA256 {
		t.Fatalf("non-deterministic SHA256: %s != %s", r1.SHA256, r2.SHA256)
	}

	zr, err := zip.NewReader(bytes.NewReader(r1.Archive), int64(len(r1.Archive)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	seen := map[string]bool{}
	for _, f := range zr.File {
		seen[f.Name] = true
	}
	for _, want := range []string{"package.json", "manifest.json", "src/data/routes.json", "src/lib/entity-client.ts", "src/lib/LeadFormSimple.svelte", "src/theme.css"} {
		if !seen[want] {
			t.Errorf("missing expected file %q in ZIP", want)
		}
	}
}

func TestViteSvelteExporterFailsClosed(t *testing.T) {
	exp := vitesvelte.NewExporter(entity.NewGate())
	proj := domain.Project{
		ID:     "broken",
		Name:   "Broken",
		Entity: &domain.EntityExtension{Model: []byte("{}")},
	}
	_, err := exp.Export(context.Background(), proj, export.Options{})
	var ve *export.ValidationError
	if !errors.As(err, &ve) || len(ve.Issues) == 0 {
		t.Fatalf("expected export.ValidationError, got %v", err)
	}
}
