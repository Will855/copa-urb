package news

import (
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Service orquesta los casos de uso de noticias.
//
// Recibe sus colaboradores por interfaz: el repositorio (puerto local),
// el reloj autoritativo y el publicador de eventos. Asi el caso de uso es
// testeable sin base de datos ni bus.
type Service struct {
	repo      Repository
	clock     clock.Clock
	publisher ports.EventPublisher
}

// NewService crea el caso de uso de noticias.
func NewService(repo Repository, clk clock.Clock, publisher ports.EventPublisher) *Service {
	return &Service{repo: repo, clock: clk, publisher: publisher}
}
