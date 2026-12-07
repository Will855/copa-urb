package tournament

import (
	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// RegisterRoutes monta los endpoints de administracion de torneos.
//
// El router recibido debe ser el grupo /api/v1/admin: las rutas se registran
// relativas a ese prefijo. Todos exigen rol ADMIN.
//
// La autenticacion se aplica aqui solo si el handler tiene un TokenService:
// si el router padre ya autentica, se omite para no exigir el token dos
// veces.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		if h.tokens != nil {
			r.Use(middleware.Authenticate(h.tokens))
		}
		r.Use(middleware.RequireRole(contract.RoleAdmin))

		r.Post("/tournaments", h.Create)
		r.Patch("/tournaments/{id}/config", h.UpdateConfig)
		r.Get("/tournaments", h.List)
		r.Get("/tournaments/{id}", h.GetByID)
	})
}

// RegisterPublicRoutes monta la vista publica de la configuracion.
//
// GET /api/v1/tournaments/:slug devuelve las reglas vigentes del torneo
// (tiempos, faltas, tarjetas y orden de desempates). No exige autenticacion.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/tournaments/{slug}", h.GetBySlug)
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

// invalidSlug construye el error de slug ausente.
func invalidSlug() *contract.AppError {
	return contract.Validation("falta el slug del torneo", map[string]any{
		"field": "slug",
	})
}
