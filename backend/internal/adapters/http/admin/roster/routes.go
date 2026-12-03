package roster

import (
	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/roster"
)

// Deps son las dependencias del handler de invitaciones.
type Deps struct {
	// Service orquesta los casos de uso de invitaciones del modulo.
	Service *uc.Service
}

// Handler expone los endpoints de administracion de invitaciones.
//
// No contiene logica de negocio: traduce HTTP <-> caso de uso.
type Handler struct {
	service *uc.Service
}

// NewHandler crea el handler de administracion de invitaciones.
func NewHandler(deps Deps) *Handler {
	return &Handler{service: deps.Service}
}

// RegisterRoutes monta los endpoints de administracion de invitaciones.
//
// El router recibido debe ser el grupo /api/v1/admin: las rutas se registran
// relativas a ese prefijo y todos los endpoints exigen rol ADMIN.
//
// La autenticacion NO se aplica aqui: el grupo /api/v1/admin ya lleva
// middleware.Authenticate, y exigirlo dos veces seria redundante.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireRole(contract.RoleAdmin))

		r.Post("/tournaments/{id}/invitations", h.GenerateInvitation)
		r.Get("/tournaments/{id}/invitations", h.ListInvitations)
	})
}

// invalidTournamentID construye el error de identificador ausente.
func invalidTournamentID() *contract.AppError {
	return contract.Validation("falta el identificador del torneo", map[string]any{
		"field": "id",
	})
}
