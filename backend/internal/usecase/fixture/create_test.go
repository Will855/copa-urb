package fixture

import (
	"context"
	"testing"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestService monta un servicio con reloj fake y repositorio en memoria.
func newTestService(repo *fakeRepo, clk *clock.Fake) *Service {
	return NewService(Deps{
		Repository: repo,
		TxManager:  &fakeTxManager{},
		Clock:      clk,
	})
}

// TestCreateMatch happy path: estado inicial y validaciones basicas.
func TestCreateMatch(t *testing.T) {
	repo := newFakeRepo()
	repo.teams["t1"] = "tor1"
	repo.teams["t2"] = "tor1"

	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc := newTestService(repo, clock.NewFake(now))

	m, err := svc.CreateMatch(context.Background(), CreateMatchCommand{
		TournamentID:   "tor1",
		ScheduledAtUTC: now.Add(24 * time.Hour),
		HomeTeamID:     "t1",
		AwayTeamID:     "t2",
	})
	require.NoError(t, err)

	assert.Equal(t, domain.StatusScheduled, m.Status)
	assert.Equal(t, 0, m.HomeScore)
	assert.Equal(t, 0, m.AwayScore)
	assert.Equal(t, int64(1), m.StateVersion)
	assert.Equal(t, domain.PhaseRegular, m.Phase)
	assert.False(t, m.ClockIsRunning)
	assert.Nil(t, m.ClockStartedAtUTC)
}

// TestCreateMatchHomeAwayIguales verifica el rechazo de un equipo consigo mismo.
func TestCreateMatchHomeAwayIguales(t *testing.T) {
	repo := newFakeRepo()
	repo.teams["t1"] = "tor1"

	svc := newTestService(repo, clock.NewFake(time.Now()))

	_, err := svc.CreateMatch(context.Background(), CreateMatchCommand{
		TournamentID: "tor1",
		HomeTeamID:   "t1",
		AwayTeamID:   "t1",
	})
	require.Error(t, err)

	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, appErr.Code)
}

// TestCreateMatchEquiposDeDistintoTorneo verifica el rechazo cuando los
// equipos pertenecen a otro torneo.
func TestCreateMatchEquiposDeDistintoTorneo(t *testing.T) {
	repo := newFakeRepo()
	repo.teams["t1"] = "tor1"
	repo.teams["t2"] = "tor2"

	svc := newTestService(repo, clock.NewFake(time.Now()))

	_, err := svc.CreateMatch(context.Background(), CreateMatchCommand{
		TournamentID: "tor1",
		HomeTeamID:   "t1",
		AwayTeamID:   "t2",
	})
	require.Error(t, err)

	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, appErr.Code)
}

// TestCreateMatchDuplicado verifica que no se repita un par en la misma fase.
func TestCreateMatchDuplicado(t *testing.T) {
	repo := newFakeRepo()
	repo.teams["t1"] = "tor1"
	repo.teams["t2"] = "tor1"
	repo.pairs = []domain.Pair{{HomeTeamID: "t1", AwayTeamID: "t2"}}

	svc := newTestService(repo, clock.NewFake(time.Now()))

	_, err := svc.CreateMatch(context.Background(), CreateMatchCommand{
		TournamentID: "tor1",
		HomeTeamID:   "t1",
		AwayTeamID:   "t2",
	})
	require.Error(t, err)

	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, appErr.Code)
}
