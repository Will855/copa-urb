package standings

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/standings"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// fakeRepo es un repositorio en memoria para las pruebas.
type fakeRepo struct {
	tournament Tournament
	teams      []Team
	matches    []Match
	events     []MatchEvent
	players    []Player
}

func (f *fakeRepo) TournamentBySlug(ctx context.Context, slug string) (Tournament, error) {
	return f.tournament, nil
}

func (f *fakeRepo) Teams(ctx context.Context, tournamentID string) ([]Team, error) {
	return f.teams, nil
}

func (f *fakeRepo) Matches(ctx context.Context, tournamentID string) ([]Match, error) {
	return f.matches, nil
}

func (f *fakeRepo) MatchEvents(ctx context.Context, tournamentID string) ([]MatchEvent, error) {
	return f.events, nil
}

func (f *fakeRepo) Players(ctx context.Context, tournamentID string) ([]Player, error) {
	return f.players, nil
}

// fakeCache es una cache en memoria que registra las invalidaciones.
type fakeCache struct {
	data    map[string][]byte
	deleted []string
}

func newFakeCache() *fakeCache {
	return &fakeCache{data: map[string][]byte{}}
}

func (f *fakeCache) Get(ctx context.Context, key string) ([]byte, error) {
	v, ok := f.data[key]
	if !ok {
		return nil, errors.New("cache miss")
	}
	return v, nil
}

func (f *fakeCache) Set(ctx context.Context, key string, value []byte, ttlSeconds int) error {
	f.data[key] = value
	return nil
}

func (f *fakeCache) Delete(ctx context.Context, key string) error {
	delete(f.data, key)
	return nil
}

func (f *fakeCache) DeletePrefix(ctx context.Context, prefix string) error {
	f.deleted = append(f.deleted, prefix)
	for k := range f.data {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(f.data, k)
		}
	}
	return nil
}

// fakePublisher captura los eventos publicados.
type fakePublisher struct {
	published []events.Event
}

func (f *fakePublisher) Publish(ev events.Event) {
	f.published = append(f.published, ev)
}

// repoDePrueba arma un torneo pequeno pero completo.
func repoDePrueba() *fakeRepo {
	return &fakeRepo{
		tournament: Tournament{
			ID:                    "tor-1",
			Slug:                  "copa-urb",
			Name:                  "Copa Urb",
			Tiebreakers:           []string{domain.TiebreakerGoalDiff, domain.TiebreakerFairPlay},
			YellowCardsSuspension: 2,
		},
		teams: []Team{
			{ID: "a", Name: "Alfa"},
			{ID: "b", Name: "Bravo"},
		},
		matches: []Match{
			{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 2, AwayScore: 1, Status: "FINISHED", MVPPlayerID: "p2"},
		},
		events: []MatchEvent{
			{ID: "e1", Type: domain.EventGoal, TeamID: "a", PlayerID: "p2"},
			{ID: "e2", Type: domain.EventGoal, TeamID: "a", PlayerID: "p2"},
			{ID: "e3", Type: domain.EventYellow, TeamID: "b", PlayerID: "p3"},
		},
		players: []Player{
			{ID: "p1", TeamID: "a", FullName: "Ana", IsGoalkeeper: true},
			{ID: "p2", TeamID: "a", FullName: "Beto"},
			{ID: "p3", TeamID: "b", FullName: "Caro"},
		},
	}
}

func TestGetStandingsCalculaYCachea(t *testing.T) {
	repo := repoDePrueba()
	cache := newFakeCache()
	svc := NewService(Deps{Repository: repo, Cache: cache, CacheTTL: 10 * time.Second})

	result, err := svc.GetStandings(context.Background(), "copa-urb")
	require.NoError(t, err)
	require.Len(t, result.Rows, 2)
	require.Equal(t, "Alfa", result.Rows[0].TeamName)
	require.Equal(t, 3, result.Rows[0].Stats.Points)
	require.Equal(t, 2, result.Rows[0].Stats.GoalsFor)
	require.Equal(t, 0, result.Rows[0].Stats.FairPlayPoints)

	// La tabla queda cacheada bajo la clave del torneo.
	require.Contains(t, cache.data, "standings:tor-1")

	// La segunda llamada se resuelve desde la cache.
	result2, err := svc.GetStandings(context.Background(), "copa-urb")
	require.NoError(t, err)
	require.Equal(t, result.Rows, result2.Rows)
}

func TestGetPlayersFiltraYPagina(t *testing.T) {
	repo := repoDePrueba()
	svc := NewService(Deps{Repository: repo})

	result, err := svc.GetPlayers(context.Background(), "copa-urb", PlayersQuery{TeamID: "a"})
	require.NoError(t, err)
	require.Len(t, result.Players, 2)
	require.Equal(t, 2, result.Total)

	result, err = svc.GetPlayers(context.Background(), "copa-urb", PlayersQuery{Q: "car"})
	require.NoError(t, err)
	require.Len(t, result.Players, 1)
	require.Equal(t, "Caro", result.Players[0].FullName)

	result, err = svc.GetPlayers(context.Background(), "copa-urb", PlayersQuery{Limit: 1})
	require.NoError(t, err)
	require.Len(t, result.Players, 1)
	require.Equal(t, 3, result.Total)
	require.Equal(t, 1, result.Limit)
}

func TestGetAwards(t *testing.T) {
	repo := repoDePrueba()
	svc := NewService(Deps{Repository: repo})

	result, err := svc.GetAwards(context.Background(), "copa-urb")
	require.NoError(t, err)
	require.Len(t, result.Pichichi, 1)
	require.Equal(t, "Beto", result.Pichichi[0].PlayerName)
	require.Equal(t, 2, result.Pichichi[0].Value)
	require.Len(t, result.MVPTorneo, 1)
	require.Equal(t, "Beto", result.MVPTorneo[0].PlayerName)
	require.Len(t, result.VallaMenosVencida, 1)
	require.Equal(t, "Ana", result.VallaMenosVencida[0].PlayerName)
}

func TestHandleEventInvalidaCacheYPublica(t *testing.T) {
	repo := repoDePrueba()
	cache := newFakeCache()
	publisher := &fakePublisher{}
	svc := NewService(Deps{Repository: repo, Cache: cache, Publisher: publisher})

	_, err := svc.GetStandings(context.Background(), "copa-urb")
	require.NoError(t, err)
	require.NotEmpty(t, cache.data)

	svc.HandleEvent(events.Event{
		Type:         events.TypeMatchScoreUpdated,
		Topic:        events.TopicMatch,
		TournamentID: "tor-1",
		MatchID:      "m1",
	})

	require.Equal(t, []string{"standings:tor-1"}, cache.deleted)
	require.Empty(t, cache.data)

	require.Len(t, publisher.published, 1)
	require.Equal(t, events.TypeStandingsInvalidated, publisher.published[0].Type)
	require.Equal(t, events.TopicStandings, publisher.published[0].Topic)
	require.Equal(t, "tor-1", publisher.published[0].TournamentID)
}

func TestHandleEventIgnoraEventosIrrelevantes(t *testing.T) {
	repo := repoDePrueba()
	cache := newFakeCache()
	publisher := &fakePublisher{}
	svc := NewService(Deps{Repository: repo, Cache: cache, Publisher: publisher})

	svc.HandleEvent(events.Event{Type: events.TypeMatchClockSync, TournamentID: "tor-1"})

	require.Empty(t, cache.deleted)
	require.Empty(t, publisher.published)
}
