package roster

import (
	"errors"
	"fmt"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// ErrTokenCollision se usa cuando el token generado ya existe en la BD.
// El caso de uso de invitaciones lo reintenta con otro sufijo aleatorio.
var ErrTokenCollision = errors.New("roster: el token de invitacion ya existe")

// ErrAccessCodeCollision se usa cuando el codigo de acceso generado ya
// existe en el torneo. El canje lo reintenta con otro codigo.
var ErrAccessCodeCollision = errors.New("roster: el codigo de acceso ya existe")

// ErrNotFound marca que un recurso de roster (equipo, jugador, invitacion)
// no existe. El adaptador lo envuelve en un contract.NotFound.
var ErrNotFound = errors.New("roster: recurso no encontrado")

// ErrInvalidToken indica que el token no cumple el formato INV-<SLUG>-<RAND>.
func ErrInvalidToken(token string) *contract.AppError {
	return contract.Validation("el token de invitacion no tiene un formato valido", map[string]any{
		"token": token,
	})
}

// ErrTokenRedeemed indica que la invitacion ya fue canjeada.
func ErrTokenRedeemed() *contract.AppError {
	return contract.Conflict("esta invitacion ya fue canjeada")
}

// ErrTokenRevoked indica que la invitacion fue revocada.
func ErrTokenRevoked() *contract.AppError {
	return contract.Conflict("esta invitacion fue revocada")
}

// ErrInvitationNotFound indica que no existe una invitacion con ese token.
func ErrInvitationNotFound() *contract.AppError {
	return contract.NotFound("no existe una invitacion con ese token")
}

// ErrRegistrationClosed indica que se vencio el plazo de inscripcion de
// plantilla. Se materializa con el codigo estable REGISTRATION_CLOSED (403).
func ErrRegistrationClosed() *contract.AppError {
	return contract.New(contract.ErrRegistrationClosed, "el plazo de inscripcion de plantilla esta cerrado")
}

// ErrDuplicateJersey indica que el dorsal ya esta asignado en el equipo.
func ErrDuplicateJersey(number int) *contract.AppError {
	return contract.Conflict(fmt.Sprintf("el dorsal %d ya esta asignado en este equipo", number))
}

// ErrTeamFull indica que la plantilla alcanzo max_players del torneo.
func ErrTeamFull(maxPlayers int) *contract.AppError {
	return contract.Conflict(fmt.Sprintf("el equipo ya tiene el maximo de %d jugadores", maxPlayers))
}

// ErrTournamentFull indica que el torneo alcanzo max_teams.
func ErrTournamentFull(maxTeams int) *contract.AppError {
	return contract.Conflict(fmt.Sprintf("el torneo alcanzo el maximo de %d equipos", maxTeams))
}

// ErrDuplicateTeamName indica que ya existe un equipo con ese nombre.
func ErrDuplicateTeamName(name string) *contract.AppError {
	return contract.Conflict(fmt.Sprintf("ya existe un equipo con el nombre %q", name))
}
