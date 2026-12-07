package tournament

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// reglasValidas es una configuracion que cumple todas las reglas.
func reglasValidas() Rules {
	return Rules{
		MaxTeams:              8,
		MinPlayers:            5,
		MaxPlayers:            12,
		HalfDurationMinutes:   15,
		ClockType:             ClockTypeStoppage,
		TimeoutsPerHalf:       1,
		AccumulatedFoulsLimit: 5,
		YellowCardsSuspension: 2,
		RedCardPenaltyMinutes: 2,
		Tiebreakers:           DefaultTiebreakersAsStrings(),
	}
}

func TestValidateAceptaConfiguracionValida(t *testing.T) {
	require.Nil(t, reglasValidas().Validate())
}

func TestValidateMaxTeams(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"un equipo falla", 1, false},
		{"minimo valido", 2, true},
		{"maximo valido", 64, true},
		{"un equipo de mas falla", 65, false},
		{"cero falla", 0, false},
		{"negativo falla", -3, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.MaxTeams = tc.valor

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Equal(t, contract.ErrValidation, err.Code)
			assert.Contains(t, err.Details, "maxTeams")
		})
	}
}

func TestValidateMinPlayers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"dos jugadores falla", 2, false},
		{"tres jugadores vale", 3, true},
		{"cero falla", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.MinPlayers = tc.valor
			r.MaxPlayers = 12

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "minPlayers")
		})
	}
}

func TestValidateMaxPlayers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		min    int
		max    int
		valido bool
	}{
		{"igual al minimo vale", 5, 5, true},
		{"mayor que el minimo vale", 5, 12, true},
		{"menor que el minimo falla", 5, 4, false},
		{"por encima del maximo falla", 5, 31, false},
		{"treinta vale", 5, 30, true},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.MinPlayers = tc.min
			r.MaxPlayers = tc.max

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "maxPlayers")
		})
	}
}

func TestValidateHalfDurationMinutes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"cuatro minutos falla", 4, false},
		{"cinco minutos vale", 5, true},
		{"cuarenta y cinco vale", 45, true},
		{"cuarenta y seis falla", 46, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.HalfDurationMinutes = tc.valor

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "halfDurationMinutes")
		})
	}
}

func TestValidateTimeoutsPerHalf(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"cero vale", 0, true},
		{"cinco vale", 5, true},
		{"seis falla", 6, false},
		{"negativo falla", -1, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.TimeoutsPerHalf = tc.valor

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "timeoutsPerHalf")
		})
	}
}

func TestValidateAccumulatedFoulsLimit(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"dos falla", 2, false},
		{"tres vale", 3, true},
		{"quince vale", 15, true},
		{"dieciseis falla", 16, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.AccumulatedFoulsLimit = tc.valor

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "accumulatedFoulsLimit")
		})
	}
}

func TestValidateYellowCardsSuspension(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"cero falla", 0, false},
		{"uno vale", 1, true},
		{"diez vale", 10, true},
		{"once falla", 11, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.YellowCardsSuspension = tc.valor

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "yellowCardsSuspension")
		})
	}
}

func TestValidateRedCardPenaltyMinutes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		valor  int
		valido bool
	}{
		{"cero falla", 0, false},
		{"uno vale", 1, true},
		{"diez vale", 10, true},
		{"once falla", 11, false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			r := reglasValidas()
			r.RedCardPenaltyMinutes = tc.valor

			err := r.Validate()
			if tc.valido {
				assert.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			assert.Contains(t, err.Details, "redCardPenaltyMinutes")
		})
	}
}

func TestValidateClockType(t *testing.T) {
	t.Parallel()

	assert.Nil(t, reglasValidas().Validate())

	r := reglasValidas()
	r.ClockType = "GLOBAL"
	err := r.Validate()
	require.NotNil(t, err)
	assert.Contains(t, err.Details, "clockType")
}

func TestValidateTiebreakersVacioFalla(t *testing.T) {
	t.Parallel()

	r := reglasValidas()
	r.Tiebreakers = []string{}

	err := r.Validate()
	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, err.Code)
	assert.Contains(t, err.Details, "tiebreakers")
}

func TestValidateTiebreakersDesconocidoFalla(t *testing.T) {
	t.Parallel()

	r := reglasValidas()
	r.Tiebreakers = []string{"GOAL_DIFF", "RANDOM_WINNER"}

	err := r.Validate()
	require.NotNil(t, err)
	assert.Contains(t, err.Details, "tiebreakers")
}

func TestValidateTiebreakersDuplicadoFalla(t *testing.T) {
	t.Parallel()

	r := reglasValidas()
	r.Tiebreakers = []string{"GOAL_DIFF", "GOAL_DIFF"}

	err := r.Validate()
	require.NotNil(t, err)
	assert.Contains(t, err.Details, "tiebreakers")
}

func TestValidateTiebreakersValidos(t *testing.T) {
	t.Parallel()

	r := reglasValidas()
	r.Tiebreakers = []string{"FAIR_PLAY", "GOALS_FOR"}

	assert.Nil(t, r.Validate())
}

func TestValidateSlug(t *testing.T) {
	t.Parallel()

	validos := []string{"copa-2025", "abc", "torneo1", "a-b-c-1"}
	for _, slug := range validos {
		assert.Nil(t, ValidateSlug(slug), slug)
	}

	invalidos := []string{"", "ab", "Copa", "copa 2025", "copa_2025", "-copa", "copa-", "copa--2025"}
	for _, slug := range invalidos {
		assert.NotNil(t, ValidateSlug(slug), slug)
	}
}

func TestValidateSlugLargo(t *testing.T) {
	t.Parallel()

	largo := ""
	for i := 0; i < 65; i++ {
		largo += "a"
	}
	assert.NotNil(t, ValidateSlug(largo))
}
