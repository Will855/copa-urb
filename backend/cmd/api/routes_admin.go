package main

import (
	"github.com/go-chi/chi/v5"

	fixturehttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/fixture"
	rosteradminhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/roster"
	tournamenthttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/tournament"
	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	newshttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/news"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

// mountAdmin monta la administracion del torneo, del calendario y de las
// noticias. Todo el grupo exige un access token valido; el rol ADMIN lo
// verifica cada modulo (RequireRole) porque ya esta en su RegisterRoutes.
//
// Rutas resultantes:
//
//	POST   /api/v1/admin/tournaments
//	GET    /api/v1/admin/tournaments
//	GET    /api/v1/admin/tournaments/{id}
//	PATCH  /api/v1/admin/tournaments/{id}/config
//	POST   /api/v1/admin/tournaments/{id}/matches
//	POST   /api/v1/admin/tournaments/{id}/matches/round-robin
//	GET    /api/v1/admin/tournaments/{id}/matches
//	PATCH  /api/v1/admin/matches/{matchId}/override
//	GET    /api/v1/admin/matches/{matchId}
//	POST   /api/v1/admin/tournaments/{id}/invitations
//	GET    /api/v1/admin/tournaments/{id}/invitations
//	POST   /api/v1/admin/news
//	PATCH  /api/v1/admin/news/{newsId}
//	DELETE /api/v1/admin/news/{newsId}
func mountAdmin(r chi.Router, api chi.Router, cfg *config.Config, deps *Deps) {
	// Rutas relativas: se montan bajo /api/v1/admin con Authenticate. Los
	// handlers de tournament, fixture y roster aplican su propio
	// RequireRole(ADMIN).
	api.Route("/admin", func(admin chi.Router) {
		admin.Use(middleware.Authenticate(deps.Tokens))
		tournamenthttp.RegisterRoutes(admin, deps.Tournament)
		fixturehttp.RegisterRoutes(admin, deps.Fixture)
		rosteradminhttp.RegisterRoutes(admin, deps.RosterAdmin)
	})

	// news registra rutas absolutas: van sobre el router raiz.
	newshttp.RegisterAdminRoutes(
		r.With(publicRateLimit(cfg, deps), middleware.Authenticate(deps.Tokens)),
		deps.News,
	)
}
