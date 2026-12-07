package tournament

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestCanTransition(t *testing.T) {
	t.Parallel()

	cases := []struct {
		nombre string
		from   Status
		to     Status
		valido bool
	}{
		{"draft a open", StatusDraft, StatusOpen, true},
		{"open a in progress", StatusOpen, StatusInProgress, true},
		{"in progress a finished", StatusInProgress, StatusFinished, true},
		{"draft vuelve a draft", StatusDraft, StatusDraft, false},
		{"draft salta a in progress", StatusDraft, StatusInProgress, false},
		{"draft salta a finished", StatusDraft, StatusFinished, false},
		{"open vuelve a draft", StatusOpen, StatusDraft, true},
		{"open a finished sin jugar", StatusOpen, StatusFinished, false},
		{"in progress a open", StatusInProgress, StatusOpen, true},
		{"finished es terminal", StatusFinished, StatusOpen, false},
		{"finished a in progress", StatusFinished, StatusInProgress, false},
		{"estado desconocido", Status("X"), StatusOpen, false},
		{"destino desconocido", StatusOpen, Status("X"), false},
	}

	for _, tc := range cases {
		t.Run(tc.nombre, func(t *testing.T) {
			assert.Equal(t, tc.valido, CanTransition(tc.from, tc.to))
		})
	}
}

func TestAllowedTransitions(t *testing.T) {
	t.Parallel()

	assert.ElementsMatch(t, []Status{StatusOpen}, AllowedTransitions(StatusDraft))
	assert.ElementsMatch(t, []Status{StatusInProgress, StatusDraft}, AllowedTransitions(StatusOpen))
	assert.ElementsMatch(t, []Status{StatusFinished, StatusOpen}, AllowedTransitions(StatusInProgress))
	assert.Empty(t, AllowedTransitions(StatusFinished))
}

func TestAllowedTransitionsNoMutaElOriginal(t *testing.T) {
	t.Parallel()

	original := AllowedTransitions(StatusOpen)
	original[0] = StatusFinished

	assert.Equal(t, StatusInProgress, AllowedTransitions(StatusOpen)[0])
}

func TestErrorTransicionInvalida(t *testing.T) {
	t.Parallel()

	err := ErrorTransicionInvalida(StatusFinished, StatusOpen)
	require.NotNil(t, err)
	assert.Equal(t, contract.ErrInvalidState, err.Code)
	assert.Equal(t, "FINISHED", err.Details["from"])
	assert.Equal(t, "OPEN", err.Details["to"])
}

func TestStatusValid(t *testing.T) {
	t.Parallel()

	assert.True(t, StatusDraft.Valid())
	assert.True(t, StatusOpen.Valid())
	assert.True(t, StatusInProgress.Valid())
	assert.True(t, StatusFinished.Valid())
	assert.False(t, Status("CANCELLED").Valid())
	assert.False(t, Status("").Valid())
}
