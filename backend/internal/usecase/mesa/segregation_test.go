package mesa

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// TestElDispositivoDeEventosNoPuedeArrancarElReloj.
func TestElDispositivoDeEventosNoPuedeArrancarElReloj(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, eventsCmd(match.CommandStart, "m-1"))
	require.Error(t, err)
	require.Equal(t, contract.ErrForbidden, contract.AsAppError(err).Code)

	// El partido sigue sin arrancar.
	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, match.StatusScheduled, stored.Status)
	require.False(t, stored.Clock.IsRunning)
}

// TestElDispositivoDelRelojNoPuedeRegistrarGoles.
func TestElDispositivoDelRelojNoPuedeRegistrarGoles(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	goalCmd := clockCmd(match.CommandGoal, "m-2")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID

	_, err = svc.AddEvent(ctx, goalCmd)
	require.Error(t, err)
	require.Equal(t, contract.ErrForbidden, contract.AsAppError(err).Code)

	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, 0, stored.HomeScore)
}

// TestUnDispositivoNoPuedeOperarEnElRolDelOtro.
func TestUnDispositivoNoPuedeOperarEnElRolDelOtro(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	// El dispositivo de eventos reclama su rol.
	_, err := svc.Claim(ctx, testMatchID, contract.OperatorEvents, eventsDevice)
	require.NoError(t, err)

	// Y despues intenta enviar un comando declarando el rol del reloj.
	cmd := eventsCmd(match.CommandGoal, "m-1")
	cmd.OperatorRole = contract.OperatorClock
	cmd.TeamID = homeTeamID
	cmd.PlayerID = homePlayerID

	_, err = svc.AddEvent(ctx, cmd)
	require.Error(t, err)
	require.Equal(t, contract.ErrForbidden, contract.AsAppError(err).Code)
}

// TestElRolReclamadoPorOtroDispositivoNoSePuedeUsar.
func TestElRolReclamadoPorOtroDispositivoNoSePuedeUsar(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Claim(ctx, testMatchID, contract.OperatorClock, clockDevice)
	require.NoError(t, err)

	intruso := clockCmd(match.CommandStart, "m-1")
	intruso.DeviceID = "device-intruso"

	_, err = svc.Clock(ctx, intruso)
	require.Error(t, err)
	require.Equal(t, contract.ErrForbidden, contract.AsAppError(err).Code)
}
