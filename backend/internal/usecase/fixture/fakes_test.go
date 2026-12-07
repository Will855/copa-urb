package fixture

import (
	"context"
	"fmt"
	"sync"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// fakeRepo es una implementacion en memoria del Repository para los tests.
type fakeRepo struct {
	mu sync.Mutex

	matches map[string]domain.Match
	order   []string
	events  []domain.MatchEvent
	teams   map[string]string // teamID -> tournamentID
	pairs   []domain.Pair
	nextID  int
	updated []domain.Match
	failOn  string
	txCalls int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		matches: map[string]domain.Match{},
		teams:   map[string]string{},
	}
}

func (f *fakeRepo) InsertMatch(ctx context.Context, m domain.Match) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failOn == "insert" {
		return "", fmt.Errorf("boom")
	}
	f.nextID++
	id := fmt.Sprintf("m%d", f.nextID)
	m.ID = id
	f.matches[id] = m
	f.order = append(f.order, id)
	return id, nil
}

func (f *fakeRepo) InsertMatches(ctx context.Context, ms []domain.Match) ([]string, error) {
	ids := make([]string, 0, len(ms))
	for _, m := range ms {
		id, err := f.InsertMatch(ctx, m)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (f *fakeRepo) GetMatch(ctx context.Context, matchID string) (domain.Match, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.matches[matchID]
	if !ok {
		return domain.Match{}, ErrTeamNotFound
	}
	return m, nil
}

func (f *fakeRepo) GetMatchForUpdate(ctx context.Context, matchID string) (domain.Match, error) {
	return f.GetMatch(ctx, matchID)
}

func (f *fakeRepo) UpdateMatch(ctx context.Context, m domain.Match) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.matches[m.ID] = m
	f.updated = append(f.updated, m)
	return nil
}

func (f *fakeRepo) ListMatches(ctx context.Context, q MatchQuery) ([]domain.Match, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.Match, 0, len(f.order))
	for _, id := range f.order {
		m := f.matches[id]
		if q.Status != "" && string(m.Status) != q.Status {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

func (f *fakeRepo) ListMatchEvents(ctx context.Context, matchID string) ([]domain.MatchEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.MatchEvent, 0)
	for _, ev := range f.events {
		if ev.MatchID == matchID {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (f *fakeRepo) ListExistingPairs(ctx context.Context, tournamentID, phase string) ([]domain.Pair, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.Pair, 0)
	for _, p := range f.pairs {
		out = append(out, p)
	}
	return out, nil
}

func (f *fakeRepo) ListTournamentTeamIDs(ctx context.Context, tournamentID string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0)
	for id, tid := range f.teams {
		if tid == tournamentID {
			out = append(out, id)
		}
	}
	return out, nil
}

func (f *fakeRepo) TeamTournamentID(ctx context.Context, teamID string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	tid, ok := f.teams[teamID]
	if !ok {
		return "", ErrTeamNotFound
	}
	return tid, nil
}

func (f *fakeRepo) AppendEvent(ctx context.Context, ev domain.MatchEvent) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	ev.ID = fmt.Sprintf("e%d", f.nextID)
	f.events = append(f.events, ev)
	return ev.ID, nil
}

// fakeTxManager emula WithinTx sin base de datos.
type fakeTxManager struct {
	mu     sync.Mutex
	calls  int
	failed bool
}

func (t *fakeTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	t.mu.Lock()
	t.calls++
	t.mu.Unlock()
	if t.failed {
		return fmt.Errorf("transaccion fallida")
	}
	return fn(ctx)
}

// fakePublisher captura los eventos publicados.
type fakePublisher struct {
	mu     sync.Mutex
	events []events.Event
}

func (p *fakePublisher) Publish(ev events.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, ev)
}

// timePtr es un helper para punteros a tiempo.
func timePtr(t time.Time) *time.Time { return &t }
