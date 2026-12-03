package idgen

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

// Generator produce identificadores para el sistema.
type Generator interface {
	// UUID genera un UUID v4.
	UUID() (string, error)
	// InvitationToken genera un token de invitacion legible: INV-<SLUG>-<RAND>.
	InvitationToken(slug string) (string, error)
	// AccessCode genera un codigo de acceso de equipo legible.
	AccessCode() (string, error)
	// MutationID genera un UUID v4 para client_mutation_id.
	MutationID() (string, error)
}

type generator struct{}

// New devuelve el generador por defecto basado en crypto/rand.
func New() Generator { return generator{} }

// UUID genera un UUID version 4 aleatorio.
func (generator) UUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("idgen: fallo crypto/rand: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// InvitationToken genera un token de invitacion legible y unico.
//
// Formato: INV-<SLUG_UPPER_SANITIZADO>-<8 HEX>. El slug permite que el
// capitan identifique su urbanizacion de un vistazo, y el hex garantiza
// unicidad y~
func (generator) InvitationToken(slug string) (string, error) {
	suffix, err := randomHex(4)
	if err != nil {
		return "", err
	}
	prefix := sanitizeSlug(slug)
	if prefix == "" {
		prefix = "TORNEO"
	}
	return fmt.Sprintf("INV-%s-%s", prefix, suffix), nil
}

// AccessCode genera un codigo de acceso de equipo legible y unico.
func (generator) AccessCode() (string, error) {
	return randomHex(4)
}

// MutationID genera un identificador de mutacion para idempotencia offline.
func (generator) MutationID() (string, error) { return g.UUID() }

var g Generator = New()

// randomHex devuelve n bytes aleatorios en hexadecimal mayusculo.
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("idgen: fallo crypto/rand: %w", err)
	}
	return strings.ToUpper(hex.EncodeToString(b)), nil
}

// sanitizeSlug convierte un slug en un fragmento seguro para tokens.
func sanitizeSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch {
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}
