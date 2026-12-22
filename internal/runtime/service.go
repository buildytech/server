package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/buildytech/server/internal/catalog"
	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/entity"
	"github.com/buildytech/server/internal/provider"
	"github.com/buildytech/server/internal/store"
)

// ValidationError is returned when a Build proposal fails UI8Kit catalog or Entity Gate validation.
type ValidationError struct {
	Response *RunResponse
	Issues   []domain.ValidationIssue
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("build proposal rejected by %d validation issue(s)", len(e.Issues))
}

// ProviderStatus reports readiness of a single registered provider without exposing secrets.
type ProviderStatus struct {
	Name       string `json:"name"`
	Configured bool   `json:"configured"`
	State      string `json:"state"`
}

// RoleRouteStatus reports the active routing rule and availability for a role.
type RoleRouteStatus struct {
	Role      provider.Role `json:"role"`
	Provider  string        `json:"provider"`
	Model     string        `json:"model,omitempty"`
	Available bool          `json:"available"`
	Fallbacks []string      `json:"fallbacks,omitempty"`
}

// StatusReport is the response of GET /v1/runtime/status and /runtime/v1/status.
type StatusReport struct {
	Runtime      string            `json:"runtime"`
	Ready        bool              `json:"ready"`
	Providers    []ProviderStatus  `json:"providers"`
	Roles        []RoleRouteStatus `json:"roles"`
	Capabilities []string          `json:"capabilities"`
}

// DiscoverReport aggregates discovered models per configured provider.
type DiscoverReport struct {
	Providers map[string][]provider.ModelInfo `json:"providers"`
	Errors    map[string]string               `json:"errors,omitempty"`
}

// BuildProposal represents a structured PageSpec and/or EntityExtension returned by a Build turn.
type BuildProposal struct {
	Page   *domain.PageSpec        `json:"page,omitempty"`
	Entity *domain.EntityExtension `json:"entity,omitempty"`
}

// RunRequest describes a single AI runtime turn.
type RunRequest struct {
	Role        provider.Role      `json:"role"`
	Provider    string             `json:"provider,omitempty"`
	Model       string             `json:"model,omitempty"`
	ProjectID   string             `json:"projectId,omitempty"`
	Apply       bool               `json:"apply,omitempty"`
	Prompt      string             `json:"prompt,omitempty"`
	Messages    []provider.Message `json:"messages,omitempty"`
	Temperature *float64           `json:"temperature,omitempty"`
	MaxTokens   int                `json:"maxTokens,omitempty"`
}

// RunResponse is the normalized result of a runtime turn.
type RunResponse struct {
	Role       provider.Role            `json:"role"`
	Provider   string                   `json:"provider"`
	Model      string                   `json:"model"`
	Content    string                   `json:"content"`
	Usage      provider.Usage           `json:"usage,omitempty"`
	Proposal   *BuildProposal           `json:"proposal,omitempty"`
	Validation *domain.ValidationReport `json:"validation,omitempty"`
	Applied    bool                     `json:"applied,omitempty"`
	Project    *domain.Project          `json:"project,omitempty"`
}

// Service orchestrates role-routed AI turns with fail-closed UI8Kit and Entity Gate validation.
type Service struct {
	router   *provider.RoleRouter
	catalog  catalog.Registry
	gate     *entity.Gate
	projects store.ProjectStore
}

// NewService constructs a runtime Service from injected SOLID ports.
func NewService(
	router *provider.RoleRouter,
	cat catalog.Registry,
	gate *entity.Gate,
	projects store.ProjectStore,
) *Service {
	if gate == nil {
		gate = entity.NewGate()
	}
	return &Service{
		router:   router,
		catalog:  cat,
		gate:     gate,
		projects: projects,
	}
}

// Status reports provider readiness and role routing without ever reading or echoing secret values.
func (s *Service) Status(ctx context.Context) StatusReport {
	clients := s.router.Clients()
	providers := make([]ProviderStatus, 0, len(clients))
	anyReady := false
	for _, c := range clients {
		conf := c.Configured(ctx)
		state := "unconfigured"
		if conf {
			state = "ready"
			anyReady = true
		}
		providers = append(providers, ProviderStatus{
			Name:       c.Name(),
			Configured: conf,
			State:      state,
		})
	}

	roles := make([]RoleRouteStatus, 0, len(provider.AllRoles))
	for _, role := range provider.AllRoles {
		binding, _ := s.router.Binding(role)
		resolvedClient, resolvedModel, err := s.router.Resolve(ctx, role, "", "")
		entry := RoleRouteStatus{
			Role:      role,
			Provider:  binding.Provider,
			Model:     binding.Model,
			Available: err == nil,
			Fallbacks: binding.FallbackProviders,
		}
		if err == nil && resolvedClient != nil {
			entry.Provider = resolvedClient.Name()
			if resolvedModel != "" {
				entry.Model = resolvedModel
			}
		}
		roles = append(roles, entry)
	}

	return StatusReport{
		Runtime:      "buildytech/server",
		Ready:        anyReady,
		Providers:    providers,
		Roles:        roles,
		Capabilities: []string{"ask", "build", "design", "media", "entity-gate", "ui8kit-catalog"},
	}
}

// Discover lists available models from a specific provider or all configured providers.
func (s *Service) Discover(ctx context.Context, providerName string) (DiscoverReport, error) {
	report := DiscoverReport{
		Providers: make(map[string][]provider.ModelInfo),
	}

	if strings.TrimSpace(providerName) != "" {
		c, ok := s.router.Client(providerName)
		if !ok {
			return report, fmt.Errorf("%w: %s", provider.ErrUnknownProvider, providerName)
		}
		if !c.Configured(ctx) {
			return report, fmt.Errorf("%w: %s", provider.ErrNotConfigured, providerName)
		}
		models, err := c.ListModels(ctx)
		if err != nil {
			return report, err
		}
		report.Providers[c.Name()] = models
		return report, nil
	}

	for _, c := range s.router.Clients() {
		if !c.Configured(ctx) {
			continue
		}
		models, err := c.ListModels(ctx)
		if err != nil {
			if report.Errors == nil {
				report.Errors = make(map[string]string)
			}
			report.Errors[c.Name()] = err.Error()
			continue
		}
		report.Providers[c.Name()] = models
	}
	return report, nil
}

// Run executes a role-routed AI turn and validates any Build proposal fail-closed.
func (s *Service) Run(ctx context.Context, req RunRequest) (*RunResponse, error) {
	role := req.Role
	if role == "" {
		role = provider.RoleAsk
	}
	if !provider.ValidRole(role) {
		return nil, fmt.Errorf("%w: %s", provider.ErrUnknownRole, role)
	}

	messages := make([]provider.Message, 0, len(req.Messages)+1)
	messages = append(messages, req.Messages...)
	if len(messages) == 0 && strings.TrimSpace(req.Prompt) != "" {
		messages = append(messages, provider.Message{Role: "user", Content: req.Prompt})
	}
	if len(messages) == 0 {
		return nil, errors.New("prompt or messages is required")
	}

	client, model, err := s.router.Resolve(ctx, role, req.Provider, req.Model)
	if err != nil {
		return nil, err
	}

	comp, err := client.Complete(ctx, provider.CompletionRequest{
		Model:       model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	})
	if err != nil {
		return nil, err
	}

	out := &RunResponse{
		Role:     role,
		Provider: comp.Provider,
		Model:    comp.Model,
		Content:  comp.Content,
		Usage:    comp.Usage,
	}

	if role == provider.RoleBuild {
		if prop := extractBuildProposal(comp.Content); prop != nil {
			out.Proposal = prop
			issues := s.validateProposal(prop)
			report := &domain.ValidationReport{
				Valid:  len(issues) == 0,
				Issues: issues,
			}
			out.Validation = report
			if !report.Valid {
				return out, &ValidationError{Response: out, Issues: issues}
			}
			if req.Apply && strings.TrimSpace(req.ProjectID) != "" && s.projects != nil {
				updated, err := s.applyProposal(ctx, req.ProjectID, prop)
				if err != nil {
					return out, err
				}
				out.Applied = true
				out.Project = &updated
			}
		}
	}

	return out, nil
}

func (s *Service) validateProposal(prop *BuildProposal) []domain.ValidationIssue {
	issues := []domain.ValidationIssue{}
	if prop.Page != nil && s.catalog != nil {
		issues = append(issues, s.catalog.ValidatePage(*prop.Page)...)
	}
	if prop.Entity != nil && s.gate != nil {
		issues = append(issues, s.gate.ValidateExtension(prop.Entity)...)
	}
	return issues
}

func (s *Service) applyProposal(ctx context.Context, projectID string, prop *BuildProposal) (domain.Project, error) {
	proj, err := s.projects.Get(ctx, projectID)
	if errors.Is(err, store.ErrNotFound) {
		proj = domain.Project{ID: projectID, Name: projectID}
	} else if err != nil {
		return domain.Project{}, err
	}
	if prop.Page != nil {
		proj.Page = *prop.Page
	}
	if prop.Entity != nil {
		if prop.Entity.Fingerprint == "" && len(prop.Entity.Model) > 0 {
			if fp, err := entity.FingerprintV3(prop.Entity.Model); err == nil {
				prop.Entity.Fingerprint = fp
			}
		}
		proj.Entity = prop.Entity
	}
	return s.projects.Upsert(ctx, proj)
}

func extractBuildProposal(content string) *BuildProposal {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil
	}
	if candidate := extractFencedJSON(raw); candidate != "" {
		raw = candidate
	}
	if !strings.HasPrefix(raw, "{") {
		return nil
	}
	var prop BuildProposal
	if err := json.Unmarshal([]byte(raw), &prop); err != nil {
		return nil
	}
	if prop.Page == nil && prop.Entity == nil {
		return nil
	}
	return &prop
}

func extractFencedJSON(s string) string {
	start := strings.Index(s, "```json")
	if start == -1 {
		start = strings.Index(s, "```")
		if start == -1 {
			return ""
		}
		start += 3
	} else {
		start += 7
	}
	rest := s[start:]
	end := strings.Index(rest, "```")
	if end == -1 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}
