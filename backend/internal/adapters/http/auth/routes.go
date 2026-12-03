package auth

import "github.com/go-chi/chi/v5"

// BasePath es el prefijo de la API v1.
const BasePath = "/api/v1"

// tokenType es el tipo de token que se devuelve en las respuestas.
const tokenType = "Bearer"

// RegisterRoutes monta los endpoints de autenticacion.
//
// Se registran sobre el router raiz, bajo el prefijo /api/v1:
//
//	POST /api/v1/auth/login
//	POST /api/v1/auth/refresh
//	POST /api/v1/auth/captain/login
//
// Los tres son publicos: el rate limiting anti fuerza bruta lo aplica el
// integrador (middleware.RateLimitByIPAndPath).
//
// NOTA DE INTEGRACION: el modulo `roster` tambien registra un
// POST .../auth/captain/login (ver internal/adapters/http/captain/routes.go).
// Ambos endpoints no pueden montarse sobre el mismo router: elige uno.
// Este modulo cubre el contrato completo de auth (login, refresh y login
// de capitan) con una unica implementacion de las reglas de credenciales.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route(BasePath+"/auth", func(r chi.Router) {
		r.Post("/login", h.Login)
		r.Post("/refresh", h.Refresh)
		r.Post("/captain/login", h.CaptainLogin)
	})
}

// RegisterAuthRoutes monta los endpoints de autenticacion SIN prefijo.
//
// Util cuando el integrador ya ha creado el grupo /api/v1/auth, por
// ejemplo:
//
//	r.Route("/api/v1/auth", func(r chi.Router) {
//	    authhttp.RegisterAuthRoutes(r, authhttp.NewHandler(...))
//	})
func RegisterAuthRoutes(r chi.Router, h *Handler) {
	r.Post("/login", h.Login)
	r.Post("/refresh", h.Refresh)
	r.Post("/captain/login", h.CaptainLogin)
}

// compile-time check: la firma de RegisterRoutes es la que espera la
// integracion (chi.Router, *Handler).
var _ func(chi.Router, *Handler) = RegisterRoutes
