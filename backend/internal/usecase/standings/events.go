package standings

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// HandleEvent invalida la cache de standings cuando un evento puede haber
// cambiado la tabla (gol, tarjeta, anulacion, fin de partido).
//
// Ademas publica STANDINGS_INVALIDATED para que el WS notifique a los
// clientes conectados que la tabla cambio.
func (s *Service) HandleEvent(ev events.Event) {
	if ev.TournamentID == "" || !affectsStandings(ev.Type) {
		return
	}

	ctx := context.Background()
	if s.cache != nil {
		// La invalidacion es best-effort: el TTL corto cubre un fallo.
		_ = s.cache.DeletePrefix(ctx, CacheKeyPrefix+ev.TournamentID)
	}

	if ev.Type == events.TypeStandingsInvalidated || s.publisher == nil {
		return
	}

	s.publisher.Publish(events.Event{
		Type:         events.TypeStandingsInvalidated,
		Topic:        events.TopicStandings,
		TournamentID: ev.TournamentID,
		MatchID:      ev.MatchID,
		Payload:      map[string]any{"reason": string(ev.Type)},
		OccurredAt:   s.clock.NowUTC(),
	})
}

// Subscribe conecta el servicio al bus de eventos.
//
// Se suscribe a los partidos (que invalidan la cache) y al topic de
// standings (por si otro modulo invalida la tabla).
func (s *Service) Subscribe(bus *events.Bus) func() {
	cancelMatch := bus.Subscribe(events.TopicMatch, s.HandleEvent)
	cancelStandings := bus.Subscribe(events.TopicStandings, s.HandleEvent)
	return func() {
		cancelMatch()
		cancelStandings()
	}
}

// affectsStandings indica si un tipo de evento puede cambiar la tabla.
func affectsStandings(t events.Type) bool {
	switch t {
	case events.TypeMatchScoreUpdated,
		events.TypeMatchEventAdded,
		events.TypeMatchEventVoided,
		events.TypeMatchFinished,
		events.TypeMatchStarted,
		events.TypeStandingsInvalidated:
		return true
	default:
		return false
	}
}
