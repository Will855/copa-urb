package auth

import (
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Service orquesta los casos de uso de autenticacion.
//
// Se inyecta en los adaptadores HTTP. No depende de Postgres ni del
// framework HTTP: solo de las interfaces que define este paquete.
//
// Embebe el TokenService, de modo que el servicio cumple el puerto
// ports.TokenService completo (el middleware de autenticacion lo consume).
type Service struct {
	*TokenService

	repo   Repository
	hasher ports.PasswordHasher
	txm    ports.TxManager
	clock  clock.Clock
}

// NewService construye el servicio de autenticacion.
func NewService(
	repo Repository,
	hasher ports.PasswordHasher,
	tokens *TokenService,
	txm ports.TxManager,
	clk clock.Clock,
) *Service {
	return &Service{
		TokenService: tokens,
		repo:         repo,
		hasher:       hasher,
		txm:          txm,
		clock:        clk,
	}
}

// compile-time check: el servicio completo cumple el puerto de tokens.
var _ ports.TokenService = (*Service)(nil)
