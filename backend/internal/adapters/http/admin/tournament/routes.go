package tournament

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
)

// RegisterRoutes monta los endpoints de administracion de torneos.
//
// El router recibido debe ser el grupo /api/v1/admin: las rutas se registran
// relativas a ese prefijo.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireRole(contract.RoleAdmin))

		r.Post("/tournaments", h.Create)
		r.Patch("/tournaments/{id}/config", h.UpdateConfig)
		r.Get("/tournaments", h.List)
		r.Get("/tournaments/{id}", h.GetByID)
	})
}

// domainStatus convierte un texto de estado en el tipo del dominio.
//
// Devuelve "" si el valor no pertenece al catalogo.
func domainStatus(raw string) domain.Status {
	s := domain.Status(raw)
	if !s.Valid() {
		return ""
	}
	return s
}

// invalidTournamentID construye el error de identificador ausente.
func invalidTournamentID() *contract.AppError {
	return contract.Validation("falta el identificador del torneo", map[string]any{
		"field": "id",
	})
}

// notImplemented responde cuando aun no hay implementacion de una ruta.
func notImplemented(w http.ResponseWriter, r *http.Request) {
	respond.Error(w, r, contract.NotFound("el recurso no existe"))
}
