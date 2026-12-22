package domain

import (
	"encoding/json"
	"time"
)

// EntitySchemaURN is the canonical schema identifier for Entity v3 models.
const EntitySchemaURN = "urn:smarty-cab:entity:3"

// Project is the aggregate root managed by buildytech/server.
type Project struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Page      PageSpec         `json:"page"`
	Entity    *EntityExtension `json:"entity,omitempty"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
}

// PageSpec describes the visual block tree and design tokens for a project.
type PageSpec struct {
	Title  string            `json:"title"`
	Theme  string            `json:"theme,omitempty"`
	Tokens map[string]string `json:"tokens,omitempty"`
	Blocks []BlockNode       `json:"blocks"`
}

// BlockNode is a single UI8Kit block instance on a page.
type BlockNode struct {
	ID      string         `json:"id"`
	ItemID  string         `json:"itemId"`
	Variant string         `json:"variant,omitempty"`
	Props   map[string]any `json:"props,omitempty"`
}

// EntityExtension holds the Entity v3 model, site graph, mutations, and seed rows.
type EntityExtension struct {
	Model       json.RawMessage            `json:"model"`
	Fingerprint string                     `json:"fingerprint,omitempty"`
	SiteGraph   *SiteGraphV1               `json:"siteGraph,omitempty"`
	Mutations   map[string]MutationBinding `json:"mutations,omitempty"`
	Seeds       map[string][]SeedRecord    `json:"seeds,omitempty"`
}

// SeedRecord is a single row of seed data for a collection.
type SeedRecord map[string]any

// EntitySchema is the typed projection of an Entity v3 model used by offline validators.
type EntitySchema struct {
	Schema      string             `json:"$schema"`
	Version     int                `json:"version"`
	Name        string             `json:"name"`
	Collections []EntityCollection `json:"collections"`
}

// EntityCollection describes a single collection in an Entity v3 schema.
type EntityCollection struct {
	Name       string        `json:"name"`
	Title      string        `json:"title,omitempty"`
	IDStrategy string        `json:"idStrategy,omitempty"`
	Singleton  bool          `json:"singleton,omitempty"`
	Versioned  bool          `json:"versioned,omitempty"`
	Timestamps bool          `json:"timestamps,omitempty"`
	Fields     []EntityField `json:"fields"`
}

// EntityField describes a single field on an EntityCollection.
type EntityField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
	Nullable bool   `json:"nullable,omitempty"`
	Unique   bool   `json:"unique,omitempty"`
	Default  any    `json:"default,omitempty"`
}

// SiteGraphV1 defines multi-page routes and navigation for a site.
type SiteGraphV1 struct {
	SchemaVersion int           `json:"schemaVersion"`
	HomePath      string        `json:"homePath"`
	Routes        []SiteRoute   `json:"routes"`
	Navigation    []SiteNavItem `json:"navigation"`
}

// SiteRoute defines a single static, collection-list, or collection-detail route.
type SiteRoute struct {
	Path       string `json:"path"`
	PageSlug   string `json:"pageSlug"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	Collection string `json:"collection,omitempty"`
	SlugParam  string `json:"slugParam,omitempty"`
	ParentPath string `json:"parentPath,omitempty"`
}

// SiteNavItem defines a navigation entry targeting a route in SiteGraphV1.
type SiteNavItem struct {
	Label string `json:"label"`
	Path  string `json:"path"`
	Order int    `json:"order,omitempty"`
}

// ResolvedRoute is a concrete URL path expanded from SiteGraphV1 and seed records.
type ResolvedRoute struct {
	Path       string `json:"path"`
	Template   string `json:"template"`
	PageSlug   string `json:"pageSlug"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	Collection string `json:"collection,omitempty"`
	Slug       string `json:"slug,omitempty"`
}

// MutationBinding binds a form block (e.g. lead-form-simple) to an Entity collection.
type MutationBinding struct {
	Kind           string          `json:"kind"`
	Collection     string          `json:"collection"`
	Endpoint       string          `json:"endpoint"`
	HoneypotField  string          `json:"honeypotField,omitempty"`
	SubmitLabel    string          `json:"submitLabel"`
	SuccessMessage string          `json:"successMessage"`
	Fields         []MutationField `json:"fields"`
}

// MutationField describes an input field in a MutationBinding.
type MutationField struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	InputType string `json:"inputType"`
	Required  bool   `json:"required,omitempty"`
}

// ValidationIssue is a structured fail-closed contract violation.
type ValidationIssue struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ValidationReport aggregates catalog and entity validation outcomes.
type ValidationReport struct {
	Valid  bool              `json:"valid"`
	Issues []ValidationIssue `json:"issues"`
}

// TargetInfo describes a registered stack exporter.
type TargetInfo struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Stack       string   `json:"stack"`
	Description string   `json:"description"`
	Features    []string `json:"features,omitempty"`
}

// ExportResult holds a deterministic exported ZIP archive and its metadata.
type ExportResult struct {
	Target      string    `json:"target"`
	Filename    string    `json:"filename"`
	SHA256      string    `json:"sha256"`
	SizeBytes   int       `json:"sizeBytes"`
	FileCount   int       `json:"fileCount"`
	GeneratedAt time.Time `json:"generatedAt"`
	Archive     []byte    `json:"-"`
}
