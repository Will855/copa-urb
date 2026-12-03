package standings

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// rowsFrom crea filas con estadisticas fijas para probar desempates.
func rowsFrom(stats ...TeamStats) []StandingRow {
	rows := make([]StandingRow, 0, len(stats))
	for i, s := range stats {
		rows = append(rows, StandingRow{
			Position: i + 1,
			TeamID:   string(rune('a' + i)),
			TeamName: []string{"Alfa", "Bravo", "Charlie", "Delta"}[i],
			Stats:    s,
		})
	}
	return rows
}

// ties devuelve las filas ordenadas segun los criterios indicados.
func ties(t *testing.T, criteria []string, stats []TeamStats, matches []MatchInput) []string {
	t.Helper()
	rows := rowsFrom(stats...)
	SortRows(rows, criteria, matches)
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.TeamName)
	}
	return out
}

func TestTiebreakerGoalDiff(t *testing.T) {
	stats := []TeamStats{
		{Points: 6, GoalDiff: 0, GoalsFor: 5},
		{Points: 6, GoalDiff: 2, GoalsFor: 3},
	}
	order := ties(t, []string{TiebreakerGoalDiff}, stats, nil)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)
}

func TestTiebreakerGoalsFor(t *testing.T) {
	stats := []TeamStats{
		{Points: 6, GoalDiff: 1, GoalsFor: 3},
		{Points: 6, GoalDiff: 1, GoalsFor: 8},
	}
	order := ties(t, []string{TiebreakerGoalsFor}, stats, nil)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)
}

func TestTiebreakerHeadToHead(t *testing.T) {
	stats := []TeamStats{
		{Points: 6, GoalDiff: 1, GoalsFor: 3},
		{Points: 6, GoalDiff: 1, GoalsFor: 3},
	}
	// Alfa gano el duelo directo: 2-0.
	matches := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 2, AwayScore: 0, Status: StatusFinished},
	}
	order := ties(t, []string{TiebreakerHeadToHead}, stats, matches)
	require.Equal(t, []string{"Alfa", "Bravo"}, order)

	// Con el resultado invertido gana Bravo.
	inverted := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 0, AwayScore: 2, Status: StatusFinished},
	}
	order = ties(t, []string{TiebreakerHeadToHead}, stats, inverted)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)
}

func TestTiebreakerHeadToHeadEmpatePasaAlSiguienteCriterio(t *testing.T) {
	stats := []TeamStats{
		{Points: 6, GoalDiff: 1, GoalsFor: 3, FairPlayPoints: 1},
		{Points: 6, GoalDiff: 1, GoalsFor: 3, FairPlayPoints: 5},
	}
	// Duelo directo empatado: decides el fair play.
	matches := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 1, AwayScore: 1, Status: StatusFinished},
	}
	order := ties(t, []string{TiebreakerHeadToHead, TiebreakerFairPlay}, stats, matches)
	require.Equal(t, []string{"Alfa", "Bravo"}, order)
}

func TestTiebreakerFairPlay(t *testing.T) {
	stats := []TeamStats{
		{Points: 6, FairPlayPoints: 7},
		{Points: 6, FairPlayPoints: 2},
	}
	order := ties(t, []string{TiebreakerFairPlay}, stats, nil)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)
}

func TestTiebreakerAlfabeticoFinal(t *testing.T) {
	stats := []TeamStats{
		{Points: 6, GoalDiff: 0, GoalsFor: 0, FairPlayPoints: 0},
		{Points: 6, GoalDiff: 0, GoalsFor: 0, FairPlayPoints: 0},
		{Points: 6, GoalDiff: 0, GoalsFor: 0, FairPlayPoints: 0},
	}
	order := ties(t, []string{TiebreakerGoalDiff, TiebreakerGoalsFor, TiebreakerHeadToHead, TiebreakerFairPlay}, stats, nil)
	require.Equal(t, []string{"Alfa", "Bravo", "Charlie"}, order)
}

func TestSeRespetaElOrdenDeTiebreakersDelTorneo(t *testing.T) {
	// Los dos equipos empatan en puntos, pero sus criterios SEO CONTRADICTORIOS:
	// Alfa tiene mejor diferencia de goles y peor fair play que Bravo.
	stats := []TeamStats{
		{Points: 6, GoalDiff: 2, GoalsFor: 4, FairPlayPoints: 9},
		{Points: 6, GoalDiff: 1, GoalsFor: 3, FairPlayPoints: 0},
	}

	// Fair play primero: gana Bravo (menos tarjetas).
	order := ties(t, []string{TiebreakerFairPlay, TiebreakerGoalDiff}, stats, nil)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)

	// Diferencia de goles primero: gana Alfa (DG+2).
	order = ties(t, []string{TiebreakerGoalDiff, TiebreakerFairPlay}, stats, nil)
	require.Equal(t, []string{"Alfa", "Bravo"}, order)

	// Mismo conflicto entre goles a favor y fair play.
	stats = []TeamStats{
		{Points: 6, GoalDiff: 1, GoalsFor: 5, FairPlayPoints: 9},
		{Points: 6, GoalDiff: 1, GoalsFor: 4, FairPlayPoints: 0},
	}
	order = ties(t, []string{TiebreakerGoalsFor, TiebreakerFairPlay}, stats, nil)
	require.Equal(t, []string{"Alfa", "Bravo"}, order)

	order = ties(t, []string{TiebreakerFairPlay, TiebreakerGoalsFor}, stats, nil)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)
}

func TestPuntosDominanAntesDelDesempate(t *testing.T) {
	stats := []TeamStats{
		{Points: 3, GoalDiff: 10, GoalsFor: 10, FairPlayPoints: 0},
		{Points: 6, GoalDiff: 0, GoalsFor: 0, FairPlayPoints: 20},
	}
	order := ties(t, []string{TiebreakerGoalDiff}, stats, nil)
	require.Equal(t, []string{"Bravo", "Alfa"}, order)
}

func TestValidateTiebreakers(t *testing.T) {
	require.NoError(t, ValidateTiebreakers([]string{
		TiebreakerGoalDiff, TiebreakerGoalsFor, TiebreakerHeadToHead, TiebreakerFairPlay,
	}))
	require.ErrorIs(t, ValidateTiebreakers([]string{"ALEATORIO"}), ErrInvalidInput)
}
