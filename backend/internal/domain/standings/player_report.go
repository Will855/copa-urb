package standings

import "sort"

// BuildPlayerReport agrupa por partido lo que la mesa tecnica reporto de un
// jugador: sus eventos (incluidos los anulados) y si fue elegido MVP.
//
// Solo entran los partidos en los que hay algo que reportar. El resultado
// va del partido mas reciente al mas antiguo, que es el orden en que se
// lee una ficha de jugador.
func BuildPlayerReport(playerID string, teams []TeamInput, played []MatchInput, events []PlayerEvent) []PlayerMatchReport {
	out := make([]PlayerMatchReport, 0, len(played))
	if playerID == "" {
		return out
	}

	teamNames := make(map[string]string, len(teams))
	for _, tm := range teams {
		teamNames[tm.ID] = tm.Name
	}

	byMatch := make(map[string][]PlayerEvent, len(played))
	for _, ev := range events {
		if ev.PlayerID != playerID {
			continue
		}
		byMatch[ev.MatchID] = append(byMatch[ev.MatchID], ev)
	}

	for _, m := range played {
		matchEvents := byMatch[m.ID]
		isMVP := m.MVPPlayerID == playerID
		if len(matchEvents) == 0 && !isMVP {
			continue
		}
		if matchEvents == nil {
			matchEvents = []PlayerEvent{}
		}

		out = append(out, PlayerMatchReport{
			MatchID:      m.ID,
			ScheduledAt:  m.ScheduledAt,
			Status:       m.Status,
			HomeTeamID:   m.HomeTeamID,
			HomeTeamName: teamNames[m.HomeTeamID],
			AwayTeamID:   m.AwayTeamID,
			AwayTeamName: teamNames[m.AwayTeamID],
			HomeScore:    m.HomeScore,
			AwayScore:    m.AwayScore,
			IsMVP:        isMVP,
			Events:       matchEvents,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].ScheduledAt.After(out[j].ScheduledAt)
	})
	return out
}
