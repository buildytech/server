package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/buildytech/server/internal/domain"
)

var (
	itemIDRe       = regexp.MustCompile("^[a-z][a-z0-9-]{1,63}$")
	allowedSpacing = map[string]bool{"none": true, "sm": true, "md": true, "lg": true, "xl": true}
	allowedGrids   = map[string]bool{"stack": true, "split": true, "grid-2": true, "grid-3": true, "grid-4": true}
)

// PropRule declares a typed prop contract for a UI8Kit block.
type PropRule struct {
	Type     string   `json:"type"` // "string", "number", "boolean", "array", "object"
	Required bool     `json:"required,omitempty"`
	Enum     []string `json:"enum,omitempty"`
}

// BlockDefinition describes a UI8Kit block and its supported design variants.
type BlockDefinition struct {
	ItemID        string              `json:"itemId"`
	Category      string              `json:"category"`
	Name          string              `json:"name"`
	Description   string              `json:"description,omitempty"`
	Variants      []string            `json:"variants"`
	AllowedGrids  []string            `json:"allowedGrids,omitempty"`
	AllowedTokens []string            `json:"allowedTokens,omitempty"`
	Props         map[string]PropRule `json:"props,omitempty"`
}

// Registry defines the declarative UI8Kit block catalog contract (OCP/DIP).
type Registry interface {
	Register(def BlockDefinition) error
	Get(itemID string) (BlockDefinition, bool)
	List() []BlockDefinition
	ValidatePage(page domain.PageSpec) []domain.ValidationIssue
}

// MemoryRegistry is a thread-safe in-memory UI8Kit block catalog.
type MemoryRegistry struct {
	mu     sync.RWMutex
	blocks map[string]BlockDefinition
}

// NewMemoryRegistry creates an empty MemoryRegistry.
func NewMemoryRegistry() *MemoryRegistry {
	return &MemoryRegistry{blocks: make(map[string]BlockDefinition)}
}

// LoadJSON registers a JSON array of BlockDefinitions into the registry.
func LoadJSON(reg Registry, data []byte) error {
	var defs []BlockDefinition
	if err := json.Unmarshal(data, &defs); err != nil {
		return fmt.Errorf("decode catalog JSON: %w", err)
	}
	for _, d := range defs {
		if err := reg.Register(d); err != nil {
			return fmt.Errorf("register block %q: %w", d.ItemID, err)
		}
	}
	return nil
}

// Register validates and stores a UI8Kit block definition.
func (r *MemoryRegistry) Register(def BlockDefinition) error {
	if !itemIDRe.MatchString(def.ItemID) {
		return fmt.Errorf("invalid itemId %q: must match ^[a-z][a-z0-9-]{1,63}$", def.ItemID)
	}
	if strings.TrimSpace(def.Category) == "" {
		return errors.New("block category must be non-empty")
	}
	if strings.TrimSpace(def.Name) == "" {
		return errors.New("block name must be non-empty")
	}
	if len(def.Variants) == 0 {
		return errors.New("block must declare at least one design variant")
	}
	for _, g := range def.AllowedGrids {
		if !allowedGrids[g] {
			return fmt.Errorf("unsupported UI8Kit grid %q", g)
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.blocks[def.ItemID] = def
	return nil
}

// Get retrieves a block definition by itemId.
func (r *MemoryRegistry) Get(itemID string) (BlockDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	def, ok := r.blocks[itemID]
	return def, ok
}

// List returns all registered block definitions sorted by itemId.
func (r *MemoryRegistry) List() []BlockDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]BlockDefinition, 0, len(r.blocks))
	for _, def := range r.blocks {
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ItemID < out[j].ItemID
	})
	return out
}

// ValidatePage validates a PageSpec against registered UI8Kit blocks, variants, tokens, and prop rules.
func (r *MemoryRegistry) ValidatePage(page domain.PageSpec) []domain.ValidationIssue {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var issues []domain.ValidationIssue
	if strings.TrimSpace(page.Title) == "" {
		issues = append(issues, domain.ValidationIssue{
			Path:    "/page/title",
			Code:    "invalid_page_title",
			Message: "page title must be non-empty",
		})
	}

	for tokenKey, tokenVal := range page.Tokens {
		if strings.TrimSpace(tokenKey) == "" || strings.TrimSpace(tokenVal) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    "/page/tokens/" + tokenKey,
				Code:    "invalid_token",
				Message: "UI8Kit semantic token key and value must be non-empty",
			})
		}
		if tokenKey == "spacing" && !allowedSpacing[tokenVal] {
			issues = append(issues, domain.ValidationIssue{
				Path:    "/page/tokens/spacing",
				Code:    "invalid_spacing_token",
				Message: fmt.Sprintf("unsupported UI8Kit spacing token %q", tokenVal),
			})
		}
	}

	seenIDs := make(map[string]bool, len(page.Blocks))
	for i, blk := range page.Blocks {
		bPath := fmt.Sprintf("/page/blocks/%d", i)
		if strings.TrimSpace(blk.ID) == "" {
			issues = append(issues, domain.ValidationIssue{
				Path:    bPath + "/id",
				Code:    "missing_block_id",
				Message: "block id must be non-empty",
			})
		} else if seenIDs[blk.ID] {
			issues = append(issues, domain.ValidationIssue{
				Path:    bPath + "/id",
				Code:    "duplicate_block_id",
				Message: fmt.Sprintf("duplicate block id %q", blk.ID),
			})
		} else {
			seenIDs[blk.ID] = true
		}

		def, ok := r.blocks[blk.ItemID]
		if !ok {
			issues = append(issues, domain.ValidationIssue{
				Path:    bPath + "/itemId",
				Code:    "unknown_block",
				Message: fmt.Sprintf("block %q is not registered in UI8Kit catalog", blk.ItemID),
			})
			continue
		}

		if blk.Variant != "" && !containsString(def.Variants, blk.Variant) {
			issues = append(issues, domain.ValidationIssue{
				Path:    bPath + "/variant",
				Code:    "invalid_variant",
				Message: fmt.Sprintf("variant %q is not allowed for block %q", blk.Variant, blk.ItemID),
			})
		}

		issues = append(issues, validateBlockProps(bPath, def, blk.Props)...)
	}
	return issues
}

func validateBlockProps(bPath string, def BlockDefinition, props map[string]any) []domain.ValidationIssue {
	var issues []domain.ValidationIssue
	for propName, rule := range def.Props {
		val, exists := props[propName]
		if !exists || val == nil {
			if rule.Required {
				issues = append(issues, domain.ValidationIssue{
					Path:    fmt.Sprintf("%s/props/%s", bPath, propName),
					Code:    "missing_required_prop",
					Message: fmt.Sprintf("required prop %q is missing on block %q", propName, def.ItemID),
				})
			}
			continue
		}
		if !matchesPropType(val, rule.Type) {
			issues = append(issues, domain.ValidationIssue{
				Path:    fmt.Sprintf("%s/props/%s", bPath, propName),
				Code:    "invalid_prop_type",
				Message: fmt.Sprintf("prop %q must be of type %q", propName, rule.Type),
			})
			continue
		}
		if len(rule.Enum) > 0 {
			if s, ok := val.(string); ok && !containsString(rule.Enum, s) {
				issues = append(issues, domain.ValidationIssue{
					Path:    fmt.Sprintf("%s/props/%s", bPath, propName),
					Code:    "invalid_prop_enum",
					Message: fmt.Sprintf("prop %q value %q is not in allowed enum", propName, s),
				})
			}
		}
	}
	return issues
}

func matchesPropType(val any, expected string) bool {
	switch expected {
	case "", "any":
		return true
	case "string":
		_, ok := val.(string)
		return ok
	case "number":
		switch val.(type) {
		case float64, float32, int, int64, json.Number:
			return true
		default:
			return false
		}
	case "boolean":
		_, ok := val.(bool)
		return ok
	case "array":
		_, ok := val.([]any)
		return ok
	case "object":
		_, ok := val.(map[string]any)
		return ok
	default:
		return true
	}
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
