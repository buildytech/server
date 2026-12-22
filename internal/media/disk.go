package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type blobMeta struct {
	Digest      string `json:"digest"`
	ContentType string `json:"contentType"`
	SizeBytes   int    `json:"sizeBytes"`
}

// DiskStore stores content-addressed media blobs and metadata on disk.
type DiskStore struct {
	mu  sync.RWMutex
	dir string
}

// NewDiskStore initializes a DiskStore in dir.
func NewDiskStore(dir string) (*DiskStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("media dir must be non-empty")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create media dir: %w", err)
	}
	return &DiskStore{dir: dir}, nil
}

func (d *DiskStore) Put(_ context.Context, contentType string, data []byte) (Blob, error) {
	if len(data) == 0 {
		return Blob{}, errors.New("media payload must be non-empty")
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	digest := DigestBytes(data)
	meta := blobMeta{Digest: digest, ContentType: contentType, SizeBytes: len(data)}
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return Blob{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := os.WriteFile(filepath.Join(d.dir, digest+".bin"), data, 0o640); err != nil {
		return Blob{}, err
	}
	if err := os.WriteFile(filepath.Join(d.dir, digest+".meta.json"), metaBytes, 0o640); err != nil {
		return Blob{}, err
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	return Blob{Digest: digest, ContentType: contentType, SizeBytes: len(cp), Data: cp}, nil
}

func (d *DiskStore) Get(_ context.Context, digest string) (Blob, error) {
	if err := validateDigest(digest); err != nil {
		return Blob{}, err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()

	metaRaw, err := os.ReadFile(filepath.Join(d.dir, digest+".meta.json"))
	if errors.Is(err, os.ErrNotExist) {
		return Blob{}, ErrNotFound
	}
	if err != nil {
		return Blob{}, err
	}
	var meta blobMeta
	if err := json.Unmarshal(metaRaw, &meta); err != nil {
		return Blob{}, err
	}
	data, err := os.ReadFile(filepath.Join(d.dir, digest+".bin"))
	if errors.Is(err, os.ErrNotExist) {
		return Blob{}, ErrNotFound
	}
	if err != nil {
		return Blob{}, err
	}
	return Blob{Digest: meta.Digest, ContentType: meta.ContentType, SizeBytes: len(data), Data: data}, nil
}

func (d *DiskStore) Delete(_ context.Context, digest string) error {
	if err := validateDigest(digest); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	errBin := os.Remove(filepath.Join(d.dir, digest+".bin"))
	errMeta := os.Remove(filepath.Join(d.dir, digest+".meta.json"))
	if errors.Is(errBin, os.ErrNotExist) && errors.Is(errMeta, os.ErrNotExist) {
		return ErrNotFound
	}
	if errBin != nil && !errors.Is(errBin, os.ErrNotExist) {
		return errBin
	}
	if errMeta != nil && !errors.Is(errMeta, os.ErrNotExist) {
		return errMeta
	}
	return nil
}
