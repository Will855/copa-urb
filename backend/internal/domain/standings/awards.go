package standings

import (
	"fmt"
	"sort"
)

// DefaultAwardsLimit es cuantos premios se listan por categoria.
const DefaultAwardsLimit = 5

// ComputeAwards construye el cuadro de honor del torneo.
//
// Categorias:
//   - PICHICHI: mas goles.
//   - VALLA_MENOS_VENCIDA: arqueros con partidos, ordenados por
//     goles encajados / partidos jugados (ASC).
//   - MVP_TORNEO: mas premios MVP.
//
// Los empates se resuelven por nombre de jugador (alfabetico) para que el
// cuadro sea determinista.
func ComputeAwards(stats []PlayerStats, limit int) []Award {
	if limit <= 0 {
		limit = DefaultAwardsLimit
	}

	awards := []Award{}
	awards = append(awards, pichichi(stats, limit)...)
	awards = append(awards, vallaMenosVencida(stats, limit)...)
	awards = append(awards, mvpTorneo(stats, limit)...)
	return awards
}

// pichichi lista los maximos goleadores del torneo.
func pichichi(stats []PlayerStats, limit int) []Award {
	candidates := make([]PlayerStats, 0, len(stats))
	for _, s := range stats {
		if s.Goals > 0 {
			candidates = append(candidates, s)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Goals != candidates[j].Goals {
			return candidates[i].Goals > candidates[j].Goals
		}
		return candidates[i].FullName < candidates[j].FullName
	})

	out := []Award{}
	for i, s := range candidates {
		if i >= limit {
			break
		}
		out = append(out, Award{
			Type:       AwardPichichi,
			Rank:       i + 1,
			PlayerID:   s.PlayerID,
			PlayerName: s.FullName,
			TeamID:     s.TeamID,
			TeamName:   s.TeamName,
			Value:      s.Goals,
			Detail:     fmt.Sprintf("%d goles", s.Goals),
		})
	}
	return out
}

// vallaMenosVencida lista a los arqueros menos goleados, medido por la
// media de goles encajados por partido.
func vallaMenosVencida(stats []PlayerStats, limit int) []Award {
	candidates := make([]PlayerStats, 0, len(stats))
	for _, s := range stats {
		if s.IsGoalkeeper && s.MatchesPlayed > 0 {
			candidates = append(candidates, s)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		ri := concededRatio(candidates[i])
		rj := concededRatio(candidates[j])
		if ri != rj {
			return ri < rj
		}
		if candidates[i].GoalsConceded != candidates[j].GoalsConceded {
			return candidates[i].GoalsConceded < candidates[j].GoalsConceded
		}
		return candidates[i].FullName < candidates[j].FullName
	})

	out := []Award{}
	for i, s := range candidates {
		if i >= limit {
			break
		}
		out = append(out, Award{
			Type:       AwardVallaMenosVencida,
			Rank:       i + 1,
			PlayerID:   s.PlayerID,
			PlayerName: s.FullName,
			TeamID:     s.TeamID,
			TeamName:   s.TeamName,
			Value:      s.GoalsConceded,
			Detail:     fmt.Sprintf("%.2f goles por partido", concededRatio(s)),
		})
	}
	return out
}

// mvpTorneo lista a los jugadores con mas premios MVP.
func mvpTorneo(stats []PlayerStats, limit int) []Award {
	candidates := make([]PlayerStats, 0, len(stats))
	for _, s := range stats {
		if s.MVPs > 0 {
			candidates = append(candidates, s)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].MVPs != candidates[j].MVPs {
			return candidates[i].MVPs > candidates[j].MVPs
		}
		return candidates[i].FullName < candidates[j].FullName
	})

	out := []Award{}
	for i, s := range candidates {
		if i >= limit {
			break
		}
		out = append(out, Award{
			Type:       AwardMVPTorneo,
			Rank:       i + 1,
			PlayerID:   s.PlayerID,
			PlayerName: s.FullName,
			TeamID:     s.TeamID,
			TeamName:   s.TeamName,
			Value:      s.MVPs,
			Detail:     fmt.Sprintf("%d premios MVP", s.MVPs),
		})
	}
	return out
}

// concededRatio es la media de goles encajados por partido.
func concededRatio(s PlayerStats) float64 {
	if s.MatchesPlayed <= 0 {
		return 0
	}
	return float64(s.GoalsConceded) / float64(s.MatchesPlayed)
}
