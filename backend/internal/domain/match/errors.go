package match

import "github.com/copaurb/futsalpro/backend/internal/shared/contract"

// Errores canonicos del dominio de mesa.
//
// Son *contract.AppError: el dominio nunca conoce codigos HTTP, solo el
// contrato de error compartido.
var (
	// ErrMatchFinished indica que el partido ya esta cerrado.
	ErrMatchFinished = contract.InvalidState("el partido ya esta finalizado")

	// ErrMVPMissing indica que el cierre oficial exige un MVP.
	ErrMVPMissing = contract.Validation("el cierre del partido exige un MVP", nil)

	// ErrTimeoutLimitReached indica que el equipo agoto los timeouts del periodo.
	ErrTimeoutLimitReached = contract.Conflict("el equipo ya agoto los timeouts del periodo")

	// ErrRoleTaken indica que otro dispositivo tiene el rol de mesa.
	ErrRoleTaken = contract.Conflict("el rol de mesa ya esta reclamado por otro dispositivo")
)

// ErrInvalidTransition crea el error de transicion de estado invalida.
func ErrInvalidTransition(msg string) *contract.AppError {
	return contract.InvalidState(msg)
}

// ErrCommandForbidden crea el error de comando fuera del rol del dispositivo.
func ErrCommandForbidden(msg string) *contract.AppError {
	return contract.Forbidden(msg)
}

// ErrTeamNotInMatch crea el error de equipo que no participa en el partido.
func ErrTeamNotInMatch(teamID string) *contract.AppError {
	return contract.Validation("el equipo no participa en el partido", map[string]any{
		"teamId": teamID,
	})
}

// ErrMissingTeam crea el error de comando que exige un equipo.
func ErrMissingTeam(eventType string) *contract.AppError {
	return contract.Validation("el evento requiere un equipo", map[string]any{
		"eventType": eventType,
	})
}
