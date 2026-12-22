package secrets

import (
	"context"
	"errors"
	"os"
	"strings"
)

// ErrSecretNotFound is returned when a requested secret is unset.
var ErrSecretNotFound = errors.New("secret not found")

// SecretProvider defines the secret retrieval port (DIP).
// Client-specific keychain adapters stay outside buildytech/server.
type SecretProvider interface {
	Get(ctx context.Context, name string) (string, error)
}

// EnvProvider reads secrets from process environment variables.
type EnvProvider struct {
	Prefix string
}

// NewEnvProvider creates an EnvProvider with an optional key prefix.
func NewEnvProvider(prefix string) *EnvProvider {
	return &EnvProvider{Prefix: prefix}
}

// Get fetches a secret by environment variable name.
func (e *EnvProvider) Get(_ context.Context, name string) (string, error) {
	key := strings.TrimSpace(name)
	if key == "" {
		return "", ErrSecretNotFound
	}
	if e.Prefix != "" {
		key = e.Prefix + key
	}
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return "", ErrSecretNotFound
	}
	return val, nil
}
