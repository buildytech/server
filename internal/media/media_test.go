package media_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/buildytech/server/internal/media"
)

func runMediaSuite(t *testing.T, ms media.MediaStore) {
	t.Helper()
	ctx := context.Background()
	payload := []byte("fake-png-bytes")

	blob, err := ms.Put(ctx, "image/png", payload)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if blob.Digest != media.DigestBytes(payload) {
		t.Fatalf("unexpected digest %q", blob.Digest)
	}

	got, err := ms.Get(ctx, blob.Digest)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.ContentType != "image/png" || !bytes.Equal(got.Data, payload) {
		t.Fatalf("blob mismatch: %+v", got)
	}

	if err := ms.Delete(ctx, blob.Digest); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := ms.Get(ctx, blob.Digest); !errors.Is(err, media.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMediaMemoryStore(t *testing.T) {
	runMediaSuite(t, media.NewMemoryStore())
}

func TestMediaDiskStore(t *testing.T) {
	ds, err := media.NewDiskStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}
	runMediaSuite(t, ds)
}
