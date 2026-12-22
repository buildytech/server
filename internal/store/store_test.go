package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/buildytech/server/internal/domain"
	"github.com/buildytech/server/internal/store"
)

func runStoreContractSuite(t *testing.T, s store.ProjectStore) {
	t.Helper()
	ctx := context.Background()

	p1 := domain.Project{
		ID:   "acme-site",
		Name: "Acme Site",
		Page: domain.PageSpec{Title: "Acme"},
	}
	saved, err := s.Upsert(ctx, p1)
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if saved.CreatedAt.IsZero() || saved.UpdatedAt.IsZero() {
		t.Fatal("expected CreatedAt and UpdatedAt to be populated")
	}

	got, err := s.Get(ctx, "acme-site")
	if err != nil || got.Name != "Acme Site" {
		t.Fatalf("Get mismatch: %+v, err=%v", got, err)
	}

	list, err := s.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("List mismatch: len=%d, err=%v", len(list), err)
	}

	if err := s.Delete(ctx, "acme-site"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := s.Get(ctx, "acme-site"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryStoreContract(t *testing.T) {
	runStoreContractSuite(t, store.NewMemoryStore())
}

func TestDiskStoreContract(t *testing.T) {
	ds, err := store.NewDiskStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}
	runStoreContractSuite(t, ds)
}
