package mesa

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
)

// TestLaMismaMutacionSoloSeAplicaUnaVez.
//
// El marcador sube UNA sola vez: la segunda peticion con el mismo
// client_mutation_id devuelve el resultado previo sin tocar el estado.
func TestLaMismaMutacionSoloSeAplicaUnaVez(t *testing.T) {
	svc, repo, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	goalCmd := eventsCmd(match.CommandGoal, "m-2")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID

	first, err := svc.AddEvent(ctx, goalCmd)
	require.NoError(t, err)
	require.Equal(t, 1, first.Match.HomeScore)
	require.Equal(t, MutationApplied, first.MutationStatus)
	require.False(t, first.Duplicate)
	versionAfterFirst := first.StateVersion

	second, err := svc.AddEvent(ctx, goalCmd)
	require.NoError(t, err)
	require.True(t, second.Duplicate)
	require.Equal(t, MutationApplied, second.MutationStatus)
	require.Equal(t, 1, second.Match.HomeScore)
	require.Equal(t, versionAfterFirst, second.StateVersion)

	// Y en base de datos hay un solo evento y un solo gol.
	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, 1, stored.HomeScore)
	require.Len(t, repo.events, 1)
}

// TestStateVersionIncrementaEnCadaMutacionAplicada.
func TestStateVersionIncrementaEnCadaMutacionAplicada(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, int64(1), stored.StateVersion)

	res, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)
	require.Equal(t, int64(2), res.StateVersion)

	goalCmd := eventsCmd(match.CommandGoal, "m-2")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID
	res, err = svc.AddEvent(ctx, goalCmd)
	require.NoError(t, err)
	require.Equal(t, int64(3), res.StateVersion)

	stored, err = svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, int64(3), stored.StateVersion)
}
