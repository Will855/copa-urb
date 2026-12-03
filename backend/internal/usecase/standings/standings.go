package standings

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/standings"
)

// GetStandings calcula la tabla de posiciones de un torneo.
//
// El resultado se cachea con TTL corto y se invalida cuando llega un evento
// de partido (gol, tarjeta, fin de partido) del mismo torneo.
func (s *Service) GetStandings(ctx context.Context, slug string) (*StandingsResult, error) {
	tournament, err := s.repo.TournamentBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	key := standingsCacheKey(tournament.ID)
	if rows, ok := s.readRows(ctx, key); ok {
		return &StandingsResult{
			TournamentID:   tournament.ID,
			TournamentName: tournament.Name,
			Slug:           tournament.Slug,
			Tiebreakers:    tournament.Tiebreakers,
			Rows:           rows,
		}, nil
	}

	teams, matches, events, err := s.loadTournamentData(ctx, tournament.ID)
	if err != nil {
		return nil, err
	}

	rows, err := standings.BuildTable(
		toDomainTournament(tournament),
		toDomainTeams(teams),
		toDomainMatches(matches),
		toDomainEvents(events),
	)
	if err != nil {
		return nil, err
	}

	s.writeRows(ctx, key, rows)

	return &StandingsResult{
		TournamentID:   tournament.ID,
		TournamentName: tournament.Name,
		Slug:           tournament.Slug,
		Tiebreakers:    tournament.Tiebreakers,
		Rows:           rows,
	}, nil
}

// loadTournamentData trae los datos crudos que necesita el motor.
//
// Son tres consultas inexpensiveas (equipos, partidos, eventos) en vez de un
// N+1: el calculo en memoria tarda menos de 1ms a esta escala.
func (s *Service) loadTournamentData(ctx context.Context, tournamentID string) ([]Team, []Match, []MatchEvent, error) {
	teams, err := s.repo.Teams(ctx, tournamentID)
	if err != nil {
		return nil, nil, nil, err
	}
	matches, err := s.repo.Matches(ctx, tournamentID)
	if err != nil {
		return nil, nil, nil, err
	}
	events, err := s.repo.MatchEvents(ctx, tournamentID)
	if err != nil {
		return nil, nil, nil, err
	}
	return teams, matches, events, nil
}
