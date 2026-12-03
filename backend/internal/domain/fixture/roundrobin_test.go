package fixture

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// flatten convierte las rondas en una lista plana de pares.
func flatten(rounds [][]Pair) []Pair {
	out := make([]Pair, 0)
	for _, r := range rounds {
		out = append(out, r...)
	}
	return out
}

// TestRoundRobinN4 verifica el caso base: 4 equipos -> 6 parejas.
func TestRoundRobinN4(t *testing.T) {
	teams := []string{"t1", "t2", "t3", "t4"}

	rounds, err := RoundRobin(teams)
	require.NoError(t, err)
	require.Len(t, rounds, 3, "con 4 equipos hay 3 rondas")

	pairs := flatten(rounds)
	require.Len(t, pairs, 6, "con 4 equipos se generan 6 parejas")

	// Cada pareja aparece exactamente una vez.
	seen := map[string]int{}
	for _, p := range pairs {
		seen[p.Key()]++
	}
	assert.Len(t, seen, 6)
	for key, count := range seen {
		assert.Equal(t, 1, count, "pareja %s repetida", key)
	}

	// Cada equipo juega N-1 = 3 partidos.
	played := map[string]int{}
	for _, p := range pairs {
		played[p.HomeTeamID]++
		played[p.AwayTeamID]++
	}
	for _, team := range teams {
		assert.Equal(t, 3, played[team], "el equipo %s debe jugar 3 partidos", team)
	}

	// Ningun equipo juega consigo mismo.
	for _, p := range pairs {
		assert.NotEqual(t, p.HomeTeamID, p.AwayTeamID)
	}
}

// TestRoundRobinDeterminista verifica que el orden de entrada no altera la
// salida: el resultado depende solo del conjunto de equipos.
func TestRoundRobinDeterminista(t *testing.T) {
	a, err := RoundRobin([]string{"t1", "t2", "t3", "t4"})
	require.NoError(t, err)

	b, err := RoundRobin([]string{"t4", "t3", "t2", "t1"})
	require.NoError(t, err)

	assert.Equal(t, a, b, "el orden de entrada no debe cambiar el calendario")

	c, err := RoundRobin([]string{"t2", "t1", "t4", "t3"})
	require.NoError(t, err)
	assert.Equal(t, a, c, "el calendario debe ser estable entre llamadas")
}

// TestRoundRobinImparConBye verifica el bye con numero impar de equipos.
func TestRoundRobinImparConBye(t *testing.T) {
	teams := []string{"t1", "t2", "t3", "t4", "t5"}

	rounds, err := RoundRobin(teams)
	require.NoError(t, err)
	require.Len(t, rounds, 5, "con 5 equipos hay 5 rondas (una con bye)")

	pairs := flatten(rounds)
	assert.Len(t, pairs, 10, "con 5 equipos se generan 10 parejas")

	seen := map[string]int{}
	for _, p := range pairs {
		seen[p.Key()]++
	}
	assert.Len(t, seen, 10)
	for key, count := range seen {
		assert.Equal(t, 1, count, "pareja %s repetida", key)
	}

	played := map[string]int{}
	for _, p := range pairs {
		played[p.HomeTeamID]++
		played[p.AwayTeamID]++
	}
	for _, team := range teams {
		assert.Equal(t, 4, played[team], "el equipo %s debe jugar 4 partidos", team)
	}

	// En cada ronda descansa exactamente un equipo.
	for _, round := range rounds {
		inRound := map[string]bool{}
		for _, p := range round {
			inRound[p.HomeTeamID] = true
			inRound[p.AwayTeamID] = true
		}
		assert.Len(t, inRound, 4, "cada ronda tiene 4 equipos en juego")
	}
}

// TestMissingPairsExcluyeExistentes verifica que no se generan las parejas
// que ya tienen partido en la fase.
func TestMissingPairsExcluyeExistentes(t *testing.T) {
	teams := []string{"t1", "t2", "t3", "t4"}

	full, err := RoundRobin(teams)
	require.NoError(t, err)
	existing := flatten(full)

	// Con todas las parejas existentes no falta ninguna.
	missing, err := MissingPairs(teams, existing)
	require.NoError(t, err)
	assert.Empty(t, flatten(missing))

	// Si falta una pareja, solo se devuelve esa.
	partial := []Pair{existing[0]}
	missing, err = MissingPairs(teams, partial)
	require.NoError(t, err)
	got := flatten(missing)
	require.Len(t, got, 5)
	for _, p := range got {
		assert.NotEqual(t, partial[0].Key(), p.Key())
	}
}

// TestMissingPairsIgnoraOrientacion verifica que un par ya creado en la
// orientacion contraria bloquea igualmente el emparejamiento.
func TestMissingPairsIgnoraOrientacion(t *testing.T) {
	teams := []string{"t1", "t2", "t3", "t4"}

	full, err := RoundRobin(teams)
	require.NoError(t, err)
	existing := flatten(full)

	inverted := make([]Pair, 0, len(existing))
	for _, p := range existing {
		inverted = append(inverted, Pair{HomeTeamID: p.AwayTeamID, AwayTeamID: p.HomeTeamID})
	}

	missing, err := MissingPairs(teams, inverted)
	require.NoError(t, err)
	assert.Empty(t, flatten(missing))
}

// TestRoundRobinMenosDeDosEquipos verifica el error de cardinalidad minima.
func TestRoundRobinMenosDeDosEquipos(t *testing.T) {
	_, err := RoundRobin([]string{"t1"})
	require.ErrorIs(t, err, ErrNotEnoughTeams)
}
