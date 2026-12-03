package roster

import (
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Limites del dorsal (mismo CHECK que la tabla players).
const (
	MinJerseyNumber = 1
	MaxJerseyNumber = 99
)

// ValidJerseyNumber exige un dorsal entre 1 y 99 inclusive.
func ValidJerseyNumber(number int) error {
	if number < MinJerseyNumber || number > MaxJerseyNumber {
		return contract.Validation("el dorsal debe estar entre 1 y 99", map[string]any{
			"jerseyNumber": number,
		})
	}
	return nil
}

// ValidFullName exige un nombre completo no vacio.
func ValidFullName(name string) error {
	if name == "" {
		return contract.Validation("el nombre del jugador es obligatorio", map[string]any{
			"fullName": name,
		})
	}
	return nil
}

// EnsureUniqueJersey verifica que ningun jugador del equipo (distinto al
// jugador con excludeID) use ya ese dorsal.
func EnsureUniqueJersey(players []Player, number int, excludeID string) error {
	for _, p := range players {
		if p.ID == excludeID {
			continue
		}
		if p.JerseyNumber == number {
			return ErrDuplicateJersey(number)
		}
	}
	return nil
}

// EnsureSingleCaptain verifica que el equipo no tenga mas de un capitan.
// El indice unico parcial de Postgres es la ultima linea de defensa; esta
// regla da un mensaje de error util al usuario.
func EnsureSingleCaptain(players []Player, candidate Player) error {
	if !candidate.IsCaptain {
		return nil
	}
	for _, p := range players {
		if p.IsCaptain && p.ID != candidate.ID {
			return contract.Conflict("el equipo ya tiene un capitan; desmarcalo antes de transferir la capitania")
		}
	}
	return nil
}
