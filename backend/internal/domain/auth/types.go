// Package auth contiene las entidades puras del modulo de autenticacion.
//
// El dominio no conoce Postgres, HTTP ni JWT: solo modela usuarios de
// staff, refresh tokens persistidos y las credenciales de capitan.
package auth

import (
	"time"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// User es una identidad de staff (ADMIN o REFEREE) con acceso por email
// y contrasena. Los capitanes NO son usuarios: viven en teams.
type User struct {
	ID           string
	Email        string
	FullName     string
	PasswordHash string
	Role         contract.Role
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RefreshToken es la persistencia de un refresh token opaco.
//
// Solo se guarda el hash SHA-256 del token: el valor en claro nunca llega
// a la base de datos, de modo que una fuga de la BD no permite reutilizar
// sesiones.
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

// CaptainCredential es el par de credenciales de un capitan: un codigo de
// acceso de equipo (o un token de invitacion) mas su PIN de la longitud
// configurada (6 digitos por defecto).
type CaptainCredential struct {
	TeamID         string
	TournamentID   string
	TeamName       string
	AccessCode     string
	CaptainPINHash string
}
