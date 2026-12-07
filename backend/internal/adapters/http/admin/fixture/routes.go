package fixture

import (
	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/go-chi/chi/v5"
)

// Deps son las dependencias del handler de administracion de partidos.
type Deps struct {
	// Service es el caso de uso del calendario (obligatorio).
	Service MatchService
}

// RegisterRoutes monta las rutas de administracion del calendario.
//
// Las rutas se registran RELATIVAS al router recibido: el integrador debe
// montarlas sobre el grupo de administracion, por ejemplo
//
//	r.Route("/api/v1/admin", func(r chi.Router) {
//	    fixturehttp.RegisterRoutes(r, fixturehttp.NewHandler(fixturehttp.Deps{...}))
//	})
//
// Todos los endpoints exigen rol ADMIN.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireRole(contract.RoleAdmin))

		r.Post("/tournaments/{id}/matches", h.CreateMatch)
		r.Post("/tournaments/{id}/matches/round-robin", h.GenerateRoundRobin)
		r.Get("/tournaments/{id}/matches", h.ListMatches)
		r.Patch("/matches/{matchId}/override", h.OverrideMatch)
		r.Get("/matches/{matchId}", h.GetMatchDetail)
	})
}

// RegisterAdminRoutes monta las rutas con el prefijo /api/v1/admin.
//
// Es una comodidad para el integrador cuando el router recibido es el raiz.
func RegisterAdminRoutes(r chi.Router, h *Handler) {
	r.Route("/api/v1/admin", func(sub chi.Router) {
		RegisterRoutes(sub, h)
	})
}
