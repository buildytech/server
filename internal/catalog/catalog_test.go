package catalog_test

import (
	"testing"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
)

func TestCatalogDeclarativeRegistrationAndValidation(t *testing.T) {
	reg := catalog.NewDefaultRegistry()

	// Dynamically register a new block variant without changing core code.
	raw := []byte(`[{
		"itemId": "pricing-tiers",
		"category": "pricing",
		"name": "Pricing Tiers",
		"variants": ["three-column", "comparison"],
		"allowedGrids": ["grid-3"],
		"props": {
			"title": {"type": "string", "required": true},
			"billing": {"type": "string", "enum": ["monthly", "annual"]}
		}
	}]`)
	if err := catalog.LoadJSON(reg, raw); err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}

	if _, ok := reg.Get("pricing-tiers"); !ok {
		t.Fatal("expected pricing-tiers to be registered")
	}

	validPage := domain.PageSpec{
		Title:  "Home",
		Tokens: map[string]string{"spacing": "md", "accent": "#2563eb"},
		Blocks: []domain.BlockNode{
			{ID: "b1", ItemID: "hero-simple", Variant: "centered", Props: map[string]any{"headline": "Hello"}},
			{ID: "b2", ItemID: "pricing-tiers", Variant: "three-column", Props: map[string]any{"title": "Plans", "billing": "monthly"}},
		},
	}
	if issues := reg.ValidatePage(validPage); len(issues) != 0 {
		t.Fatalf("expected 0 issues for valid page, got: %+v", issues)
	}

	invalidPage := domain.PageSpec{
		Title:  "Broken",
		Tokens: map[string]string{"spacing": "giant"},
		Blocks: []domain.BlockNode{
			{ID: "b1", ItemID: "unknown-block"},
			{ID: "b2", ItemID: "pricing-tiers", Variant: "nonexistent", Props: map[string]any{"billing": "weekly"}},
		},
	}
	issues := reg.ValidatePage(invalidPage)
	codes := map[string]bool{}
	for _, iss := range issues {
		codes[iss.Code] = true
	}
	for _, want := range []string{"invalid_spacing_token", "unknown_block", "invalid_variant", "missing_required_prop", "invalid_prop_enum"} {
		if !codes[want] {
			t.Errorf("expected issue code %q, got: %+v", want, issues)
		}
	}
}
