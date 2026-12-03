package captain

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argon2Params son los parametros de Argon2id usados para el PIN.
//
// El PIN del capitan es un secreto de 6 digitos: Argon2id con memoria alta
// lo protege frente a fuerza bruta sin encarecer el login.
type argon2Params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  uint32
	keyLength   uint32
}

// defaultArgon2Params son los parametros por defecto de Argon2id.
var defaultArgon2Params = argon2Params{
	memory:      64 * 1024,
	iterations:  1,
	parallelism: 4,
	saltLength:  16,
	keyLength:   32,
}

// Argon2Hasher implementa ports.PasswordHasher para el PIN del capitan.
//
// Es la implementacion por defecto del modulo roster (Argon2id). Si el
// modulo `auth` expone su propio ports.PasswordHasher, puede inyectarse en
// su lugar: el caso de uso solo depende del puerto.
type Argon2Hasher struct {
	params argon2Params
}

// NewArgon2Hasher crea un hasher con los parametros por defecto.
func NewArgon2Hasher() *Argon2Hasher {
	return &Argon2Hasher{params: defaultArgon2Params}
}

// Hash produce un hash Argon2id con salt aleatorio, en formato PHC.
func (h *Argon2Hasher) Hash(value string) (string, error) {
	salt := make([]byte, h.params.saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("captain: no se pudo generar el salt: %w", err)
	}
	key := argon2.IDKey([]byte(value), salt, h.params.iterations, h.params.memory, h.params.parallelism, h.params.keyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, h.params.memory, h.params.iterations, h.params.parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// Verify compara un valor contra su hash Argon2id.
//
// Los parametros se leen del propio hash: asi un hash generado con otros
// parametros sigue verificandose correctamente.
func (h *Argon2Hasher) Verify(hash, value string) bool {
	salt, key, params, err := decodeArgon2Hash(hash)
	if err != nil {
		return false
	}
	expected := argon2.IDKey([]byte(value), salt, params.iterations, params.memory, params.parallelism, uint32(len(key)))
	return subtle.ConstantTimeCompare(expected, key) == 1
}

// decodeArgon2Hash extrae salt, clave y parametros de un hash en formato PHC.
func decodeArgon2Hash(hash string) ([]byte, []byte, argon2Params, error) {
	parts := strings.Split(hash, "$")
	// Formato PHC: ["", "argon2id", "v=19", "m=...,t=...,p=...", salt, key]
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return nil, nil, argon2Params{}, errors.New("captain: hash argon2id mal formado")
	}

	params := defaultArgon2Params
	for _, pair := range strings.Split(parts[3], ",") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			continue
		}
		n, err := strconv.ParseUint(kv[1], 10, 32)
		if err != nil {
			continue
		}
		switch kv[0] {
		case "m":
			params.memory = uint32(n)
		case "t":
			params.iterations = uint32(n)
		case "p":
			params.parallelism = uint8(n)
		}
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, argon2Params{}, fmt.Errorf("captain: salt invalido: %w", err)
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, argon2Params{}, fmt.Errorf("captain: clave invalida: %w", err)
	}
	return salt, key, params, nil
}
