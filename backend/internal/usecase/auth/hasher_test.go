package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestArgon2HashNoEsElOriginal comprueba que el hash nunca coincide con el
// valor original y que tiene el formato PHC esperado.
func TestArgon2HashNoEsElOriginal(t *testing.T) {
	h := NewArgon2Hasher()

	hash, err := h.Hash("clave-secreta")
	require.NoError(t, err)
	require.NotEqual(t, "clave-secreta", hash)
	require.NotContains(t, hash, "clave-secreta")

	// Formato: $argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>
	parts := strings.Split(hash, "$")
	require.Len(t, parts, 6)
	require.Equal(t, "", parts[0])
	require.Equal(t, "argon2id", parts[1])
	require.Equal(t, "v=19", parts[2])
	require.Equal(t, "m=65536,t=1,p=4", parts[3])
	require.NotEmpty(t, parts[4])
	require.NotEmpty(t, parts[5])
}

// TestArgon2Verify comprueba la verificacion con el valor correcto e
// incorrecto, y que el salt aleatorio produce hashes distintos.
func TestArgon2Verify(t *testing.T) {
	h := NewArgon2Hasher()

	hash, err := h.Hash("clave-secreta")
	require.NoError(t, err)

	require.True(t, h.Verify(hash, "clave-secreta"))
	require.False(t, h.Verify(hash, "otra-clave"))
	require.False(t, h.Verify(hash, ""))
	require.False(t, h.Verify("no-es-un-hash", "clave-secreta"))

	other, err := h.Hash("clave-secreta")
	require.NoError(t, err)
	require.NotEqual(t, hash, other, "el salt debe ser aleatorio en cada hash")
	require.True(t, h.Verify(other, "clave-secreta"))
}

// TestArgon2VerifyPINNumerico comprueba el caso de uso del PIN de 6
// digitos del capitan.
func TestArgon2VerifyPINNumerico(t *testing.T) {
	h := NewArgon2Hasher()

	hash, err := h.Hash("123456")
	require.NoError(t, err)
	require.True(t, h.Verify(hash, "123456"))
	require.False(t, h.Verify(hash, "123457"))
}

// TestArgon2VerifyConParametrosDistintos comprueba que un hash generado
// con otros parametros (por ejemplo por el modulo roster) tambien
// verifica: los parametros se leen del propio hash.
func TestArgon2VerifyConParametrosDistintos(t *testing.T) {
	h := NewArgon2Hasher()

	// Hash con parametros distintos a los por defecto.
	other := NewArgon2HasherWithParams(32*1024, 2, 1, 16)
	hash, err := other.Hash("pin-1234")
	require.NoError(t, err)

	require.True(t, h.Verify(hash, "pin-1234"))
	require.False(t, h.Verify(hash, "pin-4321"))
}
