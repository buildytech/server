package store

import (
	"context"
	"errors"

	"github.com/buildytech/server/internal/domain"
)

// ErrNotFound is returned when a requested project does not exist.
var ErrNotFound = errors.New("project not found")

// ProjectStore defines the persistence port for website builder projects (DIP).
type ProjectStore interface {
	Get(ctx context.Context, id string) (domain.Project, error)
	List(ctx context.Context) ([]domain.Project, error)
	Upsert(ctx context.Context, project domain.Project) (domain.Project, error)
	Delete(ctx context.Context, id string) error
}
