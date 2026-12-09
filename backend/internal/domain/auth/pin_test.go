package auth

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// TestValidatePINLongitudesAdmitidas comprueba que un PIN numerico de la
// longitud exacta se acepta tanto con 6 como con 8 digitos.
func TestValidatePINLongitudesAdmitidas(t *testing.T) {
	cases := []struct {
		name   string
		length int
		pin    string
	}{
		{"6 digitos", 6, "123456"},
		{"8 digitos", 8, "87654321"},
		{"7 digitos", 7, "1234567"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Nil(t, ValidatePIN(tc.pin, tc.length))
		})
	}
}

// TestValidatePINRechazaLongitudesDistintas comprueba que un PIN de otra
// longitud se rechaza y que el mensaje dice la longitud esperada real.
func TestValidatePINRechazaLongitudesDistintas(t *testing.T) {
	err := ValidatePIN("123456", 8)
	require.NotNil(t, err)
	require.Equal(t, contract.ErrValidation, err.Code)
	require.Contains(t, err.Message, "8 digitos")
	require.Contains(t, err.Details, "pin")

	err = ValidatePIN("87654321", 6)
	require.NotNil(t, err)
	require.Equal(t, contract.ErrValidation, err.Code)
	require.Contains(t, err.Message, "6 digitos")
}

// TestValidatePINRechazaNoNumerico comprueba que un PIN con letras se
// rechaza como error de validacion.
func TestValidatePINRechazaNoNumerico(t *testing.T) {
	err := ValidatePIN("12a456", 6)
	require.NotNil(t, err)
	require.Equal(t, contract.ErrValidation, err.Code)
	require.Contains(t, err.Details, "pin")
}

// TestValidatePINLengthRango comprueba que solo se admiten longitudes entre
// 6 y 8 digitos.
func TestValidatePINLengthRango(t *testing.T) {
	for _, length := range []int{PINLengthMin, 7, PINLengthMax} {
		require.NoError(t, ValidatePINLength(length))
	}

	for _, length := range []int{0, 5, 9, 12, -1} {
		err := ValidatePINLength(length)
		require.Error(t, err, "la longitud %d deberia rechazarse", length)
		require.Contains(t, err.Error(), "entre 6 y 8")
	}
}
