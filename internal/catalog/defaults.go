package catalog

// NewDefaultRegistry returns a MemoryRegistry seeded with baseline UI8Kit blocks.
// Additional blocks and design variants can be registered declaratively at runtime.
func NewDefaultRegistry() *MemoryRegistry {
	reg := NewMemoryRegistry()
	defaults := []BlockDefinition{
		{
			ItemID:       "header-simple",
			Category:     "navigation",
			Name:         "Simple Header",
			Description:  "Top navigation bar with brand and CTA.",
			Variants:     []string{"default", "minimal", "sticky"},
			AllowedGrids: []string{"split"},
			Props: map[string]PropRule{
				"brand": {Type: "string", Required: true},
			},
		},
		{
			ItemID:       "hero-simple",
			Category:     "hero",
			Name:         "Simple Hero",
			Description:  "Primary landing hero with badge, headline, and CTA.",
			Variants:     []string{"centered", "split", "editorial"},
			AllowedGrids: []string{"stack", "split"},
			Props: map[string]PropRule{
				"headline": {Type: "string", Required: true},
				"subhead":  {Type: "string"},
				"badge":    {Type: "string"},
				"ctaLabel": {Type: "string"},
				"ctaHref":  {Type: "string"},
			},
		},
		{
			ItemID:       "features-simple",
			Category:     "features",
			Name:         "Simple Features",
			Description:  "Multi-column feature cards grid.",
			Variants:     []string{"cards", "minimal", "bordered"},
			AllowedGrids: []string{"grid-2", "grid-3", "grid-4"},
			Props: map[string]PropRule{
				"title": {Type: "string", Required: true},
			},
		},
		{
			ItemID:       "split-simple",
			Category:     "content",
			Name:         "Simple Split",
			Description:  "Two-column content and media showcase.",
			Variants:     []string{"media-right", "media-left"},
			AllowedGrids: []string{"split"},
			Props: map[string]PropRule{
				"title": {Type: "string", Required: true},
				"body":  {Type: "string"},
			},
		},
		{
			ItemID:       "lead-form-simple",
			Category:     "forms",
			Name:         "Simple Lead Form",
			Description:  "Native HTML / Entity-bound lead capture form.",
			Variants:     []string{"default", "card", "inline"},
			AllowedGrids: []string{"stack"},
			Props: map[string]PropRule{
				"title":      {Type: "string", Required: true},
				"mutationId": {Type: "string"},
			},
		},
		{
			ItemID:       "footer-simple",
			Category:     "footer",
			Name:         "Simple Footer",
			Description:  "Clean site footer with brand and copyright.",
			Variants:     []string{"default", "compact"},
			AllowedGrids: []string{"split", "stack"},
			Props: map[string]PropRule{
				"brand": {Type: "string", Required: true},
			},
		},
	}
	for _, d := range defaults {
		_ = reg.Register(d)
	}
	return reg
}
