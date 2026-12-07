package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestMaquinaDeEstadosScheduledLiveFinished(t *testing.T) {
	now := baseTime()
	m := match.Match{Status: match.StatusScheduled, Clock: match.ClockState{Period: 1}}

	require.NoError(t, m.Start(now))
	require.Equal(t, match.StatusLive, m.Status)
	require.True(t, m.Clock.IsRunning)

	require.NoError(t, m.Finish("player-1", now.Add(10*time.Minute)))
	require.Equal(t, match.StatusFinished, m.Status)
	require.False(t, m.Clock.IsRunning)
	require.Equal(t, "player-1", m.MVPPlayerID)
}

func TestNoSePuedeIniciarUnPartidoFinalizado(t *testing.T) {
	m := match.Match{Status: match.StatusFinished}
	err := m.Start(baseTime())
	require.Error(t, err)
	require.Equal(t, contract.ErrInvalidState, contract.AsAppError(err).Code)
}

func TestNoSePuedeIniciarElRelojDosVeces(t *testing.T) {
	now := baseTime()
	m := match.Match{Status: match.StatusLive, Clock: match.ClockState{Period: 1}}
	m.Clock.Start(now)
	require.Error(t, m.Start(now))
}

func TestCierreExigeMVP(t *testing.T) {
	m := match.Match{Status: match.StatusLive}
	require.Error(t, m.Finish("", baseTime()))
}

func TestSoloElAdminRevierteElEstado(t *testing.T) {
	m := match.Match{Status: match.StatusFinished, Clock: match.ClockState{Period: 2}}
	require.NoError(t, m.RevertByAdmin(match.StatusLive))
	require.Equal(t, match.StatusLive, m.Status)
	require.False(t, m.Clock.IsRunning)
}
