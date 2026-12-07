package standings

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/standings"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// GetPlayerEvents devuelve el reporte de un jugador: sus eventos de mesa y
// sus MVP, agrupados por partido.
//
// El jugador debe pertenecer al torneo del slug: la consulta se acota por
// tournament_id, de modo que un jugador de otro torneo no se puede leer por
// accidente.
func (s *Service) GetPlayerEvents(ctx context.Context, slug, playerID string) (*PlayerEventsResult, error) {
	tournament, err := s.repo.TournamentBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	key := playerEventsCacheKey(tournament.ID, playerID)
	if result, ok := s.readPlayerEvents(ctx, key); ok {
		return result, nil
	}

	players, err := s.repo.Players(ctx, tournament.ID)
	if err != nil {
		return nil, err
	}
	if !hasPlayer(players, playerID) {
		return nil, contract.NotFound("jugador no encontrado en el torneo")
	}

	teams, err := s.repo.Teams(ctx, tournament.ID)
	if err != nil {
		return nil, err
	}
	matches, err := s.repo.Matches(ctx, tournament.ID)
	if err != nil {
		return nil, err
	}
	events, err := s.repo.PlayerEvents(ctx, tournament.ID, playerID)
	if err != nil {
		return nil, err
	}

	result := &PlayerEventsResult{
		PlayerID: playerID,
		Matches: standings.BuildPlayerReport(
			playerID,
			toDomainTeams(teams),
			toDomainMatches(matches),
			toDomainPlayerEvents(events),
		),
	}

	s.writePlayerEvents(ctx, key, result)
	return result, nil
}

// hasPlayer indica si el jugador integra la plantilla del torneo.
func hasPlayer(players []Player, playerID string) bool {
	for _, p := range players {
		if p.ID == playerID {
			return true
		}
	}
	return false
}
