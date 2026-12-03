package fixture

import (
	"context"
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
	// Repository es la persistencia del calendario (obligatorio).
	Repository Repository
	// TxManager delimita las operaciones atomicas (opcional: por defecto no
	// hay transaccion, util en tests y en lecturas).
	TxManager ports.TxManager
	// Clock es el reloj autoritativo (por defecto el reloj del sistema).
	Clock clock.Clock
	// Publisher es el bus de eventos (opcional).
	Publisher events.Publisher
}

// NewService crea el servicio de calendario.
func NewService(deps Deps) *Service {
	svc := &Service{
		repo:      deps.Repository,
		txManager: deps.TxManager,
		clk:       deps.Clock,
		publisher: deps.Publisher,
	}
	if svc.txManager == nil {
		svc.txManager = noopTxManager{}
	}
	if svc.clk == nil {
		svc.clk = clock.New()
	}
	return svc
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

// noopTxManager ejecuta el cuerpo directamente, sin transaccion.
//
// Se usa solo cuando el caso de uso se monta sin gestor de transacciones
// (tests). En produccion siempre se inyecta el TxManager de Postgres.
type noopTxManager struct{}

func (noopTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
