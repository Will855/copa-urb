// Package mesa orquesta los comandos de la mesa tecnica: consola dual en vivo,
// reloj autoritativo, eventos de partido y sincronizacion offline.
//
// El paquete no importa adaptadores: depende de interfaces propias (puerto
// de persistencia) y del dominio de partido.
package mesa

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Service orquesta los comandos de la mesa tecnica.
type Service struct {
	repo      Repository
	rules     match.TournamentRulesProvider
	players   match.PlayerTeamLookup
	clock     clock.Clock
	publisher events.Publisher
	txm       ports.TxManager
}

// Deps son las dependencias del servicio de mesa.
//
// Reglas y lookup de jugadores los implementa el modulo `tournament`; aqui
// solo se declara la interfaz minima que este modulo necesita.
type Deps struct {
	Repository Repository
	Rules      match.TournamentRulesProvider
	Players    match.PlayerTeamLookup
	Clock      clock.Clock
	Publisher  events.Publisher
	TxManager  ports.TxManager
}

// New crea el servicio de mesa tecnica.
func New(deps Deps) *Service {
	svc := &Service{
		repo:      deps.Repository,
		rules:     deps.Rules,
		players:   deps.Players,
		clock:     deps.Clock,
		publisher: deps.Publisher,
		txm:       deps.TxManager,
	}
	if svc.clock == nil {
		svc.clock = clock.New()
	}
	return svc
}

// withinTx ejecuta fn dentro de una transaccion (si hay TxManager).
func (s *Service) withinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.txm == nil {
		return fn(ctx)
	}
	return s.txm.WithinTx(ctx, fn)
}

// now devuelve el instante actual en UTC segun el reloj inyectado.
//
// El dominio nunca llama time.Now(): el tiempo llega siempre por aqui.
func (s *Service) now() time.Time { return s.clock.NowUTC() }

// Now expone el instante actual del servidor para los adaptadores.
//
// Los clientes lo usan para calcular su desfase (clock skew) contra el reloj
// autoritativo del partido.
func (s *Service) Now() time.Time { return s.now() }

// userID devuelve el usuario autenticado (puede estar vacio).
func (s *Service) userID(ctx context.Context) string {
	p, ok := ports.PrincipalFrom(ctx)
	if !ok {
		return ""
	}
	return p.UserID
}

// rulesFor obtiene las reglas del torneo del partido.
//
// Nunca se queman reglas en codigo: si no hay proveedor configurado se usan
// las reglas por defecto de la migracion inicial.
func (s *Service) rulesFor(ctx context.Context, m *match.Match) (match.Rules, error) {
	if s.rules == nil {
		return match.DefaultRules(), nil
	}
	return s.rules.GetRules(ctx, m.TournamentID)
}
