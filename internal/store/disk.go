package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/buildytech/server/internal/domain"
)

var safeIDRe = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$")

// DiskStore persists each project as an atomically written JSON file on disk.
type DiskStore struct {
	mu  sync.RWMutex
	dir string
}

// NewDiskStore initializes a DiskStore in dir, creating it if necessary.
func NewDiskStore(dir string) (*DiskStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("disk store directory must be non-empty")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create store dir: %w", err)
	}
	return &DiskStore{dir: dir}, nil
}

func (d *DiskStore) filePath(id string) (string, error) {
	if !safeIDRe.MatchString(id) {
		return "", fmt.Errorf("invalid project id %q", id)
	}
	return filepath.Join(d.dir, id+".json"), nil
}

func (d *DiskStore) Get(_ context.Context, id string) (domain.Project, error) {
	path, err := d.filePath(id)
	if err != nil {
		return domain.Project{}, err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.Project{}, ErrNotFound
	}
	if err != nil {
		return domain.Project{}, err
	}
	var p domain.Project
	if err := json.Unmarshal(raw, &p); err != nil {
		return domain.Project{}, err
	}
	return p, nil
}

func (d *DiskStore) List(_ context.Context) ([]domain.Project, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Project, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(d.dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var p domain.Project
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (d *DiskStore) Upsert(_ context.Context, p domain.Project) (domain.Project, error) {
	path, err := d.filePath(p.ID)
	if err != nil {
		return domain.Project{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now().UTC()
	if raw, err := os.ReadFile(path); err == nil {
		var existing domain.Project
		if json.Unmarshal(raw, &existing) == nil && !existing.CreatedAt.IsZero() {
			p.CreatedAt = existing.CreatedAt
		}
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now

	payload, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return domain.Project{}, err
	}

	tmp, err := os.CreateTemp(d.dir, ".tmp-proj-*.json")
	if err != nil {
		return domain.Project{}, err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return domain.Project{}, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return domain.Project{}, err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return domain.Project{}, err
	}
	return p, nil
}

func (d *DiskStore) Delete(_ context.Context, id string) error {
	path, err := d.filePath(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	return err
}
