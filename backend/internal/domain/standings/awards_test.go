package standings

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComputeAwardsPichichi(t *testing.T) {
	stats := []PlayerStats{
		{PlayerID: "p1", FullName: "Ana", TeamID: "a", TeamName: "Alfa", Goals: 3},
		{PlayerID: "p2", FullName: "Beto", TeamID: "b", TeamName: "Bravo", Goals: 7},
		{PlayerID: "p3", FullName: "Caro", TeamID: "c", TeamName: "Charlie", Goals: 0},
	}

	awards := ComputeAwards(stats, 5)
	require.NotEmpty(t, awards)

	pichichi := awardsByType(awards, AwardPichichi)
	require.Len(t, pichichi, 2)
	require.Equal(t, "Beto", pichichi[0].PlayerName)
	require.Equal(t, 7, pichichi[0].Value)
	require.Equal(t, 1, pichichi[0].Rank)
	require.Equal(t, "Ana", pichichi[1].PlayerName)
}

func TestComputeAwardsVallaMenosVencida(t *testing.T) {
	stats := []PlayerStats{
		// 4 goles en 2 partidos = 2.00 por partido.
		{PlayerID: "g1", FullName: "Ramo", TeamID: "a", TeamName: "Alfa", IsGoalkeeper: true, MatchesPlayed: 2, GoalsConceded: 4},
		// 3 goles en 3 partidos = 1.00 por partido: mejor valla.
		{PlayerID: "g2", FullName: "Zurdo", TeamID: "b", TeamName: "Bravo", IsGoalkeeper: true, MatchesPlayed: 3, GoalsConceded: 3},
		// Sin partidos disputados: no es candidato.
		{PlayerID: "g3", FullName: "Vela", TeamID: "c", TeamName: "Charlie", IsGoalkeeper: true, MatchesPlayed: 0, GoalsConceded: 0},
		// No es arquero.
		{PlayerID: "p1", FullName: "Nico", TeamID: "a", TeamName: "Alfa", MatchesPlayed: 5, GoalsConceded: 1},
	}

	awards := ComputeAwards(stats, 5)
	valla := awardsByType(awards, AwardVallaMenosVencida)
	require.Len(t, valla, 2)
	require.Equal(t, "Zurdo", valla[0].PlayerName)
	require.Equal(t, 3, valla[0].Value)
	require.Equal(t, "Ramo", valla[1].PlayerName)
}

func TestComputeAwardsMVP(t *testing.T) {
	stats := []PlayerStats{
		{PlayerID: "p1", FullName: "Ana", TeamID: "a", TeamName: "Alfa", MVPs: 2},
		{PlayerID: "p2", FullName: "Beto", TeamID: "b", TeamName: "Bravo", MVPs: 5},
		{PlayerID: "p3", FullName: "Caro", TeamID: "c", TeamName: "Charlie", MVPs: 0},
	}

	awards := ComputeAwards(stats, 5)
	mvp := awardsByType(awards, AwardMVPTorneo)
	require.Len(t, mvp, 2)
	require.Equal(t, "Beto", mvp[0].PlayerName)
	require.Equal(t, 5, mvp[0].Value)
	require.Equal(t, "Ana", mvp[1].PlayerName)
}

func TestComputeAwardsRespetaElLimite(t *testing.T) {
	stats := []PlayerStats{
		{PlayerID: "p1", FullName: "Ana", Goals: 3},
		{PlayerID: "p2", FullName: "Beto", Goals: 2},
		{PlayerID: "p3", FullName: "Caro", Goals: 1},
	}

	awards := ComputeAwards(stats, 2)
	require.Len(t, awardsByType(awards, AwardPichichi), 2)
}

// awardsByType filtra los premios de una categoria.
func awardsByType(awards []Award, awardType string) []Award {
	out := []Award{}
	for _, a := range awards {
		if a.Type == awardType {
			out = append(out, a)
		}
	}
	return out
}
