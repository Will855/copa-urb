package middleware

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/platform/logger"
)

// statusRecorder captura el status HTTP y el tamano de la respuesta para
// poder registrarlos.
//
// Implementa http.Hijacker y http.Flusher delegando en el ResponseWriter
// envuelto: sin esto, el handshake de WebSocket falla con
// "ResponseWriter does not implement http.Hijacker" y el middleware de
// logging rompe todas las salas WS.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// Hijack expone la conexion subyacente para el upgrade a WebSocket.
func (s *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := s.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("middleware: el ResponseWriter no soporta Hijack")
	}
	return h.Hijack()
}

// Flush permite el streaming de respuestas (SSE, descargas grandes).
func (s *statusRecorder) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap devuelve el ResponseWriter original.
//
// net/http y chi lo usan para recuperar interfaces opcionales que el wrapper
// no expone explicitamente.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Logging registra cada peticion en JSON con request_id, ruta, status y
// latencia. Es la base de la observabilidad del sistema.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 0}

		next.ServeHTTP(rec, r)

		if rec.status == 0 {
			rec.status = http.StatusOK
		}

		log := logger.FromContext(r.Context())
		log.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"bytes", rec.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote_addr", clientIP(r),
		)
	})
}
