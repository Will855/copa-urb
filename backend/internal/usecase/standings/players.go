package standings

import (
	"context"
	"strings"

	"github.com/copaurb/futsalpro/backend/internal/domain/standings"
)

// Limites del directorio oficial de jugadores.
const (
	DefaultPlayersLimit = 50
	MaxPlayersLimit     = 200
)

// PlayersQuery son los filtros del directorio de jugadores.
type PlayersQuery struct {
	// TeamID filtra por equipo (opcional).
	TeamID string
	// Q busca por nombre, sin distinguir mayusculas (opcional).
	Q string
	// Limit y Offset paginan el resultado.
	Limit  int
	Offset int
}

// GetPlayers devuelve el directorio oficial de jugadores con sus
// estadisticas, filtrable por equipo y por texto libre.
func (s *Service) GetPlayers(ctx context.Context, slug string, q PlayersQuery) (*PlayersResult, error) {
	tournament, err := s.repo.TournamentBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	limit := q.Limit
	if limit <= 0 {
		limit = DefaultPlayersLimit
	}
	if limit > MaxPlayersLimit {
		limit = MaxPlayersLimit
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}

	stats, err := s.playerStats(ctx, tournament)
	if err != nil {
		return nil, err
	}

	filtered := filterPlayers(stats, q)
	total := len(filtered)
	if offset > len(filtered) {
		offset = len(filtered)
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return &PlayersResult{
		Players: filtered[offset:end],
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

// playerStats calcula (y cachea) las estadisticas de todos los jugadores del
// torneo.
func (s *Service) playerStats(ctx context.Context, tournament Tournament) ([]standings.PlayerStats, error) {
	key := playersCacheKey(tournament.ID)
	if stats, ok := s.readPlayers(ctx, key); ok {
		return stats, nil
	}

	teams, matches, events, err := s.loadTournamentData(ctx, tournament.ID)
	if err != nil {
		return nil, err
	}
	players, err := s.repo.Players(ctx, tournament.ID)
	if err != nil {
		return nil, err
	}

	stats := standings.ComputePlayerStats(
		toDomainPlayers(players),
		toDomainTeams(teams),
		toDomainMatches(matches),
		toDomainEvents(events),
	)
	standings.ApplyGoalkeeperDefense(stats, standings.ComputeTeamStats(
		toDomainTeams(teams),
		standings.PlayedMatches(toDomainMatches(matches)),
		toDomainEvents(events),
	))
	standings.ApplySuspensions(stats, tournament.YellowCardsSuspension)

	s.writePlayers(ctx, key, stats)
	return stats, nil
}

// filterPlayers aplica los filtros de equipo y texto libre.
func filterPlayers(stats []standings.PlayerStats, q PlayersQuery) []standings.PlayerStats {
	needle := strings.ToLower(strings.TrimSpace(q.Q))
	teamID := strings.TrimSpace(q.TeamID)

	out := make([]standings.PlayerStats, 0, len(stats))
	for _, p := range stats {
		if teamID != "" && p.TeamID != teamID {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(p.FullName), needle) {
			continue
		}
		out = append(out, p)
	}
	return out
}
