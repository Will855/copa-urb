package match_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
)

func TestOfficialMinuteUsaFloorDelElapsedMasUno(t *testing.T) {
	// Primer periodo: offset 0.
	require.Equal(t, 1, match.OfficialMinute(1, 0, 15))
	require.Equal(t, 1, match.OfficialMinute(1, 59999, 15))
	require.Equal(t, 2, match.OfficialMinute(1, 60000, 15))
	require.Equal(t, 2, match.OfficialMinute(1, 119999, 15))
	require.Equal(t, 3, match.OfficialMinute(1, 120000, 15))
}

func TestOfficialMinuteAplicaElOffsetDelPeriodo(t *testing.T) {
	// Segundo periodo: continua tras la duracion del primer tiempo.
	require.Equal(t, 16, match.OfficialMinute(2, 0, 15))
	require.Equal(t, 16, match.OfficialMinute(2, 59999, 15))
	require.Equal(t, 17, match.OfficialMinute(2, 60000, 15))
	require.Equal(t, 30, match.OfficialMinute(2, 14*60000, 15))

	// Con otros valores de configuracion el offset cambia.
	require.Equal(t, 21, match.OfficialMinute(2, 0, 20))
}

func TestOfficialMinuteConReglasDelTorneo(t *testing.T) {
	rules := match.Rules{HalfDurationMinutes: 20}
	require.Equal(t, 21, rules.OfficialMinute(2, 0))
	require.Equal(t, 22, rules.OfficialMinute(2, 60000))
	require.Equal(t, 0, rules.PeriodOffset(1))
	require.Equal(t, 20, rules.PeriodOffset(2))
}

func TestOfficialMinuteToleraElapsedNegativo(t *testing.T) {
	require.Equal(t, 1, match.OfficialMinute(1, -5000, 15))
}
