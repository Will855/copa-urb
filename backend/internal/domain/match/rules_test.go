package match_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestReglaDeTimeoutsPorPeriodo(t *testing.T) {
	rules := match.Rules{TimeoutsPerHalf: 1}

	require.NoError(t, rules.CheckTimeout(0))
	// El segundo timeout del periodo se rechaza.
	require.Error(t, rules.CheckTimeout(1))
	require.Equal(t, contract.ErrConflict, contract.AsAppError(rules.CheckTimeout(1)).Code)
}

func TestReglaDeFaltasAcumuladas(t *testing.T) {
	rules := match.Rules{AccumulatedFoulsLimit: 5}

	require.False(t, rules.FoulLimitReached(4))
	require.True(t, rules.FoulLimitReached(5))
	require.True(t, rules.FoulLimitReached(6))
}

func TestReglaDeRelojCronometrado(t *testing.T) {
	stoppage := match.Rules{ClockType: match.ClockStoppage}
	running := match.Rules{ClockType: match.ClockRunning}

	require.True(t, stoppage.ShouldStopClock(match.EventFoul))
	require.True(t, stoppage.ShouldStopClock(match.EventTimeout))
	require.False(t, stoppage.ShouldStopClock(match.EventGoal))

	require.False(t, running.ShouldStopClock(match.EventFoul))
	require.False(t, running.ShouldStopClock(match.EventTimeout))
}

func TestMVPDebePertenecerAUnoDeLosEquipos(t *testing.T) {
	require.NoError(t, match.ValidateMVP("home", "home", "away"))
	require.NoError(t, match.ValidateMVP("away", "home", "away"))

	err := match.ValidateMVP("other", "home", "away")
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)

	err = match.ValidateMVP("", "home", "away")
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestValidarJugadorEnSuEquipo(t *testing.T) {
	require.NoError(t, match.ValidatePlayerTeam("home", "home"))
	require.Error(t, match.ValidatePlayerTeam("away", "home"))
}

func TestSegregacionDualDeComandos(t *testing.T) {
	// El Operador 1 solo maneja el reloj.
	require.NoError(t, match.AuthorizeCommand(contract.OperatorClock, match.CommandStart))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorClock, match.CommandPause))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorClock, match.CommandSwitchPeriod))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorClock, match.CommandTimeout))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorClock, match.CommandFinish))
	require.Error(t, match.AuthorizeCommand(contract.OperatorClock, match.CommandGoal))

	// El Operador 2 solo maneja los eventos del acta.
	require.NoError(t, match.AuthorizeCommand(contract.OperatorEvents, match.CommandGoal))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorEvents, match.CommandFoul))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorEvents, match.CommandYellow))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorEvents, match.CommandRed))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorEvents, match.CommandUndo))
	require.Error(t, match.AuthorizeCommand(contract.OperatorEvents, match.CommandStart))

	// El admin puede hacer todo.
	require.NoError(t, match.AuthorizeCommand(contract.OperatorAdmin, match.CommandStart))
	require.NoError(t, match.AuthorizeCommand(contract.OperatorAdmin, match.CommandGoal))
}

func TestRolDeMesaPorDispositivo(t *testing.T) {
	m := match.Match{}
	m.SetRoleHolder(contract.OperatorClock, "device-1")

	require.Equal(t, "device-1", m.RoleHolder(contract.OperatorClock))
	require.True(t, m.DeviceHoldsRole(contract.OperatorClock, "device-1"))
	require.False(t, m.DeviceHoldsRole(contract.OperatorClock, "device-2"))
	require.False(t, m.DeviceHoldsRole(contract.OperatorEvents, "device-1"))

	m.ClearRoleHolder(contract.OperatorClock, "device-1")
	require.Equal(t, "", m.RoleHolder(contract.OperatorClock))
}
