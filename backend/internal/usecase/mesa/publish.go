package mesa

import (
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// publication es un evento de dominio pendiente de publicar por el bus.
//
// Las publicaciones se hacen DESPUES del commit: nunca se anuncia un cambio
// que luego pueda revertirse por un fallo de la transaccion.
type publication struct {
	Type    events.Type
	Payload map[string]any
}

// publish entrega al bus los eventos del comando aplicado.
func (s *Service) publish(res *CommandResult) {
	if res == nil || s.publisher == nil || len(res.Publications) == 0 {
		return
	}
	for _, p := range res.Publications {
		s.publisher.Publish(events.Event{
			Type:         p.Type,
			Topic:        events.TopicMatch,
			TournamentID: res.Match.TournamentID,
			MatchID:      res.Match.ID,
			Payload:      p.Payload,
			StateVersion: res.StateVersion,
			OccurredAt:   s.now(),
		})
	}
}

// clockPublication construye la publicacion de sincronizacion del reloj.
func (s *Service) clockPublication(m *match.Match, now time.Time) publication {
	return publication{
		Type:    events.TypeMatchClockSync,
		Payload: clockPayload(m, now),
	}
}

// clockPayload es el estado del reloj que viaja al WS.
func clockPayload(m *match.Match, now time.Time) map[string]any {
	return map[string]any{
		"period":        m.Clock.Period,
		"isRunning":     m.Clock.IsRunning,
		"startedAtUtc":  m.Clock.StartedAtUTC,
		"accumulatedMs": m.Clock.AccumulatedMS,
		"elapsedMs":     m.Clock.ElapsedMS(now),
		"serverNowUtc":  now.UTC(),
	}
}

// eventPublication construye la publicacion de un evento de acta.
func (s *Service) eventPublication(m *match.Match, ev *match.MatchEvent) publication {
	payload := map[string]any{
		"eventType":         string(ev.Type),
		"teamId":            ev.TeamID,
		"playerId":          ev.PlayerID,
		"period":            ev.Period,
		"matchMinute":       ev.MatchMinute,
		"elapsedMsInPeriod": ev.ElapsedMSInPeriod,
	}
	for k, v := range ev.Metadata {
		payload[k] = v
	}
	return publication{
		Type:    events.TypeMatchEventAdded,
		Payload: payload,
	}
}
