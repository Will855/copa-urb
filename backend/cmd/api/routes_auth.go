package main

import (
	"github.com/go-chi/chi/v5"

	authhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/auth"
	captainhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/captain"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

// mountAuth monta las credenciales y el flujo de capitan.
//
// Rutas resultantes:
//
//	POST /api/v1/auth/login           (publico, rate limit anti fuerza bruta)
//	POST /api/v1/auth/refresh         (publico)
//	POST /api/v1/auth/captain/login   (publico, rate limit anti fuerza bruta)
//	POST /api/v1/invitations/redeem   (publico, rate limit anti fuerza bruta)
//	GET  /api/v1/captain/team         (CAPTAIN | ADMIN)
//	POST /api/v1/captain/players      (CAPTAIN | ADMIN)
//	PATCH/DELETE /api/v1/captain/players/{playerId}
//
// El login de capitan lo sirve SOLO el modulo auth (cubre el contrato
// completo de credenciales). El RegisterRoutes de captain registra esa misma
// ruta de forma relativa, asi que se omite con un decorador de rutas en vez
// de tocar el modulo.
func mountAuth(r chi.Router, api chi.Router, cfg *config.Config, deps *Deps) {
	authLimit := authRateLimit(cfg, deps)

	// auth registra rutas relativas: se montan bajo /api/v1/auth.
	r.With(publicRateLimit(cfg, deps)).Route("/api/v1/auth", func(ar chi.Router) {
		decorated := newRouteDecorator(ar).
			wrapPost("/login", authLimit).
			wrapPost("/captain/login", authLimit)
		authhttp.RegisterAuthRoutes(decorated, deps.Auth)
	})

	// captain registra rutas relativas al grupo /api/v1. Su grupo protegido
	// ya aplica Authenticate + RequireRole internamente (recibe Tokens).
	decorated := newRouteDecorator(api).
		skipPost("/auth/captain/login").
		wrapPost("/invitations/redeem", authLimit)
	captainhttp.RegisterRoutes(decorated, deps.Captain)
}
