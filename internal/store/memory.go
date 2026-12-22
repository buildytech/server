package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/buildytech/server/internal/domain"
)

// MemoryStore is a thread-safe in-memory ProjectStore.
type MemoryStore struct {
	mu       sync.RWMutex
	projects map[string]domain.Project
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{projects: make(map[string]domain.Project)}
}

func (m *MemoryStore) Get(_ context.Context, id string) (domain.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.projects[id]
	if !ok {
		return domain.Project{}, ErrNotFound
	}
	return cloneProject(p), nil
}

func (m *MemoryStore) List(_ context.Context) ([]domain.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Project, 0, len(m.projects))
	for _, p := range m.projects {
		out = append(out, cloneProject(p))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *MemoryStore) Upsert(_ context.Context, p domain.Project) (domain.Project, error) {
	if strings.TrimSpace(p.ID) == "" {
		return domain.Project{}, errors.New("project id must be non-empty")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	if existing, ok := m.projects[p.ID]; ok {
		p.CreatedAt = existing.CreatedAt
	} else if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	m.projects[p.ID] = cloneProject(p)
	return cloneProject(p), nil
}

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.projects[id]; !ok {
		return ErrNotFound
	}
	delete(m.projects, id)
	return nil
}

func cloneProject(p domain.Project) domain.Project {
	raw, err := json.Marshal(p)
	if err != nil {
		return p
	}
	var cp domain.Project
	if err := json.Unmarshal(raw, &cp); err != nil {
		return p
	}
	return cp
}
