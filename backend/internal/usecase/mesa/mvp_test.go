package mesa

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// TestElCierreExigeUnMVP.
func TestElCierreExigeUnMVP(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	_, err = svc.Clock(ctx, clockCmd(match.CommandFinish, "m-2"))
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)

	// El partido sigue vivo.
	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, match.StatusLive, stored.Status)
}

// TestElMVPDebePertenecerAUnoDeLosEquiposDelPartido.
func TestElMVPDebePertenecerAUnoDeLosEquiposDelPartido(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	finish := clockCmd(match.CommandFinish, "m-2")
	finish.MVPPlayerID = outsiderPlayerID

	_, err = svc.Clock(ctx, finish)
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)

	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, match.StatusLive, stored.Status)
	require.Equal(t, "", stored.MVPPlayerID)
}

// TestElCierreRegistraElMVPYCierraElPartido.
func TestElCierreRegistraElMVPYCierraElPartido(t *testing.T) {
	svc, _, _, pub := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	finish := clockCmd(match.CommandFinish, "m-2")
	finish.MVPPlayerID = homePlayerID

	res, err := svc.Clock(ctx, finish)
	require.NoError(t, err)
	require.Equal(t, match.StatusFinished, res.Match.Status)
	require.Equal(t, homePlayerID, res.Match.MVPPlayerID)
	require.False(t, res.Match.Clock.IsRunning)

	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, match.StatusFinished, stored.Status)
	require.Equal(t, homePlayerID, stored.MVPPlayerID)

	require.Contains(t, pub.types(), events.TypeMatchFinished)
}

// TestSobreUnPartidoCerradoNoSeAceptanMasEventos.
func TestSobreUnPartidoCerradoNoSeAceptanMasEventos(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	finish := clockCmd(match.CommandFinish, "m-2")
	finish.MVPPlayerID = homePlayerID
	_, err = svc.Clock(ctx, finish)
	require.NoError(t, err)

	goalCmd := eventsCmd(match.CommandGoal, "m-3")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID

	_, err = svc.AddEvent(ctx, goalCmd)
	require.Error(t, err)
	require.Equal(t, contract.ErrInvalidState, contract.AsAppError(err).Code)
}
