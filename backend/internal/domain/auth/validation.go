package auth

import (
	"net/mail"
	"strings"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// ValidateEmail comprueba que el correo tenga formato utilizable.
//
// Se usa net/mail (no una regexp) para no aceptar formas que luego rompen
// el envio de correo ni la unicidad de la columna CITEXT.
func ValidateEmail(email string) *contract.AppError {
	e := strings.TrimSpace(email)
	if e == "" {
		return contract.Validation("el email es obligatorio", map[string]any{
			"email": "es obligatorio",
		})
	}
	if _, err := mail.ParseAddress(e); err != nil {
		return contract.Validation("el email no tiene un formato valido", map[string]any{
			"email": "formato invalido",
		})
	}
	return nil
}

// ValidatePassword comprueba que la contrasena no venga vacia.
//
// No se imponen reglas de complejidad: la longitud minima se decide por
// politica del torneo, no por el dominio de autenticacion.
func ValidatePassword(password string) *contract.AppError {
	if strings.TrimSpace(password) == "" {
		return contract.Validation("la contrasena es obligatoria", map[string]any{
			"password": "es obligatoria",
		})
	}
	return nil
}

// ValidateTeamCredential comprueba que se haya enviado un codigo de equipo
// o un token de invitacion (basta uno de los dos).
func ValidateTeamCredential(accessCode, invitationToken string) *contract.AppError {
	if strings.TrimSpace(accessCode) == "" && strings.TrimSpace(invitationToken) == "" {
		return contract.Validation("se requiere el codigo de equipo o el token de invitacion", map[string]any{
			"access_code": "obligatorio salvo que se envie invitation_token",
		})
	}
	return nil
}
