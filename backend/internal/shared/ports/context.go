package ports

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

type principalKey struct{}

type identityKey struct{}

// WithPrincipal guarda el principal autenticado en el contexto.
func WithPrincipal(ctx context.Context, p contract.Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom extrae el principal autenticado del contexto.
// El segundo retorno es false si no hay principal.
func PrincipalFrom(ctx context.Context) (contract.Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(contract.Principal)
	return p, ok
}

// MustPrincipal extrae el principal o aborta con error de autorizacion.
// Usar solo en handlers protegidos por el middleware de autenticacion.
func MustPrincipal(ctx context.Context) (contract.Principal, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return contract.Principal{}, contract.Unauthorized("se requiere autenticacion")
	}
	return p, nil
}

// WithIdentity guarda la identidad de operador de mesa en el contexto.
func WithIdentity(ctx context.Context, id contract.Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}

// IdentityFrom extrae la identidad de operador del contexto.
func IdentityFrom(ctx context.Context) (contract.Identity, bool) {
	id, ok := ctx.Value(identityKey{}).(contract.Identity)
	return id, ok
}
