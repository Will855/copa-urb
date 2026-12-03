package standings

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// eqStats es una asercion comoda sobre las estadisticas de un equipo.
func eqStats(t *testing.T, teamID string, want TeamStats, rows []StandingRow) {
	t.Helper()
	for _, r := range rows {
		if r.TeamID == teamID {
			require.Equal(t, want, r.Stats, "estadisticas de %s", teamID)
			return
		}
	}
	t.Fatalf("no se encontro el equipo %s en la tabla", teamID)
}

func TestBuildTableCalculaEstadisticas(t *testing.T) {
	tournament := TournamentInput{
		ID:                    "tor-1",
		Tiebreakers:           []string{TiebreakerGoalDiff, TiebreakerGoalsFor, TiebreakerHeadToHead, TiebreakerFairPlay},
		YellowCardsSuspension: 2,
	}
	teams := []TeamInput{
		{ID: "a", Name: "Alfa"},
		{ID: "b", Name: "Bravo"},
		{ID: "c", Name: "Charlie"},
	}
	matches := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 3, AwayScore: 1, Status: StatusFinished},
		{ID: "m2", HomeTeamID: "b", AwayTeamID: "c", HomeScore: 2, AwayScore: 2, Status: StatusFinished},
		{ID: "m3", HomeTeamID: "a", AwayTeamID: "c", HomeScore: 0, AwayScore: 0, Status: StatusLive},
		// No cuenta: aun no se ha disputado.
		{ID: "m4", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 9, AwayScore: 0, Status: "SCHEDULED"},
	}

	rows, err := BuildTable(tournament, teams, matches, nil)
	require.NoError(t, err)
	require.Len(t, rows, 3)

	eqStats(t, "a", TeamStats{
		Played: 2, Won: 1, Drawn: 1, Lost: 0,
		GoalsFor: 3, GoalsAgainst: 1, GoalDiff: 2, Points: 4,
	}, rows)
	eqStats(t, "b", TeamStats{
		Played: 2, Won: 1, Drawn: 1, Lost: 0,
		GoalsFor: 3, GoalsAgainst: 3, GoalDiff: 0, Points: 4,
	}, rows)
	eqStats(t, "c", TeamStats{
		Played: 2, Won: 0, Drawn: 2, Lost: 0,
		GoalsFor: 2, GoalsAgainst: 2, GoalDiff: 0, Points: 2,
	}, rows)

	// Posiciones: Alfa (4pts, DG+2) > Bravo (4pts, DG 0) > Charlie (2pts).
	require.Equal(t, 1, rows[0].Position)
	require.Equal(t, "a", rows[0].TeamID)
	require.Equal(t, 2, rows[1].Position)
	require.Equal(t, "b", rows[1].TeamID)
	require.Equal(t, 3, rows[2].Position)
	require.Equal(t, "c", rows[2].TeamID)
}

func TestBuildTableCuentaFairPlayYExcluyeEventosAnulados(t *testing.T) {
	tournament := TournamentInput{
		ID:                    "tor-1",
		Tiebreakers:           []string{TiebreakerFairPlay},
		YellowCardsSuspension: 2,
	}
	teams := []TeamInput{{ID: "a", Name: "Alfa"}, {ID: "b", Name: "Bravo"}}
	matches := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 1, AwayScore: 1, Status: StatusFinished},
	}
	voided := time.Now()
	events := []EventInput{
		{ID: "e1", Type: EventYellow, TeamID: "a", PlayerID: "p1"},
		{ID: "e2", Type: EventYellow, TeamID: "a", PlayerID: "p2"},
		// Evento anulado: no cuenta ni para tarjetas ni para fair play.
		{ID: "e3", Type: EventRed, TeamID: "a", PlayerID: "p3", VoidedAtUTC: &voided},
		{ID: "e4", Type: EventYellow, TeamID: "b", PlayerID: "p4"},
	}

	rows, err := BuildTable(tournament, teams, matches, events)
	require.NoError(t, err)

	eqStats(t, "a", TeamStats{
		Played: 1, Drawn: 1,
		GoalsFor: 1, GoalsAgainst: 1, GoalDiff: 0, Points: 1,
		FairPlayPoints: 2,
	}, rows)
	eqStats(t, "b", TeamStats{
		Played: 1, Drawn: 1,
		GoalsFor: 1, GoalsAgainst: 1, GoalDiff: 0, Points: 1,
		FairPlayPoints: 1,
	}, rows)

	// Bravo tiene menos tarjetas: va por delante.
	require.Equal(t, "b", rows[0].TeamID)
	require.Equal(t, "a", rows[1].TeamID)
}

func TestBuildTableEsDeterminista(t *testing.T) {
	tournament := TournamentInput{ID: "tor-1", Tiebreakers: []string{TiebreakerGoalDiff}}
	teams := []TeamInput{{ID: "a", Name: "Alfa"}, {ID: "b", Name: "Bravo"}}
	matches := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 0, AwayScore: 0, Status: StatusFinished},
	}

	first, err := BuildTable(tournament, teams, matches, nil)
	require.NoError(t, err)
	// Se invierte el orden de entrada: el resultado no debe cambiar.
	second, err := BuildTable(tournament, []TeamInput{teams[1], teams[0]}, matches, nil)
	require.NoError(t, err)
	require.Equal(t, first, second)
}

func TestBuildTableRechazaCriterioDesconocido(t *testing.T) {
	tournament := TournamentInput{ID: "tor-1", Tiebreakers: []string{"SORTEIO"}}
	teams := []TeamInput{{ID: "a", Name: "Alfa"}}

	_, err := BuildTable(tournament, teams, nil, nil)
	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestComputePlayerStats(t *testing.T) {
	players := []PlayerInput{
		{ID: "p1", TeamID: "a", FullName: "Ana", IsGoalkeeper: true},
		{ID: "p2", TeamID: "a", FullName: "Beto"},
		{ID: "p3", TeamID: "b", FullName: "Caro", IsCaptain: true},
	}
	teams := []TeamInput{{ID: "a", Name: "Alfa"}, {ID: "b", Name: "Bravo"}}
	matches := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 2, AwayScore: 1, Status: StatusFinished, MVPPlayerID: "p2"},
	}
	events := []EventInput{
		{ID: "e1", Type: EventGoal, TeamID: "a", PlayerID: "p2"},
		{ID: "e2", Type: EventGoal, TeamID: "a", PlayerID: "p2"},
		{ID: "e3", Type: EventYellow, TeamID: "b", PlayerID: "p3"},
	}

	stats := ComputePlayerStats(players, teams, matches, events)
	require.Len(t, stats, 3)

	require.Equal(t, "Ana", stats[0].FullName)
	require.Equal(t, 1, stats[0].MatchesPlayed)
	require.Equal(t, 0, stats[0].Goals)
	require.True(t, stats[0].IsGoalkeeper)

	require.Equal(t, "Beto", stats[1].FullName)
	require.Equal(t, 2, stats[1].Goals)
	require.Equal(t, 1, stats[1].MVPs)

	require.Equal(t, "Caro", stats[2].FullName)
	require.Equal(t, 1, stats[2].YellowCards)
	require.True(t, stats[2].IsCaptain)
}
