package roster

import (
	"regexp"
	"strings"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// colorHexPattern es el mismo regex que usa el CHECK de la tabla teams.
var colorHexPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// ValidColorHex comprueba el color del equipo (mismo regex que el CHECK SQL).
func ValidColorHex(hex string) error {
	if !colorHexPattern.MatchString(hex) {
		return contract.Validation("el color del equipo debe estar en formato #RRGGBB", map[string]any{
			"colorHex": hex,
		})
	}
	return nil
}

// ValidTeamName exige un nombre de equipo no vacio.
func ValidTeamName(name string) error {
	if strings.TrimSpace(name) == "" {
		return contract.Validation("el nombre del equipo es obligatorio", map[string]any{
			"name": name,
		})
	}
	return nil
}

// ValidUrbanization exige una urbanizacion no vacia.
func ValidUrbanization(urbanization string) error {
	if strings.TrimSpace(urbanization) == "" {
		return contract.Validation("la urbanizacion es obligatoria", map[string]any{
			"urbanization": urbanization,
		})
	}
	return nil
}

// ValidCaptainName exige un nombre de capitan no vacio.
func ValidCaptainName(name string) error {
	if strings.TrimSpace(name) == "" {
		return contract.Validation("el nombre del capitan es obligatorio", map[string]any{
			"captainName": name,
		})
	}
	return nil
}
