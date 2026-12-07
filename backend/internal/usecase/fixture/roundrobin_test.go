package fixture

import (
	"context"
	"testing"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenerateRoundRobinCreaTodosLosPartidos verifica que con 4 equipos se
// crean los 6 partidos de la fase regular, todos en SCHEDULED.
func TestGenerateRoundRobinCreaTodosLosPartidos(t *testing.T) {
	repo := newFakeRepo()
	for _, id := range []string{"t1", "t2", "t3", "t4"} {
		repo.teams[id] = "tor1"
	}

	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc := newTestService(repo, clock.NewFake(now))

	res, err := svc.GenerateRoundRobin(context.Background(), RoundRobinCommand{
		TournamentID:         "tor1",
		StartsAtUTC:          now,
		RoundIntervalMinutes: 60,
	})
	require.NoError(t, err)
	assert.Equal(t, 6, res.Created)
	assert.Len(t, res.MatchIDs, 6)

	for _, id := range res.MatchIDs {
		m := repo.matches[id]
		assert.Equal(t, domain.StatusScheduled, m.Status)
		assert.Equal(t, int64(1), m.StateVersion)
		assert.Equal(t, domain.PhaseRegular, m.Phase)
		assert.NotEqual(t, m.HomeTeamID, m.AwayTeamID)
	}
}

// TestGenerateRoundRobinExcluyeParesExistentes verifica que los pares ya
// jugados no se vuelven a crear.
func TestGenerateRoundRobinExcluyeParesExistentes(t *testing.T) {
	repo := newFakeRepo()
	for _, id := range []string{"t1", "t2", "t3", "t4"} {
		repo.teams[id] = "tor1"
	}
	repo.pairs = []domain.Pair{{HomeTeamID: "t1", AwayTeamID: "t2"}}

	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc := newTestService(repo, clock.NewFake(now))

	res, err := svc.GenerateRoundRobin(context.Background(), RoundRobinCommand{
		TournamentID: "tor1",
		StartsAtUTC:  now,
	})
	require.NoError(t, err)
	assert.Equal(t, 5, res.Created, "solo deben crearse las 5 parejas que faltan")

	for _, id := range res.MatchIDs {
		m := repo.matches[id]
		assert.NotEqual(t, domain.PairKey("t1", "t2"), m.HomeTeamID+"\x00"+m.AwayTeamID)
	}
}

// TestGenerateRoundRobinEsTransaccional verifica que la generacion usa una
// transaccion: todo o nada.
func TestGenerateRoundRobinEsTransaccional(t *testing.T) {
	repo := newFakeRepo()
	for _, id := range []string{"t1", "t2", "t3", "t4"} {
		repo.teams[id] = "tor1"
	}

	txm := &fakeTxManager{}
	svc := NewService(Deps{
		Repository: repo,
		TxManager:  txm,
		Clock:      clock.NewFake(time.Now()),
	})

	_, err := svc.GenerateRoundRobin(context.Background(), RoundRobinCommand{
		TournamentID: "tor1",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, txm.calls, "la generacion debe correr dentro de una transaccion")
}

// TestGenerateRoundRobinMenosDeDosEquipos verifica el error cuando el
// torneo no tiene equipos suficientes.
func TestGenerateRoundRobinMenosDeDosEquipos(t *testing.T) {
	repo := newFakeRepo()
	repo.teams["t1"] = "tor1"

	svc := newTestService(repo, clock.NewFake(time.Now()))

	_, err := svc.GenerateRoundRobin(context.Background(), RoundRobinCommand{
		TournamentID: "tor1",
	})
	require.Error(t, err)
}
