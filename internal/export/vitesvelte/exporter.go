package vitesvelte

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

const TargetID = "vite-svelte-spa"

// Exporter packages a Project as a Vite + Svelte 5 SPA bundle with typed Entity client.
type Exporter struct {
	gate *entity.Gate
}

// NewExporter creates a vite-svelte-spa Exporter.
func NewExporter(gate *entity.Gate) *Exporter {
	if gate == nil {
		gate = entity.NewGate()
	}
	return &Exporter{gate: gate}
}

func (e *Exporter) Target() domain.TargetInfo {
	return domain.TargetInfo{
		ID:          TargetID,
		Name:        "Vite Svelte SPA",
		Stack:       "svelte-spa",
		Description: "Deterministic Vite + Svelte 5 SPA with routes.json, entity-client.ts, and LeadFormSimple.svelte.",
		Features:    []string{"multi-page", "entity-client", "lead-form-simple", "deterministic-zip"},
	}
}

func (e *Exporter) Export(_ context.Context, project domain.Project, _ export.Options) (*domain.ExportResult, error) {
	if project.Entity != nil {
		if issues := e.gate.ValidateExtension(project.Entity); len(issues) > 0 {
			return nil, &export.ValidationError{Issues: issues}
		}
	}

	var routes []domain.ResolvedRoute
	var nav []domain.SiteNavItem
	var mutations map[string]domain.MutationBinding
	if project.Entity != nil {
		routes = entity.ResolveRoutes(project.Entity.SiteGraph, project.Entity.Seeds)
		nav = entity.ResolveNavigation(project.Entity.SiteGraph)
		mutations = project.Entity.Mutations
	} else {
		routes = entity.ResolveRoutes(nil, nil)
		nav = []domain.SiteNavItem{{Label: "Home", Path: "/", Order: 1}}
	}

	routesJSON, err := json.MarshalIndent(map[string]any{
		"routes":     routes,
		"navigation": nav,
	}, "", "  ")
	if err != nil {
		return nil, err
	}

	manifestJSON, err := json.MarshalIndent(map[string]any{
		"projectId": project.ID,
		"name":      project.Name,
		"target":    TargetID,
		"page":      project.Page,
		"mutations": sortedMutationList(mutations),
	}, "", "  ")
	if err != nil {
		return nil, err
	}

	pkgJSON := fmt.Sprintf(`{
  "name": "%s",
  "private": true,
  "version": "0.1.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build"
  },
  "devDependencies": {
    "@sveltejs/vite-plugin-svelte": "^5.0.0",
    "svelte": "^5.0.0",
    "vite": "^6.0.0"
  }
}
`, sanitizeSlug(project.ID))

	files := map[string][]byte{
		"package.json":                  []byte(pkgJSON),
		"manifest.json":                 manifestJSON,
		"src/data/routes.json":          routesJSON,
		"src/lib/entity-client.ts":      []byte(entityClientTS),
		"src/lib/LeadFormSimple.svelte": []byte(leadFormSvelte),
		"src/theme.css":                 []byte(spaThemeCSS),
		"README.md":                     []byte(fmt.Sprintf("# %s\n\nGenerated Vite + Svelte 5 SPA (%s).\n", project.Name, TargetID)),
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

func sortedMutationList(m map[string]domain.MutationBinding) []map[string]any {
	if len(m) == 0 {
		return []map[string]any{}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		out = append(out, map[string]any{"id": k, "binding": m[k]})
	}
	return out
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

const spaThemeCSS = `:root {
  --bg: #ffffff;
  --surface: #f8fafc;
  --border: #e2e8f0;
  --text: #0f172a;
  --muted: #475569;
  --accent: #0f172a;
  --accent-contrast: #ffffff;
}
`

const entityClientTS = `export interface MutationSubmitResult {
  ok: boolean;
  offline: boolean;
  status: number;
}

export async function submitEntityMutation(
  endpoint: string,
  payload: Record<string, string>
): Promise<MutationSubmitResult> {
  const base = (import.meta as unknown as { env?: Record<string, string> }).env?.VITE_ENTITY_API_URL ?? "";
  if (!base) {
    return { ok: true, offline: true, status: 201 };
  }
  const res = await fetch(base.replace(/\/$/, "") + endpoint, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload)
  });
  return { ok: res.ok, offline: false, status: res.status };
}
`

const leadFormSvelte = `<script lang="ts">
  import { submitEntityMutation } from "./entity-client";

  let { endpoint = "/contact", submitLabel = "Send message", successMessage = "Thank you." } = $props();
  let name = $state("");
  let email = $state("");
  let message = $state("");
  let done = $state(false);

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    const res = await submitEntityMutation(endpoint, { name, email, message });
    if (res.ok) done = true;
  }
<\/script>

<form onsubmit={handleSubmit}>
  {#if done}
    <p>{successMessage}</p>
  {:else}
    <label>Name <input bind:value={name} required /></label>
    <label>Email <input type="email" bind:value={email} required /></label>
    <label>Message <textarea bind:value={message}></textarea></label>
    <button type="submit">{submitLabel}</button>
  {/if}
</form>
`
