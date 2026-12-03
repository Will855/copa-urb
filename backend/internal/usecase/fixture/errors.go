package fixture

import (
	"errors"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// ErrTeamNotFound se devuelve cuando el equipo indicado no existe.
var ErrTeamNotFound = errors.New("fixture: equipo no encontrado")

// contractValidation crea un error de validacion indicando el campo culpable.
func contractValidation(msg, field string) error {
	return contract.Validation(msg, map[string]any{"field": field})
}

// translateError convierte un error de dominio en un error de contrato.
//
// El dominio solo conoce errores de negocio; el adaptador HTTP necesita
// codigos estables (VALIDATION_ERROR, CONFLICT, ...) para el cliente.
func translateError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrSameTeam):
		return contract.Validation("el equipo local y el visitante son el mismo equipo",
			map[string]any{"field": "awayTeamId"})
	case errors.Is(err, domain.ErrTeamNotInTournament):
		return contract.Validation("el equipo no pertenece al torneo", nil)
	case errors.Is(err, domain.ErrDuplicatePair):
		return contract.Conflict("ya existe un partido entre esos equipos en la fase")
	case errors.Is(err, domain.ErrInvalidScore):
		return contract.Validation("el marcador no puede ser negativo", nil)
	case errors.Is(err, domain.ErrInvalidTransition):
		return contract.InvalidState("transicion de estado no permitida para el partido")
	case errors.Is(err, domain.ErrNotEnoughTeams):
		return contract.Validation("se requieren al menos 2 equipos para generar el calendario", nil)
	case errors.Is(err, domain.ErrInvalidPhase):
		return contract.Validation("fase de torneo no valida", nil)
	case errors.Is(err, ErrTeamNotFound):
		return contract.NotFound("equipo no encontrado")
	default:
		return err
	}
}
