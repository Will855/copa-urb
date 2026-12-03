package mesa

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// TestGoalIncrementaElMarcadorYRegistraElEvento.
func TestGoalIncrementaElMarcadorYRegistraElEvento(t *testing.T) {
	svc, _, _, pub := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	goalCmd := eventsCmd(match.CommandGoal, "m-2")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID
	goalCmd.LocalMatchElapsedMS = 61000

	res, err := svc.AddEvent(ctx, goalCmd)
	require.NoError(t, err)
	require.Equal(t, 1, res.Match.HomeScore)
	require.Equal(t, 0, res.Match.AwayScore)
	require.NotNil(t, res.Event)
	require.Equal(t, match.EventGoal, res.Event.Type)
	require.Equal(t, homeTeamID, res.Event.TeamID)
	require.Equal(t, homePlayerID, res.Event.PlayerID)
	// Minuto oficial: offset 0 + floor(61000/60000) + 1 = 2.
	require.Equal(t, 2, res.Event.MatchMinute)
	require.Equal(t, int64(61000), res.Event.ElapsedMSInPeriod)
	require.Equal(t, "m-2", res.Event.ClientMutationID)

	// El bus recibio el evento del acta y la actualizacion del marcador.
	require.Contains(t, pub.types(), events.TypeMatchEventAdded)
	require.Contains(t, pub.types(), events.TypeMatchScoreUpdated)
}

// TestUndoAnulaElEventoYRevierteElMarcador.
func TestUndoAnulaElEventoYRevierteElMarcador(t *testing.T) {
	svc, repo, _, pub := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	goalCmd := eventsCmd(match.CommandGoal, "m-2")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID
	goal, err := svc.AddEvent(ctx, goalCmd)
	require.NoError(t, err)
	require.Equal(t, 1, goal.Match.HomeScore)

	undoCmd := eventsCmd(match.CommandUndo, "m-3")
	undoCmd.EventID = goal.Event.ID

	res, err := svc.Undo(ctx, undoCmd)
	require.NoError(t, err)
	require.Equal(t, 0, res.Match.HomeScore)
	require.NotNil(t, res.Event)
	require.NotNil(t, res.Event.VoidedAtUTC)

	// El evento sigue en el acta, pero anulado logicamente.
	stored, err := repo.EventByID(ctx, goal.Event.ID)
	require.NoError(t, err)
	require.True(t, stored.IsVoided())

	// Y en base de datos el marcador esta revertido.
	matchState, err := repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, 0, matchState.HomeScore)

	require.Contains(t, pub.types(), events.TypeMatchEventVoided)
}

// TestUndoDeUnEventoDeOtroPartidoFalla.
func TestUndoDeUnEventoDeOtroPartidoFalla(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	undoCmd := eventsCmd(match.CommandUndo, "m-2")
	undoCmd.EventID = "evento-inexistente"

	_, err = svc.Undo(ctx, undoCmd)
	require.Error(t, err)
	require.Equal(t, contract.ErrNotFound, contract.AsAppError(err).Code)
}

// TestTarjetaRojaMarcaSuspension.
func TestTarjetaRojaMarcaSuspension(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	redCmd := eventsCmd(match.CommandRed, "m-2")
	redCmd.TeamID = awayTeamID
	redCmd.PlayerID = awayPlayerID

	res, err := svc.AddEvent(ctx, redCmd)
	require.NoError(t, err)
	require.NotNil(t, res.Event)
	require.Equal(t, true, res.Event.Metadata["suspended"])
	require.Equal(t, 2, res.Event.Metadata["penaltyMinutes"])
}

// TestElEventoExigeUnEquipoQueJuega.
func TestElEventoExigeUnEquipoQueJuega(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	goalCmd := eventsCmd(match.CommandGoal, "m-2")
	goalCmd.TeamID = "equipo-que-no-juega"

	_, err = svc.AddEvent(ctx, goalCmd)
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}
