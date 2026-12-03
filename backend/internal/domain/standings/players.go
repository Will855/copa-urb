package standings

import "sort"

// ComputePlayerStats agrega las estadisticas individuales de cada jugador.
//
// Los goles y las tarjetas se cuentan desde los eventos no anulados; el MVP
// se cuenta desde los partidos con mvp_player_id informado.
func ComputePlayerStats(players []PlayerInput, teams []TeamInput, played []MatchInput, events []EventInput) []PlayerStats {
	teamNames := make(map[string]string, len(teams))
	for _, tm := range teams {
		teamNames[tm.ID] = tm.Name
	}

	matchesByTeam := map[string]int{}
	for _, m := range played {
		matchesByTeam[m.HomeTeamID]++
		matchesByTeam[m.AwayTeamID]++
	}

	goals := map[string]int{}
	yellows := map[string]int{}
	reds := map[string]int{}
	mvps := map[string]int{}

	for _, ev := range events {
		if ev.VoidedAtUTC != nil || ev.PlayerID == "" {
			continue
		}
		switch ev.Type {
		case EventGoal:
			goals[ev.PlayerID]++
		case EventYellow:
			yellows[ev.PlayerID]++
		case EventRed:
			reds[ev.PlayerID]++
		}
	}

	for _, m := range played {
		if m.MVPPlayerID != "" {
			mvps[m.MVPPlayerID]++
		}
	}

	out := make([]PlayerStats, 0, len(players))
	for _, p := range players {
		out = append(out, PlayerStats{
			PlayerID:      p.ID,
			FullName:      p.FullName,
			TeamID:        p.TeamID,
			TeamName:      teamNames[p.TeamID],
			JerseyNumber:  p.JerseyNumber,
			MatchesPlayed: matchesByTeam[p.TeamID],
			Goals:         goals[p.ID],
			YellowCards:   yellows[p.ID],
			RedCards:      reds[p.ID],
			MVPs:          mvps[p.ID],
			IsGoalkeeper:  p.IsGoalkeeper,
			IsCaptain:     p.IsCaptain,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].FullName != out[j].FullName {
			return out[i].FullName < out[j].FullName
		}
		return out[i].PlayerID < out[j].PlayerID
	})
	return out
}
