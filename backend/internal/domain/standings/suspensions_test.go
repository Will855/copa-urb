package standings

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsSuspended(t *testing.T) {
	cases := []struct {
		name     string
		yellows  int
		reds     int
		limit    int
		expected bool
	}{
		{name: "una roja suspende", yellows: 0, reds: 1, limit: 2, expected: true},
		{name: "una amarilla con limite 2 no suspende", yellows: 1, reds: 0, limit: 2, expected: false},
		{name: "dos amarillas con limite 2 suspende", yellows: 2, reds: 0, limit: 2, expected: true},
		{name: "tres amarillas con limite 2 no suspende", yellows: 3, reds: 0, limit: 2, expected: false},
		{name: "cuatro amarillas con limite 2 suspende", yellows: 4, reds: 0, limit: 2, expected: true},
		{name: "una amarilla con limite 1 suspende", yellows: 1, reds: 0, limit: 1, expected: true},
		{name: "sin tarjetas no suspende", yellows: 0, reds: 0, limit: 2, expected: false},
		{name: "roja manda sobre el limite de amarillas", yellows: 0, reds: 1, limit: 5, expected: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, IsSuspended(tc.yellows, tc.reds, tc.limit))
		})
	}
}

func TestApplySuspensions(t *testing.T) {
	stats := []PlayerStats{
		{PlayerID: "p1", YellowCards: 2, RedCards: 0},
		{PlayerID: "p2", YellowCards: 1, RedCards: 0},
		{PlayerID: "p3", YellowCards: 0, RedCards: 1},
	}

	ApplySuspensions(stats, 2)

	require.True(t, stats[0].IsSuspended)
	require.False(t, stats[1].IsSuspended)
	require.True(t, stats[2].IsSuspended)
}

func TestApplyGoalkeeperDefense(t *testing.T) {
	stats := []PlayerStats{
		{PlayerID: "p1", TeamID: "a", IsGoalkeeper: true},
		{PlayerID: "p2", TeamID: "a"},
	}
	teamStats := map[string]TeamStats{
		"a": {Played: 2, GoalsAgainst: 5},
	}

	ApplyGoalkeeperDefense(stats, teamStats)

	require.Equal(t, 5, stats[0].GoalsConceded)
	require.Equal(t, 0, stats[1].GoalsConceded)
}
