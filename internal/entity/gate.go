package entity

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/buildytech/server/internal/domain"
)

var routePathRe = regexp.MustCompile(`^/(?:[a-z0-9:_-]+(?:/[a-z0-9:_-]+)*)?$`)

var validRouteKinds = map[string]bool{
	"static":            true,
	"collection-list":   true,
	"collection-detail": true,
}

var validInputTypes = map[string]bool{
	"text":     true,
	"email":    true,
	"tel":      true,
	"textarea": true,
}

// Gate validates Entity v3 models, SiteGraphV1, and MutationBindings offline (fail-closed).
type Gate struct{}

// NewGate constructs an offline Entity v3 Gate.
func NewGate() *Gate {
	return &Gate{}
}

// ValidateExtension validates the entire EntityExtension including model, fingerprint, site graph, and mutations.
func (g *Gate) ValidateExtension(ext *domain.EntityExtension) []domain.ValidationIssue {
	if ext == nil {
		return nil
	}

	var issues []domain.ValidationIssue
	schema, schemaIssues := g.parseAndValidateModel(ext.Model)
	issues = append(issues, schemaIssues...)
	if schema == nil {
		return issues
	}

	computedFP, err := FingerprintV3(ext.Model)
	if err != nil {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/model",
			Code:    "fingerprint_error",
			Message: err.Error(),
		})
	} else if ext.Fingerprint != "" && ext.Fingerprint != computedFP {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/fingerprint",
			Code:    "fingerprint_mismatch",
			Message: fmt.Sprintf("expected fingerprint %q, got %q", computedFP, ext.Fingerprint),
		})
	}

	if ext.SiteGraph != nil {
		issues = append(issues, g.ValidateSiteGraph(ext.SiteGraph, schema)...)
	}
	if ext.Mutations != nil {
		issues = append(issues, g.ValidateMutations(ext.Mutations, schema)...)
	}
	return issues
}

func (g *Gate) parseAndValidateModel(raw json.RawMessage) (*domain.EntitySchema, []domain.ValidationIssue) {
	if len(raw) == 0 {
		return nil, []domain.ValidationIssue{{
			Path:    "/entity/model",
			Code:    "missing_model",
			Message: "entity model is required",
		}}
	}
	var schema domain.EntitySchema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, []domain.ValidationIssue{{
			Path:    "/entity/model",
			Code:    "invalid_model_json",
			Message: fmt.Sprintf("failed to parse entity model: %v", err),
		}}
	}

	var issues []domain.ValidationIssue
	if schema.Schema != domain.EntitySchemaURN {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/model/$schema",
			Code:    "invalid_schema_urn",
			Message: fmt.Sprintf("expected $schema %q", domain.EntitySchemaURN),
		})
	}
	if schema.Version != 3 {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/model/version",
			Code:    "invalid_version",
			Message: "entity model version must be 3",
		})
	}
	if strings.TrimSpace(schema.Name) == "" {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/model/name",
			Code:    "invalid_name",
			Message: "entity model name must be non-empty",
		})
	}
	if len(schema.Collections) == 0 {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/model/collections",
			Code:    "empty_collections",
			Message: "entity model must define at least one collection",
		})
	}

	seenCols := make(map[string]bool, len(schema.Collections))
	for i, col := range schema.Collections {
		cPath := fmt.Sprintf("/entity/model/collections/%d", i)
		if strings.TrimSpace(col.Name) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    cPath + "/name",
				Code:    "invalid_collection_name",
				Message: "collection name must be non-empty",
			})
			continue
		}
		if seenCols[col.Name] {
			issues = append(issues, domain.ValidationIssue{
				Path:    cPath + "/name",
				Code:    "duplicate_collection",
				Message: fmt.Sprintf("duplicate collection %q", col.Name),
			})
		}
		seenCols[col.Name] = true
		if len(col.Fields) == 0 {
			issues = append(issues, domain.ValidationIssue{
				Path:    cPath + "/fields",
				Code:    "empty_fields",
				Message: fmt.Sprintf("collection %q must define at least one field", col.Name),
			})
		}
	}
	return &schema, issues
}

// ValidateSiteGraph validates SiteGraphV1 routes, parent hierarchy acyclicity, and navigation links.
func (g *Gate) ValidateSiteGraph(graph *domain.SiteGraphV1, schema *domain.EntitySchema) []domain.ValidationIssue {
	if graph == nil {
		return nil
	}
	var issues []domain.ValidationIssue
	if graph.SchemaVersion != 1 {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/siteGraph/schemaVersion",
			Code:    "invalid_schema_version",
			Message: "siteGraph schemaVersion must be 1",
		})
	}
	if graph.HomePath != "/" {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/siteGraph/homePath",
			Code:    "invalid_home_path",
			Message: `siteGraph homePath must be "/"`,
		})
	}
	if len(graph.Routes) == 0 {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/siteGraph/routes",
			Code:    "invalid_routes",
			Message: "siteGraph routes must be non-empty",
		})
		return issues
	}

	colsByName := make(map[string]domain.EntityCollection, len(schema.Collections))
	for _, c := range schema.Collections {
		colsByName[c.Name] = c
	}

	seenPaths := make(map[string]bool, len(graph.Routes))
	parents := make(map[string]string)

	for i, route := range graph.Routes {
		rPath := fmt.Sprintf("/entity/siteGraph/routes/%d", i)
		if !routePathRe.MatchString(route.Path) {
			issues = append(issues, domain.ValidationIssue{
				Path:    rPath + "/path",
				Code:    "invalid_route_path",
				Message: "route path must start with / and use lowercase segments",
			})
		} else if seenPaths[route.Path] {
			issues = append(issues, domain.ValidationIssue{
				Path:    rPath + "/path",
				Code:    "duplicate_route",
				Message: fmt.Sprintf("duplicate route path %q", route.Path),
			})
		} else {
			seenPaths[route.Path] = true
		}

		if strings.TrimSpace(route.PageSlug) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    rPath + "/pageSlug",
				Code:    "invalid_page_slug",
				Message: "pageSlug must be non-empty",
			})
		}
		if strings.TrimSpace(route.Title) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    rPath + "/title",
				Code:    "invalid_title",
				Message: "route title must be non-empty",
			})
		}
		if !validRouteKinds[route.Kind] {
			issues = append(issues, domain.ValidationIssue{
				Path:    rPath + "/kind",
				Code:    "invalid_route_kind",
				Message: `kind must be "static", "collection-list", or "collection-detail"`,
			})
		}
		if route.Kind == "collection-list" || route.Kind == "collection-detail" {
			if _, ok := colsByName[route.Collection]; !ok {
				issues = append(issues, domain.ValidationIssue{
					Path:    rPath + "/collection",
					Code:    "unknown_collection",
					Message: fmt.Sprintf("route collection %q not found", route.Collection),
				})
			}
		}
		if route.Kind == "collection-detail" {
			if strings.TrimSpace(route.SlugParam) == "" {
				issues = append(issues, domain.ValidationIssue{
					Path:    rPath + "/slugParam",
					Code:    "invalid_slug_param",
					Message: "collection-detail route requires slugParam",
				})
			} else if !strings.Contains(route.Path, ":"+route.SlugParam) {
				issues = append(issues, domain.ValidationIssue{
					Path:    rPath + "/path",
					Code:    "invalid_slug_param",
					Message: fmt.Sprintf("route path must contain \":%s\"", route.SlugParam),
				})
			}
		}
		if route.ParentPath != "" {
			if !routePathRe.MatchString(route.ParentPath) {
				issues = append(issues, domain.ValidationIssue{
					Path:    rPath + "/parentPath",
					Code:    "invalid_parent_path",
					Message: "parentPath must be a valid route path",
				})
			} else if route.Path != "" {
				parents[route.Path] = route.ParentPath
			}
		}
	}

	if !seenPaths["/"] {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/entity/siteGraph/routes",
			Code:    "missing_home_route",
			Message: `siteGraph must define the "/" home route`,
		})
	}

	for child, parent := range parents {
		if !seenPaths[parent] {
			issues = append(issues, domain.ValidationIssue{
				Path:    "/entity/siteGraph/routes",
				Code:    "unknown_parent_route",
				Message: fmt.Sprintf("route %q references unknown parent %q", child, parent),
			})
		}
	}

	issues = append(issues, detectParentCycles(parents)...)

	for i, nav := range graph.Navigation {
		nPath := fmt.Sprintf("/entity/siteGraph/navigation/%d", i)
		if strings.TrimSpace(nav.Label) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    nPath + "/label",
				Code:    "invalid_nav_label",
				Message: "navigation label must be non-empty",
			})
		}
		if !seenPaths[nav.Path] {
			issues = append(issues, domain.ValidationIssue{
				Path:    nPath + "/path",
				Code:    "unknown_nav_target",
				Message: fmt.Sprintf("navigation target %q does not exist in routes", nav.Path),
			})
		}
	}

	return issues
}

func detectParentCycles(parents map[string]string) []domain.ValidationIssue {
	var issues []domain.ValidationIssue
	for start := range parents {
		seen := map[string]bool{start: true}
		cur, ok := parents[start]
		for ok {
			if seen[cur] {
				issues = append(issues, domain.ValidationIssue{
					Path:    "/entity/siteGraph/routes",
					Code:    "route_cycle",
					Message: fmt.Sprintf("parent route cycle detected at %q", start),
				})
				break
			}
			seen[cur] = true
			cur, ok = parents[cur]
		}
	}
	return issues
}

// ValidateMutations validates mutation bindings (e.g. lead-form-simple) against the Entity schema.
func (g *Gate) ValidateMutations(mutations map[string]domain.MutationBinding, schema *domain.EntitySchema) []domain.ValidationIssue {
	colsByName := make(map[string]domain.EntityCollection, len(schema.Collections))
	for _, c := range schema.Collections {
		colsByName[c.Name] = c
	}

	var issues []domain.ValidationIssue
	for id, m := range mutations {
		mPath := fmt.Sprintf("/entity/mutations/%s", id)
		if m.Kind != "lead-form-simple" {
			issues = append(issues, domain.ValidationIssue{
				Path:    mPath + "/kind",
				Code:    "invalid_mutation_kind",
				Message: `unsupported mutation kind (expected "lead-form-simple")`,
			})
		}
		col, ok := colsByName[m.Collection]
		if !ok {
			issues = append(issues, domain.ValidationIssue{
				Path:    mPath + "/collection",
				Code:    "unknown_collection",
				Message: fmt.Sprintf("mutation collection %q not found", m.Collection),
			})
			continue
		}
		if !routePathRe.MatchString(m.Endpoint) {
			issues = append(issues, domain.ValidationIssue{
				Path:    mPath + "/endpoint",
				Code:    "invalid_endpoint",
				Message: "mutation endpoint must be a valid /path",
			})
		}
		if strings.TrimSpace(m.SubmitLabel) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    mPath + "/submitLabel",
				Code:    "invalid_label",
				Message: "submitLabel must be non-empty",
			})
		}
		if strings.TrimSpace(m.SuccessMessage) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    mPath + "/successMessage",
				Code:    "invalid_label",
				Message: "successMessage must be non-empty",
			})
		}

		colFields := make(map[string]domain.EntityField, len(col.Fields))
		for _, f := range col.Fields {
			colFields[f.Name] = f
		}
		if m.HoneypotField != "" {
			if _, collides := colFields[m.HoneypotField]; collides {
				issues = append(issues, domain.ValidationIssue{
					Path:    mPath + "/honeypotField",
					Code:    "honeypot_collision",
					Message: fmt.Sprintf("honeypotField %q collides with a collection field", m.HoneypotField),
				})
			}
		}
		if len(m.Fields) == 0 {
			issues = append(issues, domain.ValidationIssue{
				Path:    mPath + "/fields",
				Code:    "invalid_mutation_fields",
				Message: "mutation fields must be non-empty",
			})
			continue
		}

		covered := make(map[string]bool, len(m.Fields))
		for i, f := range m.Fields {
			fPath := fmt.Sprintf("%s/fields/%d", mPath, i)
			if _, exists := colFields[f.Name]; !exists {
				issues = append(issues, domain.ValidationIssue{
					Path:    fPath + "/name",
					Code:    "unknown_entity_field",
					Message: fmt.Sprintf("field %q not found on %q", f.Name, col.Name),
				})
			} else {
				covered[f.Name] = true
			}
			if strings.TrimSpace(f.Label) == "" {
				issues = append(issues, domain.ValidationIssue{
					Path:    fPath + "/label",
					Code:    "invalid_label",
					Message: "field label must be non-empty",
				})
			}
			if !validInputTypes[f.InputType] {
				issues = append(issues, domain.ValidationIssue{
					Path:    fPath + "/inputType",
					Code:    "invalid_input_type",
					Message: "invalid inputType",
				})
			}
		}
		for _, cf := range col.Fields {
			if cf.Required && cf.Default == nil && !covered[cf.Name] {
				issues = append(issues, domain.ValidationIssue{
					Path:    mPath + "/fields",
					Code:    "missing_required_field",
					Message: fmt.Sprintf("form for %q must include required field %q", col.Name, cf.Name),
				})
			}
		}
	}
	return issues
}
