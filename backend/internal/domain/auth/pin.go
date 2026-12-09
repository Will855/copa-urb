package auth

import (
	"fmt"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Longitudes admitidas del PIN numerico de capitan.
//
// La longitud la elige el despliegue (CAPTAIN_PIN_LENGTH) dentro de este
// rango. Por defecto son 6 digitos, como siempre: nada cambia salvo que se
// configure otra cosa.
const (
	// PINLengthMin es la longitud minima admitida del PIN.
	PINLengthMin = 6
	// PINLengthMax es la longitud maxima admitida del PIN.
	PINLengthMax = 8
	// DefaultPINLength es la longitud usada si no se configura ninguna.
	DefaultPINLength = 6
)

// ValidatePINLength comprueba que la longitud configurada este dentro del
// rango admitido.
//
// El arranque de la API y el del seed la usan para fallar con un mensaje
// claro: una longitud invalida no debe dejar la API a medio camino.
func ValidatePINLength(length int) error {
	if length < PINLengthMin || length > PINLengthMax {
		return fmt.Errorf(
			"la longitud del PIN debe estar entre %d y %d digitos (recibido: %d)",
			PINLengthMin, PINLengthMax, length,
		)
	}
	return nil
}

// ValidatePIN comprueba que el PIN tenga exactamente la longitud esperada y
// solo digitos.
//
// Esta es la unica definicion de la regla del PIN: el mensaje dice siempre la
// longitud real configurada, nunca un 6 fijo.
func ValidatePIN(pin string, length int) *contract.AppError {
	if len(pin) != length {
		return contract.Validation(
			fmt.Sprintf("el PIN del capitan debe tener %d digitos", length),
			map[string]any{"pin": fmt.Sprintf("debe tener %d digitos numericos", length)},
		)
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return contract.Validation(
				fmt.Sprintf("el PIN del capitan debe tener %d digitos numericos", length),
				map[string]any{"pin": fmt.Sprintf("debe tener %d digitos numericos", length)},
			)
		}
	}
	return nil
}
