package config

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// setBaseEnv define las variables minimas que exige Load().
func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", "secreto-de-prueba-de-al-menos-32-caracteres")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/copaurb")
}

// TestLoadCaptainPINLengthPorDefecto comprueba que, sin configurar nada, el
// PIN sigue teniendo 6 digitos: nada cambia por defecto.
func TestLoadCaptainPINLengthPorDefecto(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("CAPTAIN_PIN_LENGTH", "")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, 6, cfg.CaptainPINLength)
}

// TestLoadCaptainPINLengthConfigurado comprueba que CAPTAIN_PIN_LENGTH se
// respeta cuando es valido.
func TestLoadCaptainPINLengthConfigurado(t *testing.T) {
	for _, length := range []int{6, 7, 8} {
		setBaseEnv(t)
		t.Setenv("CAPTAIN_PIN_LENGTH", strconv.Itoa(length))

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, length, cfg.CaptainPINLength)
	}
}

// TestLoadCaptainPINLengthInvalido comprueba que un valor no numerico o fuera
// de rango hace fallar la carga con un error claro (y sin panic).
func TestLoadCaptainPINLengthInvalido(t *testing.T) {
	cases := []string{"ocho", "6.5", "5", "9", "-1", "abc123"}

	for _, value := range cases {
		setBaseEnv(t)
		t.Setenv("CAPTAIN_PIN_LENGTH", value)

		cfg, err := Load()
		require.Error(t, err, "el valor %q deberia rechazarse", value)
		require.Nil(t, cfg)
		require.True(t, strings.Contains(err.Error(), "CAPTAIN_PIN_LENGTH"),
			"el mensaje debe nombrar la variable: %v", err)
	}
}
