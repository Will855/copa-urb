package standings

import (
	"sort"
	"strings"
)

// HeadToHead resume los duelos directos entre dos equipos.
type HeadToHead struct {
	WinsA  int
	WinsB  int
	Draws  int
	GoalsA int
	GoalsB int
	Played int
}

// ValidateTiebreakers comprueba que los criterios de desempate de la
// configuracion del torneo son soportados por el motor.
//
// La configuracion es editable por un administrador, asi que un criterio
// desconocido es un error de validacion y no un panic silencioso.
func ValidateTiebreakers(criteria []string) error {
	for _, c := range criteria {
		switch c {
		case TiebreakerGoalDiff, TiebreakerGoalsFor, TiebreakerHeadToHead, TiebreakerFairPlay:
		default:
			return ErrUnknownTiebreaker(c)
		}
	}
	return nil
}

// SortRows ordena las filas de la tabla: primero por puntos y despues por
// los criterios de desempate del torneo, EN ORDEN.
//
// Las filas se ordenan primero por nombre para que el resultado sea
// determinista ante datos identicos: el desempate alfabetico actua ademas
// como criterio final explicito.
func SortRows(rows []StandingRow, criteria []string, played []MatchInput) {
	h2h := BuildHeadToHead(played)

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].TeamName != rows[j].TeamName {
			return rows[i].TeamName < rows[j].TeamName
		}
		return rows[i].TeamID < rows[j].TeamID
	})

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Stats.Points != rows[j].Stats.Points {
			return rows[i].Stats.Points > rows[j].Stats.Points
		}
		return CompareRows(rows[i], rows[j], criteria, h2h) < 0
	})
}

// CompareRows compara dos filas empatadas aplicando los criterios del
// torneo en orden. Devuelve <0 si a va por delante, >0 si va detras y 0 si
// son equivalentes.
//
// El desempate final (orden alfabetico por nombre) siempre cierra la lista:
// garantiza un orden estable y reproducible.
func CompareRows(a, b StandingRow, criteria []string, h2h map[string]HeadToHead) int {
	for _, c := range criteria {
		switch c {
		case TiebreakerGoalDiff:
			if a.Stats.GoalDiff != b.Stats.GoalDiff {
				// Mayor diferencia de goles gana.
				return cmpDesc(a.Stats.GoalDiff, b.Stats.GoalDiff)
			}
		case TiebreakerGoalsFor:
			if a.Stats.GoalsFor != b.Stats.GoalsFor {
				// Mayor goles a favor gana.
				return cmpDesc(a.Stats.GoalsFor, b.Stats.GoalsFor)
			}
		case TiebreakerHeadToHead:
			res := h2h[headToHeadKey(a.TeamID, b.TeamID)]
			winsA, winsB := orientedWins(res, a.TeamID, b.TeamID)
			if winsA != winsB {
				// Gana quien gano mas duelos directos.
				return cmpDesc(winsA, winsB)
			}
			// Empate en el duelo directo: se pasa al siguiente criterio.
		case TiebreakerFairPlay:
			if a.Stats.FairPlayPoints != b.Stats.FairPlayPoints {
				// Menor puntaje de tarjetas gana.
				return cmpAsc(a.Stats.FairPlayPoints, b.Stats.FairPlayPoints)
			}
		}
	}

	if a.TeamName != b.TeamName {
		return strings.Compare(a.TeamName, b.TeamName)
	}
	return strings.Compare(a.TeamID, b.TeamID)
}

// BuildHeadToHead indexa los duelos directos por par de equipos.
//
// La clave es simetrica (ordenada por id) para poder consultarla sin saber
// que equipo se compara primero.
func BuildHeadToHead(played []MatchInput) map[string]HeadToHead {
	out := map[string]HeadToHead{}
	for _, m := range played {
		key := headToHeadKey(m.HomeTeamID, m.AwayTeamID)
		res := out[key]
		res.Played++
		res.GoalsA += m.HomeScore
		res.GoalsB += m.AwayScore
		switch {
		case m.HomeScore > m.AwayScore:
			res.WinsA++
		case m.HomeScore < m.AwayScore:
			res.WinsB++
		default:
			res.Draws++
		}
		out[key] = res
	}
	return out
}

// headToHeadKey construye la clave canonica de un par de equipos.
func headToHeadKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "|" + b
}

// orientedWins reordena las victorias del duelo directo segun el orden en
// que se comparan los equipos.
func orientedWins(res HeadToHead, a, b string) (winsA, winsB int) {
	if a > b {
		return res.WinsB, res.WinsA
	}
	return res.WinsA, res.WinsB
}

// cmpDesc devuelve -1 si a > b (gana el mayor).
func cmpDesc(a, b int) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	default:
		return 0
	}
}

// cmpAsc devuelve -1 si a < b (gana el menor).
func cmpAsc(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
