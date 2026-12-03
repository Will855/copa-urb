package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValidatePairHomeAwayIguales verifica el rechazo de un equipo consigo mismo.
func TestValidatePairHomeAwayIguales(t *testing.T) {
	err := ValidatePair("tor1", "t1", "t1", "tor1", "tor1")
	require.ErrorIs(t, err, ErrSameTeam)
}

// TestValidatePairEquiposDeDistintoTorneo verifica el rechazo cuando uno de
// los equipos pertenece a otro torneo.
func TestValidatePairEquiposDeDistintoTorneo(t *testing.T) {
	err := ValidatePair("tor1", "t1", "t2", "tor1", "tor2")
	require.ErrorIs(t, err, ErrTeamNotInTournament)

	err = ValidatePair("tor1", "t1", "t2", "tor2", "tor1")
	require.ErrorIs(t, err, ErrTeamNotInTournament)
}

// TestValidatePairValido verifica el camino feliz.
func TestValidatePairValido(t *testing.T) {
	err := ValidatePair("tor1", "t1", "t2", "tor1", "tor1")
	require.NoError(t, err)
}

// TestValidateNoDuplicatePair verifica la deteccion de duplicados en la fase,
// insensible a la orientacion local/visitante.
func TestValidateNoDuplicatePair(t *testing.T) {
	existing := []Pair{{HomeTeamID: "t1", AwayTeamID: "t2"}}

	err := ValidateNoDuplicatePair(existing, Pair{HomeTeamID: "t1", AwayTeamID: "t2"})
	require.ErrorIs(t, err, ErrDuplicatePair)

	err = ValidateNoDuplicatePair(existing, Pair{HomeTeamID: "t2", AwayTeamID: "t1"})
	require.ErrorIs(t, err, ErrDuplicatePair)

	err = ValidateNoDuplicatePair(existing, Pair{HomeTeamID: "t3", AwayTeamID: "t4"})
	require.NoError(t, err)
}

// TestValidateScores verifica el rechazo de marcadores negativos.
func TestValidateScores(t *testing.T) {
	require.ErrorIs(t, ValidateScores(-1, 0), ErrInvalidScore)
	require.ErrorIs(t, ValidateScores(0, -3), ErrInvalidScore)
	require.NoError(t, ValidateScores(0, 0))
}

// TestValidatePhase verifica las fases admitidas.
func TestValidatePhase(t *testing.T) {
	require.NoError(t, ValidatePhase(""))
	require.NoError(t, ValidatePhase(PhaseRegular))
	require.NoError(t, ValidatePhase(PhaseKnockout))
	require.NoError(t, ValidatePhase("GROUP_A"))
	require.ErrorIs(t, ValidatePhase("semifinal"), ErrInvalidPhase)
	require.ErrorIs(t, ValidatePhase("GRUPO A"), ErrInvalidPhase)
	require.ErrorIs(t, ValidatePhase("A_MUY_LARGO_QUE_SUPERA_EL_LIMITE_DE_FASES"), ErrInvalidPhase)
}

// TestCanTransition verifica la maquina de estados normal.
func TestCanTransition(t *testing.T) {
	assert.True(t, CanTransition(StatusScheduled, StatusLive))
	assert.True(t, CanTransition(StatusLive, StatusFinished))

	assert.False(t, CanTransition(StatusScheduled, StatusFinished))
	assert.False(t, CanTransition(StatusLive, StatusScheduled))
	assert.False(t, CanTransition(StatusFinished, StatusLive))
	assert.False(t, CanTransition(StatusFinished, StatusScheduled))
}

// TestCanAdminTransition verifica que el Admin puede revertir estados.
func TestCanAdminTransition(t *testing.T) {
	assert.True(t, CanAdminTransition(StatusFinished, StatusLive))
	assert.True(t, CanAdminTransition(StatusLive, StatusScheduled))
	assert.True(t, CanAdminTransition(StatusScheduled, StatusFinished))
	assert.False(t, CanAdminTransition(StatusLive, "CANCELLED"))
}
