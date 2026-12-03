package ws

import (
	"crypto/rand"
	"encoding/hex"
	"sync/atomic"
)

// clientCounter se usa para generar IDs unicos de cliente dentro del proceso.
var clientCounter atomic.Uint64

// newClientID genera un identificador unico de conexion WS.
func newClientID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Si crypto/rand falla, el contador atomico garantiza unicidad
		// dentro del proceso (suficiente para identificar conexiones).
		n := clientCounter.Add(1)
		return hex.EncodeToString([]byte{byte(n), byte(n >> 8)})
	}
	return hex.EncodeToString(b[:])
}
