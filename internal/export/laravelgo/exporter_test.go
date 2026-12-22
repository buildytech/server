package laravelgo_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
	"github.com/buildytech/server/internal/export/laravelgo"
)

func sampleProject(t *testing.T) domain.Project {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "entity", "testdata", "starter-cms.entity.json"))
	if err != nil {
		t.Fatalf("read starter-cms: %v", err)
	}
	fp, err := entity.FingerprintV3(raw)
	if err != nil {
		t.Fatalf("FingerprintV3: %v", err)
	}
	return domain.Project{
		ID:   "ember-roasters",
		Name: "Nordic Ember Roasters",
		Page: domain.PageSpec{
			Title: "Small-batch specialty coffee roasted daily.",
			Blocks: []domain.BlockNode{
				{ID: "h1", ItemID: "hero-simple", Variant: "centered", Props: map[string]any{"headline": "Freshly Roasted Coffee", "subhead": "Delivered weekly."}},
				{ID: "f1", ItemID: "features-simple", Variant: "cards", Props: map[string]any{"title": "Direct Trade Beans"}},
			},
		},
		Entity: &domain.EntityExtension{
			Model:       json.RawMessage(raw),
			Fingerprint: fp,
			SiteGraph: &domain.SiteGraphV1{
				SchemaVersion: 1,
				HomePath:      "/",
				Routes: []domain.SiteRoute{
					{Path: "/", PageSlug: "home", Title: "Home", Kind: "static"},
					{Path: "/products", PageSlug: "products", Title: "Products", Kind: "collection-list", Collection: "products"},
					{Path: "/products/:slug", PageSlug: "product-detail", Title: "Product", Kind: "collection-detail", Collection: "products", SlugParam: "slug", ParentPath: "/products"},
					{Path: "/contact", PageSlug: "contact", Title: "Contact", Kind: "static"},
				},
				Navigation: []domain.SiteNavItem{
					{Label: "Home", Path: "/", Order: 1},
					{Label: "Products", Path: "/products", Order: 2},
					{Label: "Contact", Path: "/contact", Order: 3},
				},
			},
			Mutations: map[string]domain.MutationBinding{
				"contact": {
					Kind:           "lead-form-simple",
					Collection:     "leads",
					Endpoint:       "/contact",
					HoneypotField:  "website",
					SubmitLabel:    "Send inquiry",
					SuccessMessage: "Thanks! We received your inquiry.",
					Fields: []domain.MutationField{
						{Name: "name", Label: "Name", InputType: "text", Required: true},
						{Name: "email", Label: "Email", InputType: "email", Required: true},
						{Name: "message", Label: "Message", InputType: "textarea", Required: false},
					},
				},
			},
			Seeds: map[string][]domain.SeedRecord{
				"products": {
					{"slug": "nordic-light", "name": "Nordic Light Roast"},
				},
			},
		},
	}
}

func TestLaravelGoExporterDeterministicAndDownstreamGoTest(t *testing.T) {
	exp := laravelgo.NewExporter(entity.NewGate())
	proj := sampleProject(t)

	r1, err := exp.Export(context.Background(), proj, export.Options{})
	if err != nil {
		t.Fatalf("Export 1 failed: %v", err)
	}
	r2, err := exp.Export(context.Background(), proj, export.Options{})
	if err != nil {
		t.Fatalf("Export 2 failed: %v", err)
	}
	if r1.SHA256 != r2.SHA256 {
		t.Fatalf("non-deterministic export: %s != %s", r1.SHA256, r2.SHA256)
	}

	tmpDir := t.TempDir()
	zr, err := zip.NewReader(bytes.NewReader(r1.Archive), int64(len(r1.Archive)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	for _, f := range zr.File {
		dst := filepath.Join(tmpDir, f.Name)
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open entry: %v", err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read entry: %v", err)
		}
		if err := os.WriteFile(dst, data, 0o640); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}

	cmd := exec.Command("go", "test", "-v", "./...")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("downstream go test failed: %v\n%s", err, string(out))
	}
}

func TestLaravelGoExporterFailsClosedOnInvalidEntity(t *testing.T) {
	exp := laravelgo.NewExporter(entity.NewGate())
	proj := sampleProject(t)
	proj.Entity.Fingerprint = "3:bad"

	_, err := exp.Export(context.Background(), proj, export.Options{})
	var ve *export.ValidationError
	if !errors.As(err, &ve) || len(ve.Issues) == 0 {
		t.Fatalf("expected export.ValidationError, got %v", err)
	}
}
