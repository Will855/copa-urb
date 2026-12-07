package fixture

import (
	"context"
	"fmt"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// ListMatches devuelve el calendario de partidos de un torneo.
//
// Se puede filtrar por estado (SCHEDULED, LIVE, FINISHED) y por ventana de
// fechas. El filtro de estado se valida contra la maquina de estados.
func (s *Service) ListMatches(ctx context.Context, q MatchQuery) ([]domain.Match, error) {
	if q.TournamentID == "" {
		return nil, contractValidation("tournamentId es obligatorio", "tournamentId")
	}
	if q.Status != "" {
		st := domain.Status(q.Status)
		if !st.Valid() {
			return nil, contractValidation("estado de partido no valido", "status")
		}
		q.Status = string(st)
	}

	matches, err := s.repo.ListMatches(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("fixture: no se pudo listar el calendario: %w", err)
	}
	return matches, nil
}

// GetMatchDetail devuelve el partido con su linea de tiempo de eventos.
//
// Es la lectura que consume el endpoint publico de detalle de acta; otro
// modulo implementa ese endpoint usando la interfaz DetailProvider.
func (s *Service) GetMatchDetail(ctx context.Context, matchID string) (domain.MatchDetail, error) {
	if matchID == "" {
		return domain.MatchDetail{}, contractValidation("matchId es obligatorio", "matchId")
	}

	m, err := s.repo.GetMatch(ctx, matchID)
	if err != nil {
		return domain.MatchDetail{}, err
	}

	evs, err := s.repo.ListMatchEvents(ctx, matchID)
	if err != nil {
		return domain.MatchDetail{}, fmt.Errorf("fixture: no se pudieron listar los eventos: %w", err)
	}
	if evs == nil {
		evs = []domain.MatchEvent{}
	}

	return domain.MatchDetail{Match: m, Events: evs}, nil
}

// GetMatchDetailForTournament devuelve el detalle de un partido exigiendo
// que pertenezca al torneo indicado.
//
// Es la lectura que consume el endpoint publico
// GET /tournaments/:slug/matches/:matchId: el modulo publico resuelve el
// slug a tournament_id y llama a esta operacion, de modo que un partido de
// otro torneo no se puede leer por accidente.
func (s *Service) GetMatchDetailForTournament(ctx context.Context, tournamentID, matchID string) (domain.MatchDetail, error) {
	if tournamentID == "" {
		return domain.MatchDetail{}, contractValidation("tournamentId es obligatorio", "tournamentId")
	}

	detail, err := s.GetMatchDetail(ctx, matchID)
	if err != nil {
		return domain.MatchDetail{}, err
	}
	if detail.Match.TournamentID != tournamentID {
		return domain.MatchDetail{}, contract.NotFound("partido no encontrado")
	}
	return detail, nil
}
