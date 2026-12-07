package mesa

import (
	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// RegisterRoutes monta los endpoints de la mesa tecnica.
//
// Los endpoints exigen rol REFEREE o ADMIN (arbitro o admin del torneo).
// El rol de operador (CLOCK/EVENTS) viaja en el cuerpo y se valida en el
// dominio: son dos cosas distintas.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/api/v1/mesa", func(r chi.Router) {
		r.Use(middleware.RequireRole(contract.RoleReferee, contract.RoleAdmin))

		r.Post("/matches/{matchId}/claim", h.Claim)
		r.Post("/matches/{matchId}/clock", h.Clock)
		r.Post("/matches/{matchId}/events", h.AddEvent)
		r.Post("/matches/{matchId}/events/{eventId}/undo", h.UndoEvent)
		r.Post("/matches/{matchId}/sync", h.Sync)
	})
}
