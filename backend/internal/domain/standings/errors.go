package standings

import "fmt"

// ErrInvalidInput indica que los datos de entrada no permiten calcular la
// tabla (por ejemplo, un criterio de desempate que el motor no entiende).
var ErrInvalidInput = fmt.Errorf("standings: entrada invalida")

// ErrUnknownTiebreaker se devuelve cuando la configuracion del torneo pide
// un criterio de desempate que el motor no soporta.
//
// Se trata como error de validacion (no interno): el dato viene de la
// configuracion del torneo y es corregible por un administrador.
func ErrUnknownTiebreaker(criterion string) error {
	return fmt.Errorf("%w: criterio de desempate desconocido %q", ErrInvalidInput, criterion)
}
