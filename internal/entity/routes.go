package entity

import (
	"fmt"
	"sort"
	"strings"

	"github.com/buildytech/server/internal/domain"
)

// ResolveRoutes deterministically expands SiteGraphV1 routes using seed records
// for collection-detail templates (e.g. /products/:slug -> /products/espresso-blend).
func ResolveRoutes(graph *domain.SiteGraphV1, seeds map[string][]domain.SeedRecord) []domain.ResolvedRoute {
	if graph == nil {
		return []domain.ResolvedRoute{{
			Path:     "/",
			Template: "/",
			PageSlug: "home",
			Title:    "Home",
			Kind:     "static",
		}}
	}

	resolved := make([]domain.ResolvedRoute, 0, len(graph.Routes))
	for _, r := range graph.Routes {
		if r.Kind != "collection-detail" {
			resolved = append(resolved, domain.ResolvedRoute{
				Path:       r.Path,
				Template:   r.Path,
				PageSlug:   r.PageSlug,
				Title:      r.Title,
				Kind:       r.Kind,
				Collection: r.Collection,
			})
			continue
		}

		records := seeds[r.Collection]
		if len(records) == 0 {
			continue
		}
		slugKey := r.SlugParam
		if slugKey == "" {
			slugKey = "slug"
		}
		for _, rec := range records {
			rawSlug, ok := rec[slugKey]
			if !ok {
				rawSlug = rec["slug"]
			}
			slug := strings.TrimSpace(fmt.Sprint(rawSlug))
			if slug == "" || slug == "<nil>" {
				continue
			}
			concretePath := strings.ReplaceAll(r.Path, ":"+slugKey, slug)
			title := r.Title
			if t, ok := rec["title"].(string); ok && strings.TrimSpace(t) != "" {
				title = t
			} else if n, ok := rec["name"].(string); ok && strings.TrimSpace(n) != "" {
				title = n
			}
			resolved = append(resolved, domain.ResolvedRoute{
				Path:       concretePath,
				Template:   r.Path,
				PageSlug:   r.PageSlug,
				Title:      title,
				Kind:       r.Kind,
				Collection: r.Collection,
				Slug:       slug,
			})
		}
	}

	sort.Slice(resolved, func(i, j int) bool {
		if resolved[i].Path == "/" {
			return true
		}
		if resolved[j].Path == "/" {
			return false
		}
		return resolved[i].Path < resolved[j].Path
	})
	return resolved
}

// ResolveNavigation returns navigation items sorted by order, then label, then path.
func ResolveNavigation(graph *domain.SiteGraphV1) []domain.SiteNavItem {
	if graph == nil || len(graph.Navigation) == 0 {
		return nil
	}
	nav := make([]domain.SiteNavItem, len(graph.Navigation))
	copy(nav, graph.Navigation)
	sort.SliceStable(nav, func(i, j int) bool {
		if nav[i].Order != nav[j].Order {
			return nav[i].Order < nav[j].Order
		}
		if nav[i].Label != nav[j].Label {
			return nav[i].Label < nav[j].Label
		}
		return nav[i].Path < nav[j].Path
	})
	return nav
}
