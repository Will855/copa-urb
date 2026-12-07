package tournament

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestTranslateErrorViolacionDeUnicidad(t *testing.T) {
	t.Parallel()

	pgErr := &pgconn.PgError{Code: "23505", ConstraintName: "tournaments_slug_key"}
	err := translateError(pgErr, "no se pudo insertar")

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, appErr.Code)
}

func TestTranslateErrorViolacionDeCheck(t *testing.T) {
	t.Parallel()

	pgErr := &pgconn.PgError{Code: "23514", ConstraintName: "chk_tiebreakers_valid"}
	err := translateError(pgErr, "no se pudo insertar")

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, appErr.Code)
	assert.Equal(t, "chk_tiebreakers_valid", appErr.Details["constraint"])
}

func TestTranslateErrorViolacionDeClaveForanea(t *testing.T) {
	t.Parallel()

	pgErr := &pgconn.PgError{Code: "23503", ConstraintName: "tournaments_created_by_user_id_fkey"}
	err := translateError(pgErr, "no se pudo insertar")

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestTranslateErrorGenerico(t *testing.T) {
	t.Parallel()

	err := translateError(errors.New("boom"), "no se pudo insertar")

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrInternal, contract.AsAppError(err).Code)
}

func TestUUIDArgInvalido(t *testing.T) {
	t.Parallel()

	_, err := uuidArg("no-es-uuid")
	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestUUIDArgValido(t *testing.T) {
	t.Parallel()

	value, err := uuidArg("11111111-1111-1111-1111-111111111111")
	require.NoError(t, err)
	assert.NotNil(t, value)
}

func TestNullUUIDArgVacio(t *testing.T) {
	t.Parallel()

	value, err := nullUUIDArg("")
	require.NoError(t, err)
	assert.Nil(t, value)
}

func TestFiltroDeEstadoNuloNoRompe(t *testing.T) {
	t.Parallel()

	assert.Nil(t, filterStatus(nil))

	status := domain.Status("OPEN")
	assert.Equal(t, "OPEN", filterStatus(&status))
}

func TestLimitesNormalizados(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 50, limitValue(0))
	assert.Equal(t, 200, limitValue(1000))
	assert.Equal(t, 10, limitValue(10))
	assert.Equal(t, 0, offsetValue(-5))
	assert.Equal(t, 7, offsetValue(7))
}
