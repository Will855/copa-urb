package roster

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// uniqueErr crea un error de violacion de unicidad de Postgres.
func uniqueErr(constraint string) error {
	return &pgconn.PgError{Code: uniqueViolationCode, ConstraintName: constraint}
}

func TestTranslateInvitationInsertError(t *testing.T) {
	translated, ok := translateInvitationInsertError(uniqueErr(constraintInvitationToken))
	require.True(t, ok)
	assert.ErrorIs(t, translated, domain.ErrTokenCollision)

	translated, ok = translateInvitationInsertError(errors.New("otro"))
	assert.False(t, ok)
	assert.EqualError(t, translated, "otro")
}

func TestTranslateTeamInsertError(t *testing.T) {
	translated, ok := translateTeamInsertError(uniqueErr(constraintTeamName), "Los Bosques")
	require.True(t, ok)
	ae := contract.AsAppError(translated)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Contains(t, ae.Message, "Los Bosques")

	translated, ok = translateTeamInsertError(uniqueErr(constraintTeamAccessCode), "Los Bosques")
	require.True(t, ok)
	assert.ErrorIs(t, translated, domain.ErrAccessCodeCollision)
}

func TestTranslatePlayerInsertError(t *testing.T) {
	translated, ok := translatePlayerInsertError(uniqueErr(constraintPlayerJersey), 7)
	require.True(t, ok)
	ae := contract.AsAppError(translated)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Contains(t, ae.Message, "dorsal 7")

	translated, ok = translatePlayerInsertError(uniqueErr(constraintSingleCaptain), 7)
	require.True(t, ok)
	ae = contract.AsAppError(translated)
	assert.Contains(t, ae.Message, "capitan")
}

func TestIsUniqueViolation(t *testing.T) {
	assert.True(t, isUniqueViolation(uniqueErr(constraintPlayerJersey)))
	assert.False(t, isUniqueViolation(errors.New("otro")))

	var pgErr *pgconn.PgError
	require.True(t, errors.As(uniqueErr(constraintPlayerJersey), &pgErr))
	assert.Equal(t, constraintPlayerJersey, constraintOf(pgErr))
	assert.Equal(t, "", constraintOf(errors.New("otro")))
}
