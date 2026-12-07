package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func liveMatch() match.Match {
	m := match.Match{
		ID:           "match-1",
		TournamentID: "tor-1",
		Status:       match.StatusLive,
		HomeTeamID:   "home",
		AwayTeamID:   "away",
		Clock:        match.ClockState{Period: 1},
	}
	return m
}

func TestGoalIncrementaElMarcador(t *testing.T) {
	m := liveMatch()
	rules := match.Rules{HalfDurationMinutes: 15, TimeoutsPerHalf: 1}

	ev, err := m.ApplyEvent(match.EventGoal, "home", "player-1", rules, 61000, baseTime())
	require.NoError(t, err)
	require.Equal(t, 1, m.HomeScore)
	require.Equal(t, 0, m.AwayScore)
	require.Equal(t, match.EventGoal, ev.Type)
	// Minuto oficial: offset 0 + floor(61000/60000) + 1 = 2.
	require.Equal(t, 2, ev.MatchMinute)
	require.Equal(t, int64(61000), ev.ElapsedMSInPeriod)
}

func TestFoulAcumulaYMarcaElLimite(t *testing.T) {
	m := liveMatch()
	rules := match.Rules{HalfDurationMinutes: 15, AccumulatedFoulsLimit: 2}

	_, err := m.ApplyEvent(match.EventFoul, "home", "player-1", rules, 0, baseTime())
	require.NoError(t, err)
	require.Equal(t, 1, m.HomeFoulsPeriod)

	ev, err := m.ApplyEvent(match.EventFoul, "home", "player-1", rules, 0, baseTime())
	require.NoError(t, err)
	require.Equal(t, 2, m.HomeFoulsPeriod)
	require.Equal(t, true, ev.Metadata["foulLimitReached"])
}

func TestTimeoutRespetaElLimiteDelPeriodo(t *testing.T) {
	m := liveMatch()
	rules := match.Rules{HalfDurationMinutes: 15, TimeoutsPerHalf: 1}

	_, err := m.ApplyEvent(match.EventTimeout, "home", "", rules, 0, baseTime())
	require.NoError(t, err)
	require.Equal(t, 1, m.HomeTimeoutsPeriod)

	_, err = m.ApplyEvent(match.EventTimeout, "home", "", rules, 0, baseTime())
	require.Error(t, err)
	require.Equal(t, contract.ErrConflict, contract.AsAppError(err).Code)
	require.Equal(t, 1, m.HomeTimeoutsPeriod)
}

func TestEventosSobreUnEquipoQueNoJuega(t *testing.T) {
	m := liveMatch()
	rules := match.DefaultRules()

	_, err := m.ApplyEvent(match.EventGoal, "other", "player-1", rules, 0, baseTime())
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestEventosSobreUnPartidoNoVivo(t *testing.T) {
	m := match.Match{ID: "match-1", Status: match.StatusScheduled, HomeTeamID: "home", AwayTeamID: "away"}
	_, err := m.ApplyEvent(match.EventGoal, "home", "player-1", match.DefaultRules(), 0, baseTime())
	require.Error(t, err)
	require.Equal(t, contract.ErrInvalidState, contract.AsAppError(err).Code)
}

func TestUndoRevierteElMarcador(t *testing.T) {
	m := liveMatch()
	rules := match.DefaultRules()

	ev, err := m.ApplyEvent(match.EventGoal, "home", "player-1", rules, 0, baseTime())
	require.NoError(t, err)
	require.Equal(t, 1, m.HomeScore)

	require.NoError(t, m.VoidEvent(ev))
	require.Equal(t, 0, m.HomeScore)
}

func TestUndoRevierteFaltasYTimeouts(t *testing.T) {
	m := liveMatch()
	rules := match.Rules{AccumulatedFoulsLimit: 5, TimeoutsPerHalf: 2}

	foul, err := m.ApplyEvent(match.EventFoul, "away", "player-2", rules, 0, baseTime())
	require.NoError(t, err)
	require.Equal(t, 1, m.AwayFoulsPeriod)
	require.NoError(t, m.VoidEvent(foul))
	require.Equal(t, 0, m.AwayFoulsPeriod)

	to, err := m.ApplyEvent(match.EventTimeout, "away", "", rules, 0, baseTime())
	require.NoError(t, err)
	require.Equal(t, 1, m.AwayTimeoutsPeriod)
	require.NoError(t, m.VoidEvent(to))
	require.Equal(t, 0, m.AwayTimeoutsPeriod)
}

func TestUndoDeUnEventoYaAnulado(t *testing.T) {
	m := liveMatch()
	rules := match.DefaultRules()
	ev, err := m.ApplyEvent(match.EventGoal, "home", "player-1", rules, 0, baseTime())
	require.NoError(t, err)

	voidedAt := baseTime()
	ev.VoidedAtUTC = &voidedAt
	require.Error(t, m.VoidEvent(ev))
}

func TestTarjetaExigeEquipo(t *testing.T) {
	m := liveMatch()
	_, err := m.ApplyEvent(match.EventYellow, "", "player-1", match.DefaultRules(), 0, baseTime())
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestEventoEnPartidoFinalizado(t *testing.T) {
	m := liveMatch()
	m.Status = match.StatusFinished
	_, err := m.ApplyEvent(match.EventGoal, "home", "player-1", match.DefaultRules(), 0, time.Now())
	require.Error(t, err)
}
