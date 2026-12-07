package tournament

import (
	"context"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// publishUpdated publica TOURNAMENT_UPDATED cuando cambia la configuracion.
//
// Otros modulos (standings, home) se suscriben a este evento para invalidar
// sus caches y refrescar la configuracion que se publica por el WS.
//
// Si no hay publisher configurado (integracion parcial o tests) el evento
// se ignora: publicar nunca debe romper la operacion de negocio.
func (s *Service) publishUpdated(t *domain.Tournament) {
	if s.publisher == nil || t == nil {
		return
	}
	s.publisher.Publish(events.Event{
		Type:         events.TypeTournamentUpdated,
		Topic:        events.TopicTournament,
		TournamentID: t.ID,
		Payload: map[string]any{
			"id":         t.ID,
			"slug":       t.Slug,
			"name":       t.Name,
			"status":     string(t.Status),
			"updatedAt":  t.UpdatedAtUTC,
			"rules":      rulesPayload(t),
			"occurredAt": s.clock.NowUTC(),
		},
		OccurredAt: s.clock.NowUTC(),
	})
}

// rulesPayload expone la configuracion en el evento para que los consumidores
// no tengan que releer la base de datos.
func rulesPayload(t *domain.Tournament) map[string]any {
	return map[string]any{
		"maxTeams":                t.MaxTeams,
		"minPlayers":              t.MinPlayers,
		"maxPlayers":              t.MaxPlayers,
		"registrationDeadlineUtc": t.RegistrationDeadlineUTC,
		"halfDurationMinutes":     t.HalfDurationMinutes,
		"clockType":               string(t.ClockType),
		"timeoutsPerHalf":         t.TimeoutsPerHalf,
		"accumulatedFoulsLimit":   t.AccumulatedFoulsLimit,
		"yellowCardsSuspension":   t.YellowCardsSuspension,
		"redCardPenaltyMinutes":   t.RedCardPenaltyMinutes,
		"tiebreakers":             t.Tiebreakers,
	}
}

// publishStatus publica un cambio de estado del torneo.
//
// Se mantiene separado de publishUpdated porque un cambio de estado no
// implica cambio de reglas: el payload solo lleva el estado nuevo.
func (s *Service) publishStatus(t *domain.Tournament) {
	if s.publisher == nil || t == nil {
		return
	}
	s.publisher.Publish(events.Event{
		Type:         events.TypeTournamentUpdated,
		Topic:        events.TopicTournament,
		TournamentID: t.ID,
		Payload: map[string]any{
			"id":     t.ID,
			"slug":   t.Slug,
			"status": string(t.Status),
		},
		OccurredAt: s.clock.NowUTC(),
	})
}

// ChangeStatus cambia el estado del torneo validando la transicion.
//
// Se usa desde el panel de administracion (abrir, arrancar, terminar).
func (s *Service) ChangeStatus(ctx context.Context, id string, status domain.Status) (*domain.Tournament, error) {
	current, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.Status == status {
		return current, nil
	}
	if !domain.CanTransition(current.Status, status) {
		return nil, domain.ErrorTransicionInvalida(current.Status, status)
	}

	current.Status = status
	saved, err := s.repo.Update(ctx, current)
	if err != nil {
		return nil, err
	}
	s.publishStatus(saved)
	return saved, nil
}
