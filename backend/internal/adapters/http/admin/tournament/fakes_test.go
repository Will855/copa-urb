package tournament

import (
	"context"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// repoFake es un repositorio en memoria para los tests HTTP.
type repoFake struct {
	items  map[string]domain.Tournament
	bySlug map[string]string
	n      int
}

// newRepoFake crea el repositorio fake.
func newRepoFake() *repoFake {
	return &repoFake{
		items:  map[string]domain.Tournament{},
		bySlug: map[string]string{},
	}
}

// Create implementa uc.Repository.
func (r *repoFake) Create(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error) {
	r.n++
	stored := *t
	stored.ID = "11111111-1111-1111-1111-111111111111"
	stored.CreatedAtUTC = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	stored.UpdatedAtUTC = stored.CreatedAtUTC
	r.items[stored.ID] = stored
	r.bySlug[stored.Slug] = stored.ID
	return &stored, nil
}

// GetByID implementa uc.Repository.
func (r *repoFake) GetByID(ctx context.Context, id string) (*domain.Tournament, error) {
	t, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	return &t, nil
}

// GetBySlug implementa uc.Repository.
func (r *repoFake) GetBySlug(ctx context.Context, slug string) (*domain.Tournament, error) {
	id, ok := r.bySlug[slug]
	if !ok {
		return nil, nil
	}
	t := r.items[id]
	return &t, nil
}

// Update implementa uc.Repository.
func (r *repoFake) Update(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error) {
	stored := *t
	stored.UpdatedAtUTC = time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	r.items[stored.ID] = stored
	r.bySlug[stored.Slug] = stored.ID
	return &stored, nil
}

// List implementa uc.Repository.
func (r *repoFake) List(ctx context.Context, f uc.ListFilter) ([]domain.Tournament, error) {
	out := make([]domain.Tournament, 0, len(r.items))
	for _, t := range r.items {
		if f.Status != nil && t.Status != *f.Status {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// ListActive implementa uc.Repository.
func (r *repoFake) ListActive(ctx context.Context, limit int) ([]domain.Tournament, error) {
	out := make([]domain.Tournament, 0, len(r.items))
	for _, t := range r.items {
		if t.Status == domain.StatusOpen || t.Status == domain.StatusInProgress {
			out = append(out, t)
		}
	}
	return out, nil
}

// SlugExists implementa uc.Repository.
func (r *repoFake) SlugExists(ctx context.Context, slug string) (bool, error) {
	_, ok := r.bySlug[slug]
	return ok, nil
}

// clockFake devuelve un reloj fijo para los tests.
func clockFake() clock.Clock {
	return clock.NewFake(time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC))
}
