package standings

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// DefaultCacheTTL es el TTL por defecto de la cache de standings.
//
// Es corto a proposito (5-15s): la tabla cambia en cada gol y la invalidacion
// por evento es la via principal de frescura.
const DefaultCacheTTL = 10 * time.Second

// Deps son las dependencias del caso de uso.
type Deps struct {
	// Repository trae los datos crudos del torneo.
	Repository Repository
	// Cache es opcional: sin cache el servicio funciona igual.
	Cache ports.Cache
	// Publisher publica los eventos de invalidacion (opcional).
	Publisher ports.EventPublisher
	// Clock es el reloj autoritativo (opcional).
	Clock clock.Clock
	// CacheTTL override del TTL por defecto.
	CacheTTL time.Duration
}

// Service es el caso de uso de standings, jugadores y cuadro de honor.
type Service struct {
	repo      Repository
	cache     ports.Cache
	publisher ports.EventPublisher
	clock     clock.Clock
	cacheTTL  time.Duration
}

// NewService construye el caso de uso.
func NewService(d Deps) *Service {
	ttl := d.CacheTTL
	if ttl <= 0 {
		ttl = DefaultCacheTTL
	}
	clk := d.Clock
	if clk == nil {
		clk = clock.New()
	}
	return &Service{
		repo:      d.Repository,
		cache:     d.Cache,
		publisher: d.Publisher,
		clock:     clk,
		cacheTTL:  ttl,
	}
}

// cacheTTLSeconds es el TTL en segundos que espera ports.Cache.
func (s *Service) cacheTTLSeconds() int {
	return int(s.cacheTTL / time.Second)
}

// ctx es un alias interno para dejar claro que el contexto siempre viaja.
type ctxKey = context.Context
