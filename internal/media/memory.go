package media

import (
	"context"
	"errors"
	"strings"
	"sync"
)

// MemoryStore is a thread-safe in-memory content-addressed MediaStore.
type MemoryStore struct {
	mu    sync.RWMutex
	blobs map[string]Blob
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{blobs: make(map[string]Blob)}
}

func (m *MemoryStore) Put(_ context.Context, contentType string, data []byte) (Blob, error) {
	if len(data) == 0 {
		return Blob{}, errors.New("media payload must be non-empty")
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	digest := DigestBytes(data)
	cp := make([]byte, len(data))
	copy(cp, data)
	blob := Blob{
		Digest:      digest,
		ContentType: contentType,
		SizeBytes:   len(cp),
		Data:        cp,
	}
	m.mu.Lock()
	m.blobs[digest] = blob
	m.mu.Unlock()
	return blob, nil
}

func (m *MemoryStore) Get(_ context.Context, digest string) (Blob, error) {
	if err := validateDigest(digest); err != nil {
		return Blob{}, err
	}
	m.mu.RLock()
	blob, ok := m.blobs[digest]
	m.mu.RUnlock()
	if !ok {
		return Blob{}, ErrNotFound
	}
	cp := make([]byte, len(blob.Data))
	copy(cp, blob.Data)
	blob.Data = cp
	return blob, nil
}

func (m *MemoryStore) Delete(_ context.Context, digest string) error {
	if err := validateDigest(digest); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.blobs[digest]; !ok {
		return ErrNotFound
	}
	delete(m.blobs, digest)
	return nil
}
