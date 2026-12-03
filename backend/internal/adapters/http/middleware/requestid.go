package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/copaurb/futsalpro/backend/internal/platform/logger"
)

type requestIDKey struct{}

// RequestID asigna un identificador unico a cada peticion y lo adjunta al
// contexto y a la respuesta. Permite correlacionar logs y errores.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)

		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		ctx = logger.WithRequestID(ctx, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFrom extrae el request id del contexto.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
