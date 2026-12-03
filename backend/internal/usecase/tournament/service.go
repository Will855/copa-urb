package tournament

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Service orquesta los casos de uso del modulo tournament.
//
// No contiene reglas de juego: las lee del dominio, que a su vez las lee
// de la configuracion persistida.
type Service struct {
	repo      Repository
	roster    RosterCounter
	publisher ports.EventPublisher
	clock     clock.Clock
	ids       idgen.Generator
}

// Deps son las dependencias del Service.
type Deps struct {
	// Repo persiste los torneos.
	Repo Repository
	// Roster cuenta jugadores inscritos. Puede ser nil si el modulo de
	// roster todavia no esta disponible: entonces la comprobacion de
	// max_players se omite.
	Roster RosterCounter
	// Publisher publica los eventos de dominio (TOURNAMENT_UPDATED).
	Publisher ports.EventPublisher
	// Clock es el reloj autoritativo (nunca time.Now() en el nucleo).
	Clock clock.Clock
	// IDs genera identificadores de torneo.
	IDs idgen.Generator
}

// New crea el servicio del modulo.
func New(deps Deps) *Service {
	s := &Service{
		repo:      deps.Repo,
		roster:    deps.Roster,
		publisher: deps.Publisher,
		clock:     deps.Clock,
		ids:       deps.IDs,
	}
	if s.clock == nil {
		s.clock = clock.New()
	}
	if s.ids == nil {
		s.ids = idgen.New()
	}
	return s
}

// currentUserID devuelve el identificador del principal autenticado.
// Puede estar vacio: la columna created_by_user_id es nullable.
func currentUserID(ctx context.Context) string {
	p, ok := ports.PrincipalFrom(ctx)
	if !ok {
		return ""
	}
	return p.UserID
}
