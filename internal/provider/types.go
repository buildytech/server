package provider

import (
	"context"
	"errors"
)

// Role identifies a logical AI capability role routed by RoleRouter.
type Role string

const (
	RoleAsk    Role = "ask"
	RoleBuild  Role = "build"
	RoleDesign Role = "design"
	RoleMedia  Role = "media"
)

// AllRoles lists all supported AI runtime roles in deterministic order.
var AllRoles = []Role{RoleAsk, RoleBuild, RoleDesign, RoleMedia}

// ValidRole reports whether r is a supported runtime role.
func ValidRole(r Role) bool {
	switch r {
	case RoleAsk, RoleBuild, RoleDesign, RoleMedia:
		return true
	default:
		return false
	}
}

var (
	ErrNotConfigured       = errors.New("provider not configured")
	ErrUnknownRole         = errors.New("unknown runtime role")
	ErrUnknownProvider     = errors.New("unknown provider")
	ErrNoProviderAvailable = errors.New("no configured provider available for role")
	ErrUpstreamFailure     = errors.New("upstream provider request failed")
)

// Message represents a single chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionRequest is the provider-agnostic chat completion input.
type CompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature *float64  `json:"temperature,omitempty"`
	MaxTokens   int       `json:"maxTokens,omitempty"`
}

// Usage reports token accounting returned by an upstream provider.
type Usage struct {
	PromptTokens     int `json:"promptTokens,omitempty"`
	CompletionTokens int `json:"completionTokens,omitempty"`
	TotalTokens      int `json:"totalTokens,omitempty"`
}

// CompletionResponse is the normalized chat completion output.
type CompletionResponse struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Content  string `json:"content"`
	Usage    Usage  `json:"usage,omitempty"`
}

// ModelInfo describes a model discovered from an upstream provider.
type ModelInfo struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	Category string `json:"category"` // "chat" or "image"
}

// Client is the Open/Closed interface for AI model providers (DIP/OCP).
type Client interface {
	Name() string
	Configured(ctx context.Context) bool
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
	ListModels(ctx context.Context) ([]ModelInfo, error)
}
