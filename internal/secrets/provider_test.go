package secrets_test

import (
	"context"
	"errors"
	"testing"

	"github.com/buildytech/server/internal/secrets"
)

func TestEnvProvider(t *testing.T) {
	t.Setenv("BUILDY_TEST_API_KEY", "sk-test-value")
	p := secrets.NewEnvProvider("BUILDY_")

	got, err := p.Get(context.Background(), "TEST_API_KEY")
	if err != nil || got != "sk-test-value" {
		t.Fatalf("Get mismatch: got=%q err=%v", got, err)
	}
	if _, err := p.Get(context.Background(), "MISSING_KEY"); !errors.Is(err, secrets.ErrSecretNotFound) {
		t.Fatalf("expected ErrSecretNotFound, got %v", err)
	}
}
