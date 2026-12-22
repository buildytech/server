package entity_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
)

const expectedStarterCMSFingerprint = "3:ce34d2f6db625210ab7b8acc4fdfc582e0b1d0e87eef3dd11f999340be3c8b7f"

func loadStarterCMS(t *testing.T) json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "starter-cms.entity.json"))
	if err != nil {
		t.Fatalf("read starter-cms.entity.json: %v", err)
	}
	return json.RawMessage(raw)
}

func TestFingerprintV3MatchesCanonicalStarterCMS(t *testing.T) {
	raw := loadStarterCMS(t)
	got, err := entity.FingerprintV3(raw)
	if err != nil {
		t.Fatalf("FingerprintV3 error: %v", err)
	}
	if got != expectedStarterCMSFingerprint {
		t.Fatalf("fingerprint mismatch:\n got: %s\nwant: %s", got, expectedStarterCMSFingerprint)
	}
}

func TestGateValidatesStarterCMSSiteGraphAndMutations(t *testing.T) {
	raw := loadStarterCMS(t)
	ext := &domain.EntityExtension{
		Model:       raw,
		Fingerprint: expectedStarterCMSFingerprint,
		SiteGraph: &domain.SiteGraphV1{
			SchemaVersion: 1,
			HomePath:      "/",
			Routes: []domain.SiteRoute{
				{Path: "/", PageSlug: "home", Title: "Home", Kind: "static"},
				{Path: "/about", PageSlug: "about", Title: "About", Kind: "static"},
				{Path: "/posts", PageSlug: "posts", Title: "Posts", Kind: "collection-list", Collection: "posts"},
				{Path: "/posts/:slug", PageSlug: "post-detail", Title: "Post", Kind: "collection-detail", Collection: "posts", SlugParam: "slug", ParentPath: "/posts"},
				{Path: "/products", PageSlug: "products", Title: "Products", Kind: "collection-list", Collection: "products"},
				{Path: "/products/:slug", PageSlug: "product-detail", Title: "Product", Kind: "collection-detail", Collection: "products", SlugParam: "slug", ParentPath: "/products"},
				{Path: "/contact", PageSlug: "contact", Title: "Contact", Kind: "static"},
			},
			Navigation: []domain.SiteNavItem{
				{Label: "Home", Path: "/", Order: 1},
				{Label: "About", Path: "/about", Order: 2},
				{Label: "Posts", Path: "/posts", Order: 3},
				{Label: "Products", Path: "/products", Order: 4},
				{Label: "Contact", Path: "/contact", Order: 5},
			},
		},
		Mutations: map[string]domain.MutationBinding{
			"contact": {
				Kind:           "lead-form-simple",
				Collection:     "leads",
				Endpoint:       "/contact",
				HoneypotField:  "website",
				SubmitLabel:    "Send message",
				SuccessMessage: "Thank you, we will be in touch.",
				Fields: []domain.MutationField{
					{Name: "name", Label: "Name", InputType: "text", Required: true},
					{Name: "email", Label: "Email", InputType: "email", Required: true},
					{Name: "message", Label: "Message", InputType: "textarea", Required: false},
				},
			},
		},
	}

	gate := entity.NewGate()
	start := time.Now()
	issues := gate.ValidateExtension(ext)
	elapsed := time.Since(start)

	if len(issues) != 0 {
		t.Fatalf("expected 0 issues, got %d: %+v", len(issues), issues)
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("entity gate exceeded SLO: %v", elapsed)
	}
}

func TestGateRejectsCycleAndHoneypotCollisionAndMissingRequired(t *testing.T) {
	raw := loadStarterCMS(t)
	ext := &domain.EntityExtension{
		Model:       raw,
		Fingerprint: "3:0000000000000000000000000000000000000000000000000000000000000000",
		SiteGraph: &domain.SiteGraphV1{
			SchemaVersion: 1,
			HomePath:      "/",
			Routes: []domain.SiteRoute{
				{Path: "/", PageSlug: "home", Title: "Home", Kind: "static"},
				{Path: "/a", PageSlug: "a", Title: "A", Kind: "static", ParentPath: "/b"},
				{Path: "/b", PageSlug: "b", Title: "B", Kind: "static", ParentPath: "/a"},
			},
			Navigation: []domain.SiteNavItem{
				{Label: "Ghost", Path: "/missing", Order: 1},
			},
		},
		Mutations: map[string]domain.MutationBinding{
			"contact": {
				Kind:           "lead-form-simple",
				Collection:     "leads",
				Endpoint:       "/contact",
				HoneypotField:  "email",
				SubmitLabel:    "Send",
				SuccessMessage: "Sent",
				Fields: []domain.MutationField{
					{Name: "email", Label: "Email", InputType: "email", Required: true},
				},
			},
		},
	}

	issues := entity.NewGate().ValidateExtension(ext)
	codes := map[string]bool{}
	for _, iss := range issues {
		codes[iss.Code] = true
	}

	for _, want := range []string{"fingerprint_mismatch", "route_cycle", "unknown_nav_target", "honeypot_collision", "missing_required_field"} {
		if !codes[want] {
			t.Errorf("expected issue code %q, got issues: %+v", want, issues)
		}
	}
}

func TestResolveRoutesExpandsCollectionDetailsDeterministically(t *testing.T) {
	graph := &domain.SiteGraphV1{
		SchemaVersion: 1,
		HomePath:      "/",
		Routes: []domain.SiteRoute{
			{Path: "/", PageSlug: "home", Title: "Home", Kind: "static"},
			{Path: "/products", PageSlug: "products", Title: "Products", Kind: "collection-list", Collection: "products"},
			{Path: "/products/:slug", PageSlug: "product-detail", Title: "Product", Kind: "collection-detail", Collection: "products", SlugParam: "slug"},
		},
	}
	seeds := map[string][]domain.SeedRecord{
		"products": {
			{"slug": "zeta-roast", "name": "Zeta Roast"},
			{"slug": "alpha-roast", "name": "Alpha Roast"},
		},
	}

	got := entity.ResolveRoutes(graph, seeds)
	if len(got) != 4 {
		t.Fatalf("expected 4 resolved routes, got %d: %+v", len(got), got)
	}
	wantPaths := []string{"/", "/products", "/products/alpha-roast", "/products/zeta-roast"}
	for i, w := range wantPaths {
		if got[i].Path != w {
			t.Errorf("route[%d] = %q, want %q", i, got[i].Path, w)
		}
	}
}
