// Package health expone los endpoints de liveness y readiness.
//
// /healthz responde siempre que el proceso esta vivo (no toca dependencias).
// /readyz verifica que Postgres y Redis responden: el reverse proxy deja de
// enviar trafico si falla.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/platform/logger"
)

// Checker verifica una dependencia de infraestructura.
type Checker interface {
	// Name identifica la dependencia en la respuesta.
	Name() string
	// Check devuelve nil si la dependencia esta sana.
	Check(ctx context.Context) error
}

// Handler expone los endpoints de salud.
type Handler struct {
	checkers []Checker
	timeout  time.Duration
}

// NewHandler crea el handler con los checkers dados.
func NewHandler(timeout time.Duration, checkers ...Checker) *Handler {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Handler{checkers: checkers, timeout: timeout}
}

// Liveness responde 200 si el proceso esta vivo. No consulta dependencias:
// un fallo de base de datos no debe reiniciar el contenedor.
func (h *Handler) Liveness(w http.ResponseWriter, r *http.Request) {
	respond.OK(w, r, map[string]any{"status": "ok"})
}

// Readiness verifica cada dependencia y responde 503 si alguna falla.
func (h *Handler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	checks := make(map[string]any, len(h.checkers))
	healthy := true

	for _, c := range h.checkers {
		if err := c.Check(ctx); err != nil {
			healthy = false
			checks[c.Name()] = map[string]any{"status": "down"}
			logger.FromContext(r.Context()).Error("readiness_check_failed",
				"dependency", c.Name(), "error", err)
			continue
		}
		checks[c.Name()] = map[string]any{"status": "up"}
	}

	if !healthy {
		respond.Status(w, r, http.StatusServiceUnavailable,
			map[string]any{"status": "degraded", "checks": checks})
		return
	}
	respond.OK(w, r, map[string]any{"status": "ok", "checks": checks})
}
