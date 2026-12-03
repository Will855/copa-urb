package auth

import (
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Los errores de dominio se construyen por funcion (no como variables) para
// que cada llamada reciba su propia instancia: WithDetails muta el error y
// un singleton compartido filtraria details entre peticiones.

// ErrInvalidCredentials es la respuesta generica ante credenciales
// ausentes, mal formadas o incorrectas. No revela si el email existe.
func ErrInvalidCredentials() *contract.AppError {
	return contract.Unauthorized("credenciales invalidas")
}

// ErrUserInactive indica que la cuenta existe pero esta deshabilitada.
func ErrUserInactive() *contract.AppError {
	return contract.Forbidden("el usuario esta inactivo")
}

// ErrTokenExpired indica que el token presentado ya no es valido por
// antiguedad (access JWT expirado o refresh token vencido).
func ErrTokenExpired() *contract.AppError {
	return contract.Unauthorized("el token ha expirado")
}

// ErrTokenInvalid indica que el token no supero la validacion de formato
// o firma.
func ErrTokenInvalid() *contract.AppError {
	return contract.Unauthorized("el token no es valido")
}

// ErrTokenRevoked indica que el refresh token ya fue usado o revocado.
func ErrTokenRevoked() *contract.AppError {
	return contract.Unauthorized("el token ha sido revocado")
}

// ErrTeamNotFound indica que no existe un equipo con ese codigo de acceso
// o token de invitacion.
func ErrTeamNotFound() *contract.AppError {
	return contract.NotFound("el equipo no existe")
}
