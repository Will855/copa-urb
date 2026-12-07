package auth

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

// Formato del hash Argon2id (PHC string format), compatible con el que
// genera el modulo `roster` para `captain_pin_hash`:
//
//	$argon2id$v=19$m=65536,t=1,p=4$<salt base64>$<hash base64>
//
// El salt y el hash se codifican en base64 SIN padding (RawStdEncoding),
// de modo que un mismo PIN produce siempre un hash verificable por
// cualquiera de los dos modulos.
const (
	argon2Algorithm  = "argon2id"
	argon2SaltLength = 16
	argon2KeyLength  = 32
)

// argon2Params son los parametros de coste de Argon2id.
type argon2Params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  uint32
	keyLength   uint32
}

// defaultArgon2Params son los parametros por defecto.
//
// m=64 MiB con t=1 y p=4 es el perfil recomendado para credenciales de
// baja entropia (PIN de 6 digitos) sin hacer el login inusable.
var defaultArgon2Params = argon2Params{
	memory:      64 * 1024,
	iterations:  1,
	parallelism: 4,
	saltLength:  argon2SaltLength,
	keyLength:   argon2KeyLength,
}

// Argon2Hasher implementa ports.PasswordHasher con Argon2id.
//
// Es la implementacion por defecto del modulo auth. El modulo `roster`
// produce los `captain_pin_hash` con el mismo formato, de modo que ambos
// verificadores son intercambiables.
type Argon2Hasher struct {
	params argon2Params
}

// NewArgon2Hasher crea un hasher con los parametros por defecto.
func NewArgon2Hasher() *Argon2Hasher {
	return &Argon2Hasher{params: defaultArgon2Params}
}

// NewArgon2HasherWithParams crea un hasher con parametros explicitos.
//
// Los parametros vienen de la configuracion (ARGON_MEMORY, ARGON_TIME,
// ARGON_THREADS, ARGON_KEYLEN) para poder endurecerlos sin recompilar.
func NewArgon2HasherWithParams(memory uint32, iterations uint32, parallelism uint8, keyLength uint32) *Argon2Hasher {
	params := defaultArgon2Params
	if memory > 0 {
		params.memory = memory
	}
	if iterations > 0 {
		params.iterations = iterations
	}
	if parallelism > 0 {
		params.parallelism = parallelism
	}
	if keyLength > 0 {
		params.keyLength = keyLength
	}
	return &Argon2Hasher{params: params}
}

// Hash produce un hash Argon2id con salt aleatorio.
//
// Mismo valor -> mismo hash nunca (el salt es aleatorio), pero el formato
// es estable: lo que se verifica es siempre el hash completo.
func (h *Argon2Hasher) Hash(value string) (string, error) {
	salt := make([]byte, h.params.saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: no se pudo generar el salt: %w", err)
	}
	key := argon2.IDKey([]byte(value), salt, h.params.iterations, h.params.memory, h.params.parallelism, h.params.keyLength)
	return fmt.Sprintf("$%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2Algorithm, argon2.Version, h.params.memory, h.params.iterations, h.params.parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// Verify compara un valor contra su hash Argon2id.
//
// Los parametros se leen del propio hash: asi un hash generado con otros
// parametros (por ejemplo por el modulo roster) sigue verificandose.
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
	if len(parts) != 6 || parts[0] != "" || parts[1] != argon2Algorithm {
		return nil, nil, argon2Params{}, errors.New("auth: hash argon2id mal formado")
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
		return nil, nil, argon2Params{}, fmt.Errorf("auth: salt argon2id invalido: %w", err)
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, argon2Params{}, fmt.Errorf("auth: hash argon2id invalido: %w", err)
	}
	return salt, key, params, nil
}
