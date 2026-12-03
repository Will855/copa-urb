package standings

import "github.com/go-chi/chi/v5"

// RegisterRoutes monta las vistas publicas de standings en el router.
//
// Se registran bajo el prefijo /api/v1, por lo que las rutas son relativas:
// /tournaments/{slug}/standings, /tournaments/{slug}/players y
// /tournaments/{slug}/awards.
//
// No requieren autenticacion: son las vistas del portal publico.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Get("/tournaments/{slug}/standings", h.Standings)
	r.Get("/tournaments/{slug}/players", h.Players)
	r.Get("/tournaments/{slug}/awards", h.Awards)
}
