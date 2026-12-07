package standings

import "github.com/copaurb/futsalpro/backend/internal/domain/standings"

// toDomainTournament proyecta la configuracion del torneo al motor puro.
func toDomainTournament(t Tournament) standings.TournamentInput {
	return standings.TournamentInput{
		ID:                    t.ID,
		Slug:                  t.Slug,
		Name:                  t.Name,
		Tiebreakers:           t.Tiebreakers,
		YellowCardsSuspension: t.YellowCardsSuspension,
	}
}

// toDomainTeams proyecta los equipos al motor puro.
func toDomainTeams(teams []Team) []standings.TeamInput {
	out := make([]standings.TeamInput, 0, len(teams))
	for _, tm := range teams {
		out = append(out, standings.TeamInput{ID: tm.ID, Name: tm.Name})
	}
	return out
}

// toDomainMatches proyecta los partidos al motor puro.
func toDomainMatches(matches []Match) []standings.MatchInput {
	out := make([]standings.MatchInput, 0, len(matches))
	for _, m := range matches {
		out = append(out, standings.MatchInput{
			ID:          m.ID,
			HomeTeamID:  m.HomeTeamID,
			AwayTeamID:  m.AwayTeamID,
			HomeScore:   m.HomeScore,
			AwayScore:   m.AwayScore,
			Status:      m.Status,
			ScheduledAt: m.ScheduledAt,
			MVPPlayerID: m.MVPPlayerID,
		})
	}
	return out
}

// toDomainEvents proyecta los eventos de mesa al motor puro.
func toDomainEvents(events []MatchEvent) []standings.EventInput {
	out := make([]standings.EventInput, 0, len(events))
	for _, e := range events {
		out = append(out, standings.EventInput{
			ID:          e.ID,
			MatchID:     e.MatchID,
			Type:        e.Type,
			TeamID:      e.TeamID,
			PlayerID:    e.PlayerID,
			VoidedAtUTC: e.VoidedAtUTC,
		})
	}
	return out
}

// toDomainPlayers proyecta la plantilla al motor puro.
func toDomainPlayers(players []Player) []standings.PlayerInput {
	out := make([]standings.PlayerInput, 0, len(players))
	for _, p := range players {
		out = append(out, standings.PlayerInput{
			ID:           p.ID,
			TeamID:       p.TeamID,
			FullName:     p.FullName,
			JerseyNumber: p.JerseyNumber,
			IsGoalkeeper: p.IsGoalkeeper,
			IsCaptain:    p.IsCaptain,
		})
	}
	return out
}

// toDomainPlayerEvents proyecta los eventos de un jugador al motor puro.
func toDomainPlayerEvents(events []PlayerEvent) []standings.PlayerEvent {
	out := make([]standings.PlayerEvent, 0, len(events))
	for _, e := range events {
		out = append(out, standings.PlayerEvent{
			ID:                e.ID,
			MatchID:           e.MatchID,
			PlayerID:          e.PlayerID,
			Type:              e.Type,
			Period:            e.Period,
			MatchMinute:       e.MatchMinute,
			ElapsedMSInPeriod: e.ElapsedMSInPeriod,
			VoidedAtUTC:       e.VoidedAtUTC,
		})
	}
	return out
}
