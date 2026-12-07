package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/health"
	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

// rateLimitWindowSeconds es la ventana del rate limiting (un minuto).
const rateLimitWindowSeconds = 60

// wsPrefix es el prefijo de las salas de WebSocket.
const wsPrefix = "/ws/"

// NewRouter construye el router HTTP de la API.
//
// La cadena de middlewares globales se aplica a todo el trafico HTTP. Las
// salas de WebSocket van FUERA de esa cadena: el middleware de logging
// envuelve el ResponseWriter y un ResponseWriter envuelto no implementa
// http.Hijacker, que es lo que exige el handshake del upgrade.
func NewRouter(ctx context.Context, cfg *config.Config, log *slog.Logger) http.Handler {
	deps, err := buildDeps(ctx, cfg, log)
	if err != nil {
		log.Error("deps_failed", "error", err)
		return errorHandler(err)
	}

	api := buildAPIRouter(cfg, deps)
	ws := buildWSRouter(deps)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, wsPrefix) {
			ws.ServeHTTP(w, r)
			return
		}
		api.ServeHTTP(w, r)
	})
}

// buildAPIRouter construye el router HTTP con la cadena de middlewares
// globales y los modulos montados.
func buildAPIRouter(cfg *config.Config, deps *Deps) chi.Router {
	api := chi.NewRouter()
	api.Use(middleware.RequestID)
	api.Use(middleware.Logging)
	api.Use(middleware.Recoverer)
	api.Use(middleware.CORS(cfg.CORSOrigins))

	// Salud: fuera de /api/v1 y sin rate limiting.
	healthHandler := health.NewHandler(0,
		health.NewPostgresChecker(deps.Pool),
		health.NewRedisChecker(deps.Redis),
	)
	api.Get("/healthz", healthHandler.Liveness)
	api.Get("/readyz", healthHandler.Readiness)

	api.Route("/api/v1", func(v1 chi.Router) {
		v1.Use(middleware.RateLimitByIP(deps.RateLimiter, cfg.RateLimitPublicPerMin, rateLimitWindowSeconds))
		mountModules(api, v1, cfg, deps)
	})

	return api
}

// buildWSRouter construye el router de las salas de WebSocket.
//
// No lleva el middleware de logging (envuelve el ResponseWriter y rompe el
// Hijack del upgrade) ni CORS (el handshake valida el Origin por su cuenta).
func buildWSRouter(deps *Deps) chi.Router {
	ws := chi.NewRouter()
	ws.Use(middleware.RequestID)
	ws.Use(middleware.Recoverer)
	mountWebSockets(ws, deps)
	return ws
}

// mountModules monta los handlers de cada modulo de dominio.
//
// `r` es el router raiz y `api` el sub-router de /api/v1: algunos modulos
// registran rutas relativas (se montan en api) y otros rutas absolutas con
// el prefijo /api/v1 ya incluido (se montan en r con los mismos
// middlewares).
func mountModules(r chi.Router, api chi.Router, cfg *config.Config, deps *Deps) {
	mountPublic(r, api, cfg, deps)
	mountAuth(r, api, cfg, deps)
	mountAdmin(r, api, cfg, deps)
	mountMesa(r, cfg, deps)
}

// publicRateLimit es la cadena equivalente a la de /api/v1, para los modulos
// que registran rutas absolutas sobre el router raiz.
func publicRateLimit(cfg *config.Config, deps *Deps) func(http.Handler) http.Handler {
	return middleware.RateLimitByIP(deps.RateLimiter, cfg.RateLimitPublicPerMin, rateLimitWindowSeconds)
}

// authRateLimit es el limite anti fuerza bruta de los endpoints sensibles.
func authRateLimit(cfg *config.Config, deps *Deps) func(http.Handler) http.Handler {
	return middleware.RateLimitByIPAndPath(deps.RateLimiter, cfg.RateLimitAuthPerMin, rateLimitWindowSeconds)
}

// errorHandler devuelve un handler que responde 503 cuando el arranque de
// dependencias falla. Evita que el proceso acepte trafico sin base de datos.
func errorHandler(err error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	})
}
