package tournament

import (
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// ErrorSlugInvalido indica que el slug no cumple el formato admitido.
func ErrorSlugInvalido(slug string) *contract.AppError {
	return contract.Validation("el slug solo admite minusculas, digitos y guiones, y debe tener entre 3 y 64 caracteres", map[string]any{
		"field": "slug",
		"value": slug,
	})
}

// ErrorSlugDuplicado indica que ya existe un torneo con ese slug.
func ErrorSlugDuplicado(slug string) *contract.AppError {
	return contract.Conflict("ya existe un torneo con ese slug").WithDetails(map[string]any{
		"field": "slug",
		"value": slug,
	})
}

// ErrorTorneoNoEncontrado indica que el torneo no existe.
func ErrorTorneoNoEncontrado(id string) *contract.AppError {
	return contract.NotFound("el torneo no existe").WithDetails(map[string]any{"id": id})
}

// ErrorReglasInvalidas agrega los fallos de validacion al error base.
//
// Devuelve nil si la configuracion cumple todas las reglas.
func ErrorReglasInvalidas(details map[string]any) *contract.AppError {
	return contract.Validation("la configuracion del torneo no cumple las reglas del dominio", details)
}

// ErrorTransicionInvalida indica un cambio de estado no permitido.
func ErrorTransicionInvalida(from, to Status) *contract.AppError {
	return contract.InvalidState("el cambio de estado del torneo no esta permitido").WithDetails(map[string]any{
		"from":    string(from),
		"to":      string(to),
		"allowed": statusNames(AllowedTransitions(from)),
	})
}

// ErrorMaxPlayersInvalido indica que el cupo maximo de jugadores por equipo
// quedaria por debajo de la plantilla ya inscrita.
func ErrorMaxPlayersInvalido(maxPlayers, currentPlayers int) *contract.AppError {
	return contract.Validation("max_players no puede ser menor que los jugadores ya inscritos", map[string]any{
		"field":           "maxPlayers",
		"maxPlayers":      maxPlayers,
		"currentPlayers":  currentPlayers,
	})
}

// ErrorRosterIndisponible indica que no se pudo consultar el numero de
// jugadores inscritos (fallo tecnico del modulo de roster).
func ErrorRosterIndisponible(cause error) *contract.AppError {
	return contract.Internal(cause).WithDetails(map[string]any{"reason": "roster"})
}

// statusNames convierte estados a strings para los mensajes de error.
func statusNames(list []Status) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		out = append(out, string(s))
	}
	return out
}
