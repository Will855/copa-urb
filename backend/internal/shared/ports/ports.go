// Package ports define las interfaces de infraestructura que el nucleo de
// dominio consume (arquitectura hexagonal: los puertos viven hacia adentro).
//
// Estas interfaces son implementadas por los adaptadores (postgres, redis,
// ws). El nucleo nunca importa adaptadores: solo puertos.
package ports

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// TxManager ejecuta una funcion dentro de una transaccion ACID.
//
// Es el unico mecanismo por el cual el nucleo puede garantizar atomicidad
// (canje de invitacion, comandos de mesa, undo de eventos).
type TxManager interface {
	// WithinTx ejecuta fn dentro de una transaccion. Si fn devuelve error,
	// se hace rollback; si retorna nil, se hace commit.
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// TokenService emite y valida tokens de sesion.
type TokenService interface {
	// IssueAccessToken emite un access token JWT para el principal dado.
	IssueAccessToken(ctx context.Context, p contract.Principal) (string, error)
	// VerifyAccessToken valida un access token y devuelve su principal.
	VerifyAccessToken(ctx context.Context, token string) (contract.Principal, error)
	// IssueRefreshToken emite un refresh token opaco para un user_id.
	IssueRefreshToken(ctx context.Context, userID string) (string, error)
	// ConsumeRefreshToken valida y revoca un refresh token, devolviendo su user_id.
	ConsumeRefreshToken(ctx context.Context, token string) (string, error)
}

// PasswordHasher hashea y verifica credenciales.
type PasswordHasher interface {
	// Hash produce un hash argon2id del valor dado.
	Hash(value string) (string, error)
	// Verify compara un valor contra su hash argon2id.
	Verify(hash, value string) bool
}

// CacheAlmacena valores con TTL corto (standings, home).
type Cache interface {
	// Get devuelve el valor cacheado, o un error si no existe.
	Get(ctx context.Context, key string) ([]byte, error)
	// Set guarda un valor con la duracion indicada.
	Set(ctx context.Context, key string, value []byte, ttlSeconds int) error
	// Delete invalida una clave.
	Delete(ctx context.Context, key string) error
	// DeletePrefix invalida todas las claves con el prefijo dado.
	DeletePrefix(ctx context.Context, prefix string) error
}

// RateLimiter aplica limites de peticiones por clave.
type RateLimiter interface {
	// Allow registra un intento y reporta si esta permitido.
	Allow(ctx context.Context, key string, limit int, windowSeconds int) (bool, error)
}

// EventPublisher publica eventos de dominio (implementado por el bus/WS).
type EventPublisher interface {
	Publish(ev events.Event)
}
