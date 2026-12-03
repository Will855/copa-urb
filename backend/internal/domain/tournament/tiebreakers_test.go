package tournament

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTiebreakers(t *testing.T) {
	t.Parallel()

	parsed, err := ParseTiebreakers([]string{"GOAL_DIFF", "FAIR_PLAY"})
	require.Nil(t, err)
	assert.Equal(t, []Tiebreaker{TiebreakerGoalDiff, TiebreakerFairPlay}, parsed)
}

func TestParseTiebreakersVacio(t *testing.T) {
	t.Parallel()

	parsed, err := ParseTiebreakers(nil)
	assert.Nil(t, parsed)
	require.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
}

func TestParseTiebreakersDesconocido(t *testing.T) {
	t.Parallel()

	parsed, err := ParseTiebreakers([]string{"GOAL_DIFF", "DRAW"})
	assert.Nil(t, parsed)
	require.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
}

func TestParseTiebreakersDuplicado(t *testing.T) {
	t.Parallel()

	parsed, err := ParseTiebreakers([]string{"GOALS_FOR", "GOALS_FOR"})
	assert.Nil(t, parsed)
	require.NotNil(t, err)
}

func TestTiebreakerOrderRespetaElOrdenConfigurado(t *testing.T) {
	t.Parallel()

	order := TiebreakerOrder([]string{"FAIR_PLAY", "GOAL_DIFF", "GOALS_FOR"})
	assert.Equal(t, []Tiebreaker{
		TiebreakerFairPlay,
		TiebreakerGoalDiff,
		TiebreakerGoalsFor,
	}, order)
}

func TestTiebreakerOrderIgnoraDesconocidos(t *testing.T) {
	t.Parallel()

	order := TiebreakerOrder([]string{"GOAL_DIFF", "NOPE", "FAIR_PLAY"})
	assert.Equal(t, []Tiebreaker{TiebreakerGoalDiff, TiebreakerFairPlay}, order)
}

func TestDefaultTiebreakers(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []Tiebreaker{
		TiebreakerGoalDiff,
		TiebreakerGoalsFor,
		TiebreakerHeadToHead,
		TiebreakerFairPlay,
	}, DefaultTiebreakers())

	assert.Equal(t, []string{
		"GOAL_DIFF",
		"GOALS_FOR",
		"HEAD_TO_HEAD",
		"FAIR_PLAY",
	}, DefaultTiebreakersAsStrings())
}

func TestCatalogTiebreakersEsCopia(t *testing.T) {
	t.Parallel()

	catalog := CatalogTiebreakers()
	catalog[0] = Tiebreaker("MUTADO")

	assert.Equal(t, TiebreakerGoalDiff, CatalogTiebreakers()[0])
}
