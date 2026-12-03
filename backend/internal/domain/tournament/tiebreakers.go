package tournament

import (
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Tiebreaker es un criterio de desempate configurable por torneo.
//
// El conjunto es cerrado: si se anade uno nuevo hay que extenderlo aqui y
// en la constraint de la migracion, porque el modulo de standings consume
// exactamente estos valores.
type Tiebreaker string

const (
	TiebreakerGoalDiff    Tiebreaker = "GOAL_DIFF"
	TiebreakerGoalsFor    Tiebreaker = "GOALS_FOR"
	TiebreakerHeadToHead  Tiebreaker = "HEAD_TO_HEAD"
	TiebreakerFairPlay    Tiebreaker = "FAIR_PLAY"
)

// catalogTiebreakers es el conjunto permitido, en orden canonico de
// aplicacion (util cuando el administrador no indica un orden explicito).
var catalogTiebreakers = []Tiebreaker{
	TiebreakerGoalDiff,
	TiebreakerGoalsFor,
	TiebreakerHeadToHead,
	TiebreakerFairPlay,
}

// Valid indica si el criterio pertenece al catalogo.
func (t Tiebreaker) Valid() bool {
	for _, allowed := range catalogTiebreakers {
		if allowed == t {
			return true
		}
	}
	return false
}

// String implementa fmt.Stringer.
func (t Tiebreaker) String() string { return string(t) }

// CatalogTiebreakers devuelve una copia del catalogo permitido.
func CatalogTiebreakers() []Tiebreaker {
	out := make([]Tiebreaker, len(catalogTiebreakers))
	copy(out, catalogTiebreakers)
	return out
}

// DefaultTiebreakers devuelve el orden de desempate por defecto, que es el
// que el administrador empieza a ver en el panel.
func DefaultTiebreakers() []Tiebreaker {
	return CatalogTiebreakers()
}

// ParseTiebreakers convierte y valida los criterios recibidos.
//
// Devuelve un error de validacion si algun valor no pertenece al catalogo
// o si la lista esta vacia (un torneo necesita al menos un criterio para
// poder desempatar).
func ParseTiebreakers(values []string) ([]Tiebreaker, *contract.AppError) {
	if len(values) == 0 {
		return nil, contract.Validation("el torneo debe tener al menos un criterio de desempate", map[string]any{
			"field":   "tiebreakers",
			"allowed": tiebreakerNames(),
		})
	}

	seen := make(map[Tiebreaker]bool, len(values))
	out := make([]Tiebreaker, 0, len(values))
	for _, raw := range values {
		tb := Tiebreaker(raw)
		if !tb.Valid() {
			return nil, contract.Validation("criterio de desempate desconocido: "+raw, map[string]any{
				"field":   "tiebreakers",
				"value":   raw,
				"allowed": tiebreakerNames(),
			})
		}
		if seen[tb] {
			return nil, contract.Validation("criterio de desempate duplicado: "+raw, map[string]any{
				"field": "tiebreakers",
				"value": raw,
			})
		}
		seen[tb] = true
		out = append(out, tb)
	}
	return out, nil
}

// TiebreakerOrder expone el orden en que se aplican los desempates.
//
// El orden configurado por el administrador ES el orden de aplicacion: el
// primero que produce diferencia decide la posicion. Se devuelven solo los
// criterios validos, en el orden recibido.
func TiebreakerOrder(values []string) []Tiebreaker {
	out := make([]Tiebreaker, 0, len(values))
	seen := make(map[Tiebreaker]bool, len(values))
	for _, raw := range values {
		tb := Tiebreaker(raw)
		if !tb.Valid() || seen[tb] {
			continue
		}
		seen[tb] = true
		out = append(out, tb)
	}
	return out
}

// DefaultTiebreakersAsStrings devuelve el orden de desempate por defecto como
// strings, listo para persistir en la columna TEXT[].
func DefaultTiebreakersAsStrings() []string {
	out := make([]string, 0, len(catalogTiebreakers))
	for _, tb := range catalogTiebreakers {
		out = append(out, string(tb))
	}
	return out
}

// tiebreakerNames expone el catalogo como strings para los mensajes de error.
func tiebreakerNames() []string {
	out := make([]string, 0, len(catalogTiebreakers))
	for _, tb := range catalogTiebreakers {
		out = append(out, string(tb))
	}
	return out
}
