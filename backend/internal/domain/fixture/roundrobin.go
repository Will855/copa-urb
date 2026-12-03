package fixture

import "sort"

// Pair es un emparejamiento entre dos equipos dentro de una fase.
//
// HomeTeamID/AwayTeamID conservan la orientacion local/visitante; la
// comparacion de duplicados usa PairKey, que es insensible al orden.
type Pair struct {
	HomeTeamID string
	AwayTeamID string
}

// PairKey devuelve la clave canonica (ordenada) de un emparejamiento.
//
// Se usa para detectar duplicados: un partido A-B ya existente bloquea tanto
// el par (A,B) como el (B,A).
func PairKey(home, away string) string {
	if home <= away {
		return home + "\x00" + away
	}
	return away + "\x00" + home
}

// Key devuelve la clave canonica del par.
func (p Pair) Key() string { return PairKey(p.HomeTeamID, p.AwayTeamID) }

// RoundRobin genera el calendario todos contra todos de una fase regular.
//
// Algoritmo: metodo del circulo (Berger) con rotacion de la rueda. Para N
// participantes impares se anade un bye virtual para dejar la rueda par, de
// modo que cada equipo dispute N-1 partidos y descanse una ronda.
//
// Determinismo: los participantes se ordenan por identificador antes de
// construir la rueda, por lo que la salida depende solo del conjunto de
// equipos y no del orden de entrada. La orientacion local/visitante se
// asigna de forma equitable: cada ronda el equipo con menos partidos como
// local recibe la condición de local.
func RoundRobin(participants []string) ([][]Pair, error) {
	ids := normalizedParticipants(participants)
	if len(ids) < 2 {
		return nil, ErrNotEnoughTeams
	}

	// Con N impar se anade un bye virtual (equipo vacio) para cerrar la rueda.
	if len(ids)%2 == 1 {
		ids = append(ids, "")
	}
	n := len(ids)

	wheel := make([]int, n)
	for i := range wheel {
		wheel[i] = i
	}

	homeCount := make(map[string]int, len(ids))
	rounds := make([][]Pair, 0, n-1)
	for r := 0; r < n-1; r++ {
		round := make([]Pair, 0, n/2)
		for i := 0; i < n/2; i++ {
			a := wheel[i]
			b := wheel[n-1-i]
			// El bye virtual ("") no genera partido: el equipo descansa.
			if a == b || ids[a] == "" || ids[b] == "" {
				continue
			}
			round = append(round, orientPair(ids[a], ids[b], homeCount))
		}
		rounds = append(rounds, round)
		wheel = rotateWheel(wheel)
	}
	return rounds, nil
}

// MissingPairs devuelve las parejas de la ronda regular que aun no tienen
// partido en la fase indicada.
//
// existing son los pares ya jugados/creados (leidos de la base). Un par
// existente bloquea el emparejamiento con independencia de la orientacion
// local/visitante.
func MissingPairs(participants []string, existing []Pair) ([][]Pair, error) {
	rounds, err := RoundRobin(participants)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(existing))
	for _, p := range existing {
		seen[p.Key()] = true
	}

	out := make([][]Pair, 0, len(rounds))
	for _, round := range rounds {
		missing := make([]Pair, 0, len(round))
		for _, p := range round {
			if seen[p.Key()] {
				continue
			}
			seen[p.Key()] = true
			missing = append(missing, p)
		}
		if len(missing) > 0 {
			out = append(out, missing)
		}
	}
	return out, nil
}

// orientPair decide quien juega como local.
//
// Se asigna la local al equipo que acumule menos partidos como local hasta
// ese momento; en empate gana el primero, lo que mantiene el resultado
// determinista y equilibra la ventaja de campo a lo largo de la fase.
func orientPair(x, y string, homeCount map[string]int) Pair {
	if homeCount[x] <= homeCount[y] {
		homeCount[x]++
		return Pair{HomeTeamID: x, AwayTeamID: y}
	}
	homeCount[y]++
	return Pair{HomeTeamID: y, AwayTeamID: x}
}

// normalizedParticipants limpia, deduplica y ordena los identificadores.
func normalizedParticipants(participants []string) []string {
	seen := make(map[string]bool, len(participants))
	out := make([]string, 0, len(participants))
	for _, id := range participants {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// rotateWheel gira la rueda dejando fijo el primer elemento.
func rotateWheel(wheel []int) []int {
	n := len(wheel)
	if n < 3 {
		return wheel
	}
	out := make([]int, n)
	out[0] = wheel[0]
	out[1] = wheel[n-1]
	for i := 2; i < n; i++ {
		out[i] = wheel[i-1]
	}
	return out
}
