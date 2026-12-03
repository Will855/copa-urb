package middleware

import (
	"net/http"
	"strconv"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// RateLimit aplica un limite de peticiones por clave.
//
// En endpoints publicos la clave es la IP. En endpoints sensibles de
// autenticacion la clave combina IP y recurso para no bloquear a usuarios
// legitimos del mismo rango.
func RateLimit(limiter ports.RateLimiter, limit int, windowSeconds int, keyFn func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFn(r)

			allowed, err := limiter.Allow(r.Context(), key, limit, windowSeconds)
			if err != nil {
				// Si Redis falla, no se bloquea al usuario: se permite pasar.
				next.ServeHTTP(w, r)
				return
			}
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(windowSeconds))
				respond.Error(w, r, contract.New(contract.ErrRateLimited,
					"demasiadas peticiones, intentelo de nuevo mas tarde"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimitByIP limita por direccion IP.
func RateLimitByIP(limiter ports.RateLimiter, limit int, windowSeconds int) func(http.Handler) http.Handler {
	return RateLimit(limiter, limit, windowSeconds, func(r *http.Request) string {
		return "ip:" + clientIP(r)
	})
}

// RateLimitByIPAndPath limita por IP y ruta (para endpoints de login).
func RateLimitByIPAndPath(limiter ports.RateLimiter, limit int, windowSeconds int) func(http.Handler) http.Handler {
	return RateLimit(limiter, limit, windowSeconds, func(r *http.Request) string {
		return "ip:" + clientIP(r) + "|path:" + r.URL.Path
	})
}
