package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/buildytech/server/internal/secrets"
)

// RoleBinding declares the primary provider, default model, and fallbacks for a Role.
type RoleBinding struct {
	Provider          string   `json:"provider"`
	Model             string   `json:"model,omitempty"`
	FallbackProviders []string `json:"fallbackProviders,omitempty"`
}

// RoleRouter maps logical AI roles to registered provider Clients with deterministic fallback.
type RoleRouter struct {
	mu       sync.RWMutex
	clients  map[string]Client
	bindings map[Role]RoleBinding
}

// NewRoleRouter constructs a RoleRouter with sensible defaults (xAI primary, OpenRouter fallback).
func NewRoleRouter() *RoleRouter {
	return &RoleRouter{
		clients: make(map[string]Client),
		bindings: map[Role]RoleBinding{
			RoleAsk:    {Provider: "xai", Model: "grok-4.20-0309-non-reasoning", FallbackProviders: []string{"openrouter"}},
			RoleBuild:  {Provider: "xai", Model: "grok-4.20-0309-non-reasoning", FallbackProviders: []string{"openrouter"}},
			RoleDesign: {Provider: "xai", Model: "grok-4.20-0309-non-reasoning", FallbackProviders: []string{"openrouter"}},
			RoleMedia:  {Provider: "xai", Model: "grok-imagine-image", FallbackProviders: []string{"openrouter"}},
		},
	}
}

// Register registers a provider Client by Name() (OCP).
func (r *RoleRouter) Register(client Client) error {
	if client == nil {
		return errors.New("provider client must not be nil")
	}
	name := strings.TrimSpace(client.Name())
	if name == "" {
		return errors.New("provider name must be non-empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients[name] = client
	return nil
}

// SetBinding sets or overrides the RoleBinding for a specific Role.
func (r *RoleRouter) SetBinding(role Role, binding RoleBinding) error {
	if !ValidRole(role) {
		return fmt.Errorf("%w: %s", ErrUnknownRole, role)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bindings[role] = binding
	return nil
}

// ConfigureFromEnv applies optional BUILDY_ROLE_{ASK,BUILD,DESIGN,MEDIA} overrides
// formatted as "provider" or "provider:model".
func (r *RoleRouter) ConfigureFromEnv(ctx context.Context, sec secrets.SecretProvider) {
	if sec == nil {
		return
	}
	for _, role := range AllRoles {
		envName := "BUILDY_ROLE_" + strings.ToUpper(string(role))
		raw, err := sec.Get(ctx, envName)
		if err != nil || strings.TrimSpace(raw) == "" {
			continue
		}
		prov, model, hasColon := strings.Cut(strings.TrimSpace(raw), ":")
		r.mu.Lock()
		b := r.bindings[role]
		b.Provider = strings.TrimSpace(prov)
		if hasColon {
			b.Model = strings.TrimSpace(model)
		} else {
			b.Model = ""
		}
		r.bindings[role] = b
		r.mu.Unlock()
	}
}

// Clients returns all registered provider Clients sorted by Name().
func (r *RoleRouter) Clients() []Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Client, 0, len(r.clients))
	for _, c := range r.clients {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name() < out[j].Name()
	})
	return out
}

// Client returns a registered provider Client by name.
func (r *RoleRouter) Client(name string) (Client, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.clients[name]
	return c, ok
}

// Binding returns the current RoleBinding for a Role.
func (r *RoleRouter) Binding(role Role) (RoleBinding, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.bindings[role]
	return b, ok
}

// Resolve selects a configured Client and model for role, honoring optional overrides
// and deterministically falling back when the primary provider is unconfigured.
func (r *RoleRouter) Resolve(ctx context.Context, role Role, overrideProvider, overrideModel string) (Client, string, error) {
	if !ValidRole(role) {
		return nil, "", fmt.Errorf("%w: %s", ErrUnknownRole, role)
	}

	r.mu.RLock()
	binding := r.bindings[role]
	if overrideProvider != "" {
		c, ok := r.clients[overrideProvider]
		r.mu.RUnlock()
		if !ok {
			return nil, "", fmt.Errorf("%w: %s", ErrUnknownProvider, overrideProvider)
		}
		if !c.Configured(ctx) {
			return nil, "", fmt.Errorf("%w: %s", ErrNotConfigured, overrideProvider)
		}
		model := overrideModel
		if model == "" && overrideProvider == binding.Provider {
			model = binding.Model
		}
		return c, model, nil
	}

	candidates := make([]string, 0, 1+len(binding.FallbackProviders))
	if binding.Provider != "" {
		candidates = append(candidates, binding.Provider)
	}
	candidates = append(candidates, binding.FallbackProviders...)

	clientsCopy := make(map[string]Client, len(r.clients))
	for k, v := range r.clients {
		clientsCopy[k] = v
	}
	r.mu.RUnlock()

	for i, name := range candidates {
		c, ok := clientsCopy[name]
		if !ok || !c.Configured(ctx) {
			continue
		}
		model := overrideModel
		if model == "" && i == 0 {
			model = binding.Model
		}
		return c, model, nil
	}
	return nil, "", fmt.Errorf("%w: %s", ErrNoProviderAvailable, role)
}
