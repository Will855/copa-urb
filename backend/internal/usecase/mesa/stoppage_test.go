package mesa

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
)

// TestFaltaConRelojCronometradoDetieneElRelojEnLaMismaTransaccion.
//
// Con clock_type STOPPAGE, registrar una falta desde el Operador 2 pausa el
// reloj de forma atomica: el acumulado refleja el delta y el reloj queda
// detenido en el mismo commit que registra la falta.
func TestFaltaConRelojCronometradoDetieneElRelojEnLaMismaTransaccion(t *testing.T) {
	svc, repo, clk, _ := newTestService(t, stoppageRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	clk.Advance(30 * time.Second)

	foulCmd := eventsCmd(match.CommandFoul, "m-2")
	foulCmd.TeamID = homeTeamID
	foulCmd.PlayerID = homePlayerID

	res, err := svc.AddEvent(ctx, foulCmd)
	require.NoError(t, err)

	// El reloj quedo pausado en la misma transaccion que la falta.
	require.False(t, res.Match.Clock.IsRunning)
	require.Nil(t, res.Match.Clock.StartedAtUTC)
	require.Equal(t, int64(30000), res.Match.Clock.AccumulatedMS)

	// Y el estado persistido es el mismo (un solo commit).
	stored, err := repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.False(t, stored.Clock.IsRunning)
	require.Equal(t, int64(30000), stored.Clock.AccumulatedMS)
	require.Equal(t, 1, stored.HomeFoulsPeriod)
}

// TestTimeoutDelOperador1ConRelojCronometradoDetieneElReloj.
func TestTimeoutDelOperador1ConRelojCronometradoDetieneElReloj(t *testing.T) {
	svc, _, clk, _ := newTestService(t, stoppageRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)
	clk.Advance(20 * time.Second)

	timeoutCmd := clockCmd(match.CommandTimeout, "m-2")
	timeoutCmd.TeamID = awayTeamID

	res, err := svc.Clock(ctx, timeoutCmd)
	require.NoError(t, err)
	require.False(t, res.Match.Clock.IsRunning)
	require.Equal(t, int64(20000), res.Match.Clock.AccumulatedMS)
	require.Equal(t, 1, res.Match.AwayTimeoutsPeriod)
}

// TestConRelojContinuoLaFaltaNoDetieneElReloj.
func TestConRelojContinuoLaFaltaNoDetieneElReloj(t *testing.T) {
	svc, _, clk, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)
	clk.Advance(30 * time.Second)

	foulCmd := eventsCmd(match.CommandFoul, "m-2")
	foulCmd.TeamID = homeTeamID

	res, err := svc.AddEvent(ctx, foulCmd)
	require.NoError(t, err)
	require.True(t, res.Match.Clock.IsRunning)
	require.Equal(t, int64(0), res.Match.Clock.AccumulatedMS)
}
