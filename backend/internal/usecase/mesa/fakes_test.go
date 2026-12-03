package mesa

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// Identificadores usados por los tests.
const (
	testMatchID      = "11111111-1111-1111-1111-111111111111"
	testTournamentID = "22222222-2222-2222-2222-222222222222"
	homeTeamID       = "33333333-3333-3333-3333-333333333333"
	awayTeamID       = "44444444-4444-4444-4444-444444444444"
	homePlayerID     = "55555555-5555-5555-5555-555555555555"
	awayPlayerID     = "66666666-6666-6666-6666-666666666666"
	outsiderPlayerID = "77777777-7777-7777-7777-777777777777"

	clockDevice  = "device-clock"
	eventsDevice = "device-events"
)

// fakeRepo es un repositorio en memoria que respeta la semantica que el
// caso de uso necesita: las mutaciones del partido solo se ven si el caso de
// uso las guardo (SaveMatch).
type fakeRepo struct {
	mu        sync.Mutex
	stored    *match.Match
	events    map[string]match.MatchEvent
	eventSeq  int
	mutations map[string]MutationRecord
	teams     map[string]string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		stored: &match.Match{
			ID:           testMatchID,
			TournamentID: testTournamentID,
			Phase:        "GROUP_STAGE",
			Status:       match.StatusScheduled,
			HomeTeamID:   homeTeamID,
			AwayTeamID:   awayTeamID,
			Clock:        match.ClockState{Period: 1},
			StateVersion: 1,
		},
		events:    map[string]match.MatchEvent{},
		mutations: map[string]MutationRecord{},
		teams: map[string]string{
			homePlayerID:     homeTeamID,
			awayPlayerID:     awayTeamID,
			outsiderPlayerID: "team-outsider",
		},
	}
}

func (f *fakeRepo) MatchByID(_ context.Context, matchID string) (*match.Match, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stored == nil || f.stored.ID != matchID {
		return nil, contract.NotFound("partido no encontrado")
	}
	cp := *f.stored
	return &cp, nil
}

func (f *fakeRepo) LockMatch(_ context.Context, matchID string) (*match.Match, error) {
	return f.MatchByID(context.Background(), matchID)
}

func (f *fakeRepo) SaveMatch(_ context.Context, m *match.Match) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *m
	f.stored = &cp
	return nil
}

func (f *fakeRepo) ClaimRole(_ context.Context, matchID string, role contract.OperatorRole, deviceID string, _ time.Time) (*match.Match, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stored == nil || f.stored.ID != matchID {
		return nil, contract.NotFound("partido no encontrado")
	}
	f.stored.ClearRoleHolder(contract.OperatorClock, deviceID)
	f.stored.ClearRoleHolder(contract.OperatorEvents, deviceID)
	f.stored.SetRoleHolder(role, deviceID)
	cp := *f.stored
	return &cp, nil
}

func (f *fakeRepo) InsertEvent(_ context.Context, ev match.MatchEvent) (match.MatchEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ev.ID == "" {
		f.eventSeq++
		ev.ID = fmt.Sprintf("event-%d", f.eventSeq)
	}
	f.events[ev.ID] = ev
	return ev, nil
}

func (f *fakeRepo) EventByID(_ context.Context, eventID string) (*match.MatchEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok {
		return nil, contract.NotFound("evento no encontrado")
	}
	cp := ev
	return &cp, nil
}

func (f *fakeRepo) VoidEvent(_ context.Context, eventID, _ string, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok {
		return contract.NotFound("evento no encontrado")
	}
	t := now.UTC()
	ev.VoidedAtUTC = &t
	f.events[eventID] = ev
	return nil
}

func (f *fakeRepo) FindMutation(_ context.Context, clientMutationID string) (*MutationRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rec, ok := f.mutations[clientMutationID]
	if !ok {
		return nil, nil
	}
	cp := rec
	return &cp, nil
}

func (f *fakeRepo) InsertMutation(_ context.Context, rec MutationRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.mutations[rec.ClientMutationID]; ok {
		return nil
	}
	f.mutations[rec.ClientMutationID] = rec
	return nil
}

func (f *fakeRepo) PlayerCards(_ context.Context, matchID, playerID string) (int, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	yellows, reds := 0, 0
	for _, ev := range f.events {
		if ev.MatchID != matchID || ev.PlayerID != playerID || ev.IsVoided() {
			continue
		}
		switch ev.Type {
		case match.EventYellow:
			yellows++
		case match.EventRed:
			reds++
		}
	}
	return yellows, reds, nil
}

func (f *fakeRepo) TeamOfPlayer(_ context.Context, tournamentID, playerID string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	team, ok := f.teams[playerID]
	if !ok {
		return "", contract.NotFound("jugador no encontrado")
	}
	return team, nil
}

// fakeRules es el proveedor de reglas del torneo.
type fakeRules struct {
	rules match.Rules
}

func (f fakeRules) GetRules(_ context.Context, _ string) (match.Rules, error) {
	return f.rules, nil
}

// fakePublisher guarda los eventos publicados por el bus.
type fakePublisher struct {
	mu     sync.Mutex
	events []events.Event
}

func (p *fakePublisher) Publish(ev events.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, ev)
}

func (p *fakePublisher) types() []events.Type {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]events.Type, 0, len(p.events))
	for _, ev := range p.events {
		out = append(out, ev.Type)
	}
	return out
}

// newTestService arma un servicio de mesa con dobles de prueba.
func newTestService(t *testing.T, rules match.Rules) (*Service, *fakeRepo, *clock.Fake, *fakePublisher) {
	t.Helper()
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 14, 18, 0, 0, 0, time.UTC))
	pub := &fakePublisher{}
	svc := New(Deps{
		Repository: repo,
		Rules:      fakeRules{rules: rules},
		Players:    repo,
		Clock:      clk,
		Publisher:  pub,
	})
	return svc, repo, clk, pub
}

// runningRules son las reglas de un torneo con reloj continuo.
func runningRules() match.Rules {
	return match.Rules{
		HalfDurationMinutes:   15,
		TimeoutsPerHalf:       1,
		AccumulatedFoulsLimit: 5,
		YellowCardsSuspension: 2,
		RedCardPenaltyMinutes: 2,
		ClockType:             match.ClockRunning,
	}
}

// stoppageRules son las reglas de un torneo con reloj cronometrado.
func stoppageRules() match.Rules {
	r := runningRules()
	r.ClockType = match.ClockStoppage
	return r
}
