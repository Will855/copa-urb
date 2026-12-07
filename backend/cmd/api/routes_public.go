package main

import (
	"github.com/go-chi/chi/v5"

	tournamenthttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/tournament"
	fixturepubhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/fixture"
	newshttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/news"
	standingshttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/standings"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

// mountPublic monta las vistas de lectura, sin autenticacion.
//
// Rutas resultantes:
//
//	GET /api/v1/tournaments/{slug}
//	GET /api/v1/tournaments/{slug}/standings
//	GET /api/v1/tournaments/{slug}/players
//	GET /api/v1/tournaments/{slug}/players/{playerId}/events
//	GET /api/v1/tournaments/{slug}/awards
//	GET /api/v1/tournaments/{slug}/matches
//	GET /api/v1/tournaments/{slug}/matches/{matchId}
//	GET /api/v1/news
//	GET /api/v1/home
//	GET /api/v1/time
func mountPublic(r chi.Router, api chi.Router, cfg *config.Config, deps *Deps) {
	// Rutas relativas al grupo /api/v1 (ya tiene el rate limit publico).
	standingshttp.RegisterRoutes(api, deps.Standings)
	tournamenthttp.RegisterPublicRoutes(api, deps.Tournament)
	fixturepubhttp.RegisterRoutes(api, deps.PublicFixture)

	// El modulo news registra rutas absolutas: se montan sobre el router
	// raiz replicando el rate limit de /api/v1.
	newshttp.RegisterPublicRoutes(r.With(publicRateLimit(cfg, deps)), deps.News)
}
