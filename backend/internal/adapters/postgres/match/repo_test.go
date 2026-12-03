package match

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestParseUUIDRechazaIdentificadoresInvalidos(t *testing.T) {
	id, err := parseUUID("11111111-1111-1111-1111-111111111111")
	require.NoError(t, err)
	require.Equal(t, "11111111-1111-1111-1111-111111111111", id.String())

	_, err = parseUUID("no-es-un-uuid")
	require.Error(t, err)
	require.Equal(t, "NOT_FOUND", contractCode(err))
}

func TestValoresNulosParaColumnasOpcionales(t *testing.T) {
	v, err := nullableUUID("")
	require.NoError(t, err)
	require.Nil(t, v)

	v, err = nullableUUID("11111111-1111-1111-1111-111111111111")
	require.NoError(t, err)
	require.NotNil(t, v)

	v, err = nullableTime(nil)
	require.NoError(t, err)
	require.Nil(t, v)

	now := time.Date(2026, 3, 14, 18, 0, 0, 0, time.UTC)
	v, err = nullableTime(&now)
	require.NoError(t, err)
	require.Equal(t, now, v)

	require.Nil(t, nullableText(""))
	require.Equal(t, "tablet-1", nullableText("tablet-1"))
}

func TestMarshalMetadataDevuelveJSONValido(t *testing.T) {
	b, err := marshalMetadata(nil)
	require.NoError(t, err)
	require.Equal(t, "{}", string(b))

	b, err = marshalMetadata(map[string]any{"suspended": true, "yellowCards": 2})
	require.NoError(t, err)
	require.JSONEq(t, `{"suspended":true,"yellowCards":2}`, string(b))
}

// contractCode extrae el codigo del error de contrato.
func contractCode(err error) string {
	return contract.AsAppError(err).Code
}
