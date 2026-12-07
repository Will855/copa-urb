package auth

import (
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Claims es el payload canonico del access token JWT.
//
// Se declara en el dominio (sin dependencias de librerias JWT) para que las
// reglas de emision -que roles existen, que campos exige cada rol- sean
// testeables sin infraestructura.
type Claims struct {
	Subject      string        `json:"sub"`
	Role         contract.Role `json:"role"`
	TournamentID string        `json:"tournament_id,omitempty"`
	TeamID       string        `json:"team_id,omitempty"`
	ExpiresAt    int64         `json:"exp"`
	IssuedAt     int64         `json:"iat"`
	JTI          string        `json:"jti"`
}

// Validate comprueba la coherencia interna de los claims.
//
// Reglas:
//   - el rol debe ser un rol conocido del sistema;
//   - PUBLIC no puede tener session propia (es acceso anonimo de solo
//     lectura, no se emite token para el);
//   - un CAPTAIN va estrictamente atado a su team_id y tournament_id, para
//     que no pueda operar fuera de su equipo. El capitan no tiene usuario
//     en la tabla `users`, asi que su identidad es el propio team_id y el
//     claim `sub` va vacio;
//   - el resto de roles (ADMIN, REFEREE) exigen `sub` con el id del
//     usuario de staff.
func (c Claims) Validate() error {
	if !c.Role.Valid() {
		return ErrTokenInvalid()
	}
	if c.Role == contract.RolePublic {
		return ErrTokenInvalid()
	}
	if c.Role == contract.RoleCaptain {
		if c.TeamID == "" || c.TournamentID == "" {
			return ErrTokenInvalid()
		}
		return nil
	}
	if c.Subject == "" {
		return ErrTokenInvalid()
	}
	return nil
}

// IsExpired indica si el token ya supero su ventana de validez en el
// instante dado (unix seconds).
func (c Claims) IsExpired(nowUnix int64) bool {
	return c.ExpiresAt <= nowUnix
}

// Principal convierte los claims en el principal de autorizacion.
func (c Claims) Principal() contract.Principal {
	return contract.Principal{
		UserID:       c.Subject,
		Role:         c.Role,
		TournamentID: c.TournamentID,
		TeamID:       c.TeamID,
	}
}
