package mesa

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// clockCmd construye un comando del Operador 1 (reloj).
func clockCmd(kind match.CommandKind, mutationID string) Command {
	return Command{
		MatchID:          testMatchID,
		Kind:             kind,
		ClientMutationID: mutationID,
		DeviceID:         clockDevice,
		OperatorRole:     contract.OperatorClock,
	}
}

// eventsCmd construye un comando del Operador 2 (eventos).
func eventsCmd(kind match.CommandKind, mutationID string) Command {
	return Command{
		MatchID:          testMatchID,
		Kind:             kind,
		ClientMutationID: mutationID,
		DeviceID:         eventsDevice,
		OperatorRole:     contract.OperatorEvents,
	}
}

func TestRelojArrancaPausaYAcumulaElDelta(t *testing.T) {
	svc, _, clk, _ := newTestService(t, runningRules())
	ctx := context.Background()

	res, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)
	require.Equal(t, match.StatusLive, res.Match.Status)
	require.True(t, res.Match.Clock.IsRunning)
	require.Equal(t, 1, res.Match.Clock.Period)
	require.Equal(t, int64(2), res.StateVersion)

	// El reloj corre: 90 segundos de juego.
	clk.Advance(90 * time.Second)

	res, err = svc.Clock(ctx, clockCmd(match.CommandPause, "m-2"))
	require.NoError(t, err)
	require.False(t, res.Match.Clock.IsRunning)
	require.Nil(t, res.Match.Clock.StartedAtUTC)
	require.Equal(t, int64(90000), res.Match.Clock.AccumulatedMS)
	require.Equal(t, int64(90000), res.Match.Clock.ElapsedMS(clk.NowUTC()))
	require.Equal(t, int64(3), res.StateVersion)
}

func TestRelojPausarSinMarchaFalla(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandPause, "m-1"))
	require.Error(t, err)
	require.Equal(t, contract.ErrInvalidState, contract.AsAppError(err).Code)
}

func TestCambioDePeriodoReiniciaAcumuladoFaltasYTimeouts(t *testing.T) {
	svc, _, clk, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	// El Operador 2 registra una falta.
	foulCmd := eventsCmd(match.CommandFoul, "m-2")
	foulCmd.TeamID = homeTeamID
	foulCmd.PlayerID = homePlayerID
	_, err = svc.AddEvent(ctx, foulCmd)
	require.NoError(t, err)

	// El Operador 1 agota el timeout del local.
	timeoutCmd := clockCmd(match.CommandTimeout, "m-3")
	timeoutCmd.TeamID = homeTeamID
	_, err = svc.Clock(ctx, timeoutCmd)
	require.NoError(t, err)

	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, 1, stored.HomeFoulsPeriod)
	require.Equal(t, 1, stored.HomeTimeoutsPeriod)

	clk.Advance(45 * time.Second)

	res, err := svc.Clock(ctx, clockCmd(match.CommandSwitchPeriod, "m-4"))
	require.NoError(t, err)
	require.Equal(t, 2, res.Match.Clock.Period)
	require.Equal(t, int64(0), res.Match.Clock.AccumulatedMS)
	require.Equal(t, 0, res.Match.HomeFoulsPeriod)
	require.Equal(t, 0, res.Match.AwayFoulsPeriod)
	require.Equal(t, 0, res.Match.HomeTimeoutsPeriod)
	require.Equal(t, 0, res.Match.AwayTimeoutsPeriod)
	require.False(t, res.Match.Clock.IsRunning)
}

func TestReclamarRolDeMesa(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	m, err := svc.Claim(ctx, testMatchID, contract.OperatorClock, clockDevice)
	require.NoError(t, err)
	require.Equal(t, clockDevice, m.ClockOperatorDeviceID)

	// Un segundo dispositivo no puede quedarse con el mismo rol.
	_, err = svc.Claim(ctx, testMatchID, contract.OperatorClock, "otro-device")
	require.Error(t, err)
	require.Equal(t, contract.ErrConflict, contract.AsAppError(err).Code)

	// El otro rol si es libre.
	m, err = svc.Claim(ctx, testMatchID, contract.OperatorEvents, eventsDevice)
	require.NoError(t, err)
	require.Equal(t, eventsDevice, m.EventsOperatorDeviceID)
}
