package auth

import (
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
	// pinLength es la longitud exacta que debe tener el PIN del capitan
	// (CAPTAIN_PIN_LENGTH, 6 por defecto).
	pinLength int
}

// NewService construye el servicio de autenticacion.
//
// txm puede ser nil en los tests: en ese caso la renovacion de sesion no
// se ejecuta dentro de una transaccion.
//
// pinLength es la longitud exigida al PIN del capitan: la fija la
// configuracion para que el PIN no tenga una regla distinta en cada capa.
func NewService(
	repo Repository,
	hasher ports.PasswordHasher,
	tokens *TokenService,
	txm ports.TxManager,
	pinLength int,
) *Service {
	return &Service{
		TokenService: tokens,
		repo:         repo,
		hasher:       hasher,
		txm:          txm,
		pinLength:    pinLength,
	}
}

// compile-time check: el servicio completo cumple el puerto de tokens.
var _ ports.TokenService = (*Service)(nil)
