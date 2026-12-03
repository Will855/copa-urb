// Package auth orquesta los casos de uso de autenticacion y RBAC.
//
// Depende solo de interfaces propias (patron "consumer owns the interface")
// y de shared/ports: nunca conoce Postgres ni HTTP.
package auth

import (
	"context"
	"time"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
)

// Repository es el puerto de persistencia que el modulo necesita.
//
// Vive en el consumidor (el nucleo) y lo implementa el adaptador de
// Postgres: asi el nucleo no depende del detalle de SQL.
type Repository interface {
	// FindUserByEmail busca un usuario de staff por correo.
	// Devuelve contract.NotFound si no existe.
	FindUserByEmail(ctx context.Context, email string) (domainauth.User, error)

	// FindUserByID busca un usuario de staff por su identificador.
	// Devuelve contract.NotFound si no existe.
	FindUserByID(ctx context.Context, id string) (domainauth.User, error)

	// CreateRefreshToken persiste un refresh token (solo su hash SHA-256).
	CreateRefreshToken(ctx context.Context, token domainauth.RefreshToken) error

	// FindRefreshTokenByHash busca un refresh token por su hash.
	// Devuelve contract.NotFound si no existe.
	FindRefreshTokenByHash(ctx context.Context, tokenHash string) (domainauth.RefreshToken, error)

	// RevokeRefreshToken marca el token como revocado en el instante dado.
	RevokeRefreshToken(ctx context.Context, tokenHash string, revokedAt time.Time) error

	// FindTeamByAccessCode busca el equipo por su codigo de acceso.
	// Devuelve contract.NotFound si no existe.
	FindTeamByAccessCode(ctx context.Context, accessCode string) (domainauth.CaptainCredential, error)

	// FindTeamByInvitationToken busca el equipo por el token de invitacion
	// con el que se registro.
	// Devuelve contract.NotFound si no existe.
	FindTeamByInvitationToken(ctx context.Context, token string) (domainauth.CaptainCredential, error)
}
