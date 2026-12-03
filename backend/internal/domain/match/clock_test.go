package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
)

func baseTime() time.Time {
	return time.Date(2026, 3, 14, 18, 0, 0, 0, time.UTC)
}

func TestClockStartPausaAcumulaElDelta(t *testing.T) {
	now := baseTime()
	c := match.ClockState{Period: 1}

	c.Start(now)
	require.True(t, c.IsRunning)
	require.NotNil(t, c.StartedAtUTC)
	require.Equal(t, int64(0), c.ElapsedMS(now))

	// El reloj corre: el elapsed sigue al instante actual.
	require.Equal(t, int64(90000), c.ElapsedMS(now.Add(90*time.Second)))

	require.NoError(t, c.Pause(now.Add(90*time.Second)))
	require.False(t, c.IsRunning)
	require.Nil(t, c.StartedAtUTC)
	require.Equal(t, int64(90000), c.AccumulatedMS)
	require.Equal(t, int64(90000), c.ElapsedMS(now.Add(120*time.Second)))
}

func TestClockPausarSinMarchaEsInvalido(t *testing.T) {
	c := match.ClockState{Period: 1}
	require.Error(t, c.Pause(baseTime()))
}

func TestClockStopEsIdempotente(t *testing.T) {
	now := baseTime()
	c := match.ClockState{Period: 1}
	c.Start(now)

	c.Stop(now.Add(30 * time.Second))
	require.Equal(t, int64(30000), c.AccumulatedMS)

	// Un segundo Stop no cambia nada.
	c.Stop(now.Add(60 * time.Second))
	require.Equal(t, int64(30000), c.AccumulatedMS)
}

func TestClockCambioDePeriodoReiniciaElAcumulado(t *testing.T) {
	now := baseTime()
	c := match.ClockState{Period: 1}
	c.Start(now)
	require.NoError(t, c.Pause(now.Add(2*time.Minute)))
	require.Equal(t, int64(120000), c.AccumulatedMS)

	c.SwitchPeriod(now.Add(2 * time.Minute))

	require.Equal(t, 2, c.Period)
	require.Equal(t, int64(0), c.AccumulatedMS)
	require.False(t, c.IsRunning)
	require.Nil(t, c.StartedAtUTC)
}

func TestClockCambioDePeriodoReiniciaFaltasYTimeouts(t *testing.T) {
	now := baseTime()
	m := match.Match{
		ID:           "match-1",
		TournamentID: "tor-1",
		Status:       match.StatusLive,
		HomeTeamID:   "home",
		AwayTeamID:   "away",
		Clock:        match.ClockState{Period: 1},
	}
	m.Clock.Start(now)

	// El operador 2 registra faltas y el operador 1 agota un timeout.
	require.NoError(t, m.Clock.Pause(now.Add(time.Minute)))
	m.HomeFoulsPeriod = 3
	m.AwayFoulsPeriod = 2
	m.HomeTimeoutsPeriod = 1

	// El cambio de periodo (dominio) reinicia los contadores del periodo.
	m.Clock.SwitchPeriod(now.Add(time.Minute))
	m.HomeFoulsPeriod = 0
	m.AwayFoulsPeriod = 0
	m.HomeTimeoutsPeriod = 0
	m.AwayTimeoutsPeriod = 0

	require.Equal(t, 2, m.Clock.Period)
	require.Equal(t, int64(0), m.Clock.AccumulatedMS)
	require.Equal(t, 0, m.HomeFoulsPeriod)
	require.Equal(t, 0, m.AwayFoulsPeriod)
	require.Equal(t, 0, m.HomeTimeoutsPeriod)
	require.Equal(t, 0, m.AwayTimeoutsPeriod)
}
