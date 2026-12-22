package laravelgo

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/export"
)

const TargetID = "laravel-go-ssr"

// Exporter packages a Project as a self-contained Go SSR web application with strict CSP.
type Exporter struct {
	gate *entity.Gate
}

// NewExporter creates a laravel-go-ssr Exporter.
func NewExporter(gate *entity.Gate) *Exporter {
	if gate == nil {
		gate = entity.NewGate()
	}
	return &Exporter{gate: gate}
}

func (e *Exporter) Target() domain.TargetInfo {
	return domain.TargetInfo{
		ID:          TargetID,
		Name:        "Laravel Go SSR",
		Stack:       "go-ssr",
		Description: "Self-contained Go SSR multi-page binary with UI8Kit CSS tokens, strict CSP, and native HTML forms.",
		Features:    []string{"multi-page", "strict-csp", "lead-form-simple", "deterministic-zip"},
	}
}

func (e *Exporter) Export(_ context.Context, project domain.Project, opts export.Options) (*domain.ExportResult, error) {
	if project.Entity != nil {
		if issues := e.gate.ValidateExtension(project.Entity); len(issues) > 0 {
			return nil, &export.ValidationError{Issues: issues}
		}
	}

	modPath := strings.TrimSpace(opts.ModulePath)
	if modPath == "" {
		slug := sanitizeSlug(project.ID)
		if slug == "" {
			slug = "site"
		}
		modPath = "example.com/buildy/" + slug
	}

	siteJSON, err := buildSiteJSON(project)
	if err != nil {
		return nil, err
	}

	readmeText := fmt.Sprintf("# %s\n\nGenerated Go SSR site (%s).\n\nRun tests: go test ./...\nBuild binary: go build -o site .\n", project.Name, TargetID)

	files := map[string][]byte{
		"go.mod":                        []byte(fmt.Sprintf("module %s\n\ngo 1.22\n", modPath)),
		"main.go":                       []byte(strings.ReplaceAll(mainGoTemplate, "__MODULE__", modPath)),
		"internal/web/web.go":           []byte(webGoTemplate),
		"internal/web/web_test.go":      []byte(strings.ReplaceAll(webTestGoTemplate, "__MODULE__", modPath)),
		"internal/web/assets/site.json": siteJSON,
		"internal/web/assets/page.html": []byte(pageHTMLTemplate),
		"internal/web/static/theme.css": []byte(themeCSS),
		"internal/web/static/app.css":   []byte(appCSS),
		"README.md":                     []byte(readmeText),
	}

	archive, sum, err := export.BuildDeterministicZIP(files)
	if err != nil {
		return nil, err
	}

	return &domain.ExportResult{
		Target:      TargetID,
		Filename:    sanitizeSlug(project.ID) + "-" + TargetID + ".zip",
		SHA256:      sum,
		SizeBytes:   len(archive),
		FileCount:   len(files),
		GeneratedAt: export.FixedEpoch,
		Archive:     archive,
	}, nil
}

func buildSiteJSON(project domain.Project) ([]byte, error) {
	var routes []domain.ResolvedRoute
	var nav []domain.SiteNavItem
	var modelName, fp string
	var form map[string]any

	if project.Entity != nil {
		routes = entity.ResolveRoutes(project.Entity.SiteGraph, project.Entity.Seeds)
		nav = entity.ResolveNavigation(project.Entity.SiteGraph)
		var schema domain.EntitySchema
		if json.Unmarshal(project.Entity.Model, &schema) == nil {
			modelName = schema.Name
		}
		if computed, err := entity.FingerprintV3(project.Entity.Model); err == nil {
			fp = computed
		}
		if len(project.Entity.Mutations) > 0 {
			keys := make([]string, 0, len(project.Entity.Mutations))
			for k := range project.Entity.Mutations {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			m := project.Entity.Mutations[keys[0]]
			form = map[string]any{
				"collection":     m.Collection,
				"endpoint":       m.Endpoint,
				"honeypotField":  m.HoneypotField,
				"submitLabel":    m.SubmitLabel,
				"successMessage": m.SuccessMessage,
				"fields":         m.Fields,
			}
		}
	} else {
		routes = entity.ResolveRoutes(nil, nil)
		nav = []domain.SiteNavItem{{Label: "Home", Path: "/", Order: 1}}
	}

	blocks := make([]map[string]any, 0, len(project.Page.Blocks))
	for _, b := range project.Page.Blocks {
		entry := map[string]any{"itemId": b.ItemID, "variant": b.Variant}
		if h, ok := b.Props["headline"].(string); ok {
			entry["headline"] = h
		} else if t, ok := b.Props["title"].(string); ok {
			entry["headline"] = t
		}
		if body, ok := b.Props["body"].(string); ok {
			entry["body"] = body
		} else if sub, ok := b.Props["subhead"].(string); ok {
			entry["body"] = sub
		}
		blocks = append(blocks, entry)
	}

	payload := map[string]any{
		"projectId":   project.ID,
		"name":        project.Name,
		"title":       project.Page.Title,
		"modelName":   modelName,
		"fingerprint": fp,
		"routes":      routes,
		"navigation":  nav,
		"blocks":      blocks,
	}
	if form != nil {
		payload["form"] = form
	}
	return json.MarshalIndent(payload, "", "  ")
}

func sanitizeSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "site"
	}
	return b.String()
}
