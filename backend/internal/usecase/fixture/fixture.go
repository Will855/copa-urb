package fixture

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Service orquesta los casos de uso del calendario de partidos.
//
// No depende de ningun adaptador: habla con la interfaz Repository y con
// las abstracciones compartidas (reloj, transacciones, bus de eventos).
type Service struct {
	repo      Repository
	txManager ports.TxManager
	clk       clock.Clock
	publisher events.Publisher
}

// Deps son las dependencias del caso de uso.
type Deps struct {
	Repository Repository
	TxManager  ports.TxManager
	Clock      clock.Clock
	Publisher  events.Publisher
}

// NewService crea el servicio de calendario.
func NewService(deps Deps) *Service {
	return &Service{
		repo:      deps.Repository,
		txManager: deps.TxManager,
		clk:       deps.Clock,
		publisher: deps.Publisher,
	}
}

// now devuelve el instante actual en UTC a traves del reloj inyectado.
func (s *Service) now() time.Time { return s.clk.NowUTC() }

// publish emite un evento en el bus, si hay bus configurado.
func (s *Service) publish(ev events.Event) {
	if s.publisher == nil {
		return
	}
	s.publisher.Publish(ev)
}

// matchEvent construye el sobre de evento de un partido.
func (s *Service) matchEvent(evType events.Type, m domain.Match, payload map[string]any) events.Event {
	return events.Event{
		Type:         evType,
		Topic:        events.TopicMatch,
		TournamentID: m.TournamentID,
		MatchID:      m.ID,
		Payload:      payload,
		StateVersion: m.StateVersion,
		OccurredAt:   s.now(),
	}
}
