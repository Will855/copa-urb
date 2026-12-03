package standings

import "sort"

// BuildTable calcula la tabla de posiciones del torneo.
//
// Solo cuentan los partidos LIVE y FINISHED, y los eventos anulados
// (voided_at_utc != nil) se excluyen del computo. El resultado es
// determinista: ante datos identicos devuelve siempre las mismas filas en el
// mismo orden.
func BuildTable(t TournamentInput, teams []TeamInput, matches []MatchInput, events []EventInput) ([]StandingRow, error) {
	played := PlayedMatches(matches)
	stats := ComputeTeamStats(teams, played, events)

	rows := make([]StandingRow, 0, len(teams))
	for _, tm := range teams {
		rows = append(rows, StandingRow{
			TeamID:   tm.ID,
			TeamName: tm.Name,
			Stats:    stats[tm.ID],
		})
	}

	if err := ValidateTiebreakers(t.Tiebreakers); err != nil {
		return nil, err
	}
	SortRows(rows, t.Tiebreakers, played)

	for i := range rows {
		rows[i].Position = i + 1
	}
	return rows, nil
}

// PlayedMatches filtra los partidos que generan PJ y resultado.
//
// Un partido SCHEDULED todavia no se ha disputado: contarlo falsearia la
// tabla y los criterios de desempate.
func PlayedMatches(matches []MatchInput) []MatchInput {
	out := make([]MatchInput, 0, len(matches))
	for _, m := range matches {
		if m.Status == StatusLive || m.Status == StatusFinished {
			out = append(out, m)
		}
	}
	return out
}

// ComputeTeamStats agrega PJ/PG/PE/PP/GF/GC/DG/PTS y los puntos de fair
// play de cada equipo.
//
// Los puntos de fair play se cuentan sobre los eventos NO anulados: un
// evento con voided_at_utc informado ya no computa.
func ComputeTeamStats(teams []TeamInput, played []MatchInput, events []EventInput) map[string]TeamStats {
	stats := make(map[string]TeamStats, len(teams))
	for _, tm := range teams {
		stats[tm.ID] = TeamStats{}
	}

	for _, m := range played {
		home, okHome := stats[m.HomeTeamID]
		away, okAway := stats[m.AwayTeamID]
		if !okHome || !okAway {
			// Partido con un equipo fuera del torneo: se ignora.
			continue
		}

		home.Played++
		away.Played++
		home.GoalsFor += m.HomeScore
		home.GoalsAgainst += m.AwayScore
		away.GoalsFor += m.AwayScore
		away.GoalsAgainst += m.HomeScore

		switch {
		case m.HomeScore > m.AwayScore:
			home.Won++
			home.Points += PointsWin
			away.Lost++
			away.Points += PointsLoss
		case m.HomeScore < m.AwayScore:
			away.Won++
			away.Points += PointsWin
			home.Lost++
			home.Points += PointsLoss
		default:
			home.Drawn++
			away.Drawn++
			home.Points += PointsDraw
			away.Points += PointsDraw
		}

		stats[m.HomeTeamID] = home
		stats[m.AwayTeamID] = away
	}

	for _, ev := range events {
		if ev.VoidedAtUTC != nil || ev.TeamID == "" {
			continue
		}
		st, ok := stats[ev.TeamID]
		if !ok {
			continue
		}
		switch ev.Type {
		case EventYellow:
			st.FairPlayPoints += FairPlayYellow
		case EventRed:
			st.FairPlayPoints += FairPlayRed
		}
		stats[ev.TeamID] = st
	}

	for id, st := range stats {
		st.GoalDiff = st.GoalsFor - st.GoalsAgainst
		stats[id] = st
	}
	return stats
}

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
