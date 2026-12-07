package main

import (
	"github.com/go-chi/chi/v5"

	mesahttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/mesa"
	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

// mountMesa monta la consola de la mesa tecnica.
//
// Rutas resultantes (todas exigen REFEREE o ADMIN):
//
//	POST /api/v1/mesa/matches/{matchId}/claim
//	POST /api/v1/mesa/matches/{matchId}/clock
//	POST /api/v1/mesa/matches/{matchId}/events
//	POST /api/v1/mesa/matches/{matchId}/events/{eventId}/undo
//	POST /api/v1/mesa/matches/{matchId}/sync
//
// El modulo registra rutas absolutas y ya aplica RequireRole(REFEREE, ADMIN):
// aqui solo se antepone Authenticate.
func mountMesa(r chi.Router, cfg *config.Config, deps *Deps) {
	mesahttp.RegisterRoutes(
		r.With(publicRateLimit(cfg, deps), middleware.Authenticate(deps.Tokens)),
		deps.Mesa,
	)
}
