package tournament

import (
	"context"
	"errors"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// fakeRepo es un repositorio en memoria para los tests del caso de uso.
type fakeRepo struct {
	tournaments map[string]domain.Tournament
	bySlug      map[string]string

	createErr   error
	updateErr   error
	getErr      error
	slugErr     error
	listErr     error
	created     int
	updated     int
	slugChecks  int
	lastCreated *domain.Tournament
	lastUpdated *domain.Tournament
}

// newFakeRepo crea el repositorio fake con un torneo de ejemplo.
func newFakeRepo(items ...domain.Tournament) *fakeRepo {
	r := &fakeRepo{
		tournaments: map[string]domain.Tournament{},
		bySlug:      map[string]string{},
	}
	for _, t := range items {
		r.tournaments[t.ID] = t
		r.bySlug[t.Slug] = t.ID
	}
	return r
}

// Create implementa Repository.
func (r *fakeRepo) Create(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error) {
	if r.createErr != nil {
		return nil, r.createErr
	}
	r.created++
	stored := *t
	if stored.ID == "" {
		stored.ID = "torneo-generado"
	}
	stored.CreatedAtUTC = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	stored.UpdatedAtUTC = stored.CreatedAtUTC
	r.tournaments[stored.ID] = stored
	r.bySlug[stored.Slug] = stored.ID
	r.lastCreated = &stored
	return &stored, nil
}

// GetByID implementa Repository.
func (r *fakeRepo) GetByID(ctx context.Context, id string) (*domain.Tournament, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	t, ok := r.tournaments[id]
	if !ok {
		return nil, nil
	}
	copied := t
	return &copied, nil
}

// GetBySlug implementa Repository.
func (r *fakeRepo) GetBySlug(ctx context.Context, slug string) (*domain.Tournament, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	id, ok := r.bySlug[slug]
	if !ok {
		return nil, nil
	}
	t := r.tournaments[id]
	copied := t
	return &copied, nil
}

// Update implementa Repository.
func (r *fakeRepo) Update(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error) {
	if r.updateErr != nil {
		return nil, r.updateErr
	}
	r.updated++
	stored := *t
	stored.UpdatedAtUTC = time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	r.tournaments[stored.ID] = stored
	r.bySlug[stored.Slug] = stored.ID
	r.lastUpdated = &stored
	return &stored, nil
}

// List implementa Repository.
func (r *fakeRepo) List(ctx context.Context, f ListFilter) ([]domain.Tournament, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]domain.Tournament, 0, len(r.tournaments))
	for _, t := range r.tournaments {
		if f.Status != nil && t.Status != *f.Status {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// ListActive implementa Repository.
func (r *fakeRepo) ListActive(ctx context.Context, limit int) ([]domain.Tournament, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]domain.Tournament, 0, len(r.tournaments))
	for _, t := range r.tournaments {
		if t.Status == domain.StatusOpen || t.Status == domain.StatusInProgress {
			out = append(out, t)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// SlugExists implementa Repository.
func (r *fakeRepo) SlugExists(ctx context.Context, slug string) (bool, error) {
	r.slugChecks++
	if r.slugErr != nil {
		return false, r.slugErr
	}
	_, ok := r.bySlug[slug]
	return ok, nil
}

// fakeRoster cuenta jugadores inscritos del torneo.
type fakeRoster struct {
	count    int
	err      error
	called   int
	lastSeen string
}

// CountPlayersInTeam implementa RosterCounter.
func (f *fakeRoster) CountPlayersInTeam(ctx context.Context, tournamentID string) (int, error) {
	f.called++
	f.lastSeen = tournamentID
	if f.err != nil {
		return 0, f.err
	}
	return f.count, nil
}

// fakePublisher registra los eventos publicados.
type fakePublisher struct {
	events []events.Event
}

// Publish implementa ports.EventPublisher.
func (f *fakePublisher) Publish(ev events.Event) {
	f.events = append(f.events, ev)
}

// errRepo simula un fallo tecnico del repositorio.
var errRepo = errors.New("fallo simulado del repositorio")
