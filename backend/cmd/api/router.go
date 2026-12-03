package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/health"
	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/adapters/redis"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Deps agrupa las dependencias de infraestructura que el router necesita
// para montar los middlewares globales y los endpoints de salud.
type Deps struct {
	Pool        *postgres.Pool
	Redis       *redis.Client
	Tokens      ports.TokenService
	RateLimiter ports.RateLimiter
}

// NewRouter construye el router HTTP de la API.
//
// La cadena de middlewares globales se aplica a todo /api/v1. Los modulos se
// montan en mountModules (integracion).
func NewRouter(ctx context.Context, cfg *config.Config, log *slog.Logger) http.Handler {
	deps, err := buildDeps(ctx, cfg)
	if err != nil {
		log.Error("deps_failed", "error", err)
		return errorHandler(err)
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(middleware.Recoverer)
	r.Use(middleware.CORS(cfg.CORSOrigins))

	// Salud: fuera de /api/v1 y sin rate limiting.
	healthHandler := health.NewHandler(0,
		health.NewPostgresChecker(deps.Pool),
		health.NewRedisChecker(deps.Redis),
	)
	r.Get("/healthz", healthHandler.Liveness)
	r.Get("/readyz", healthHandler.Readiness)

	r.Route("/api/v1", func(api chi.Router) {
		api.Use(middleware.RateLimitByIP(deps.RateLimiter, cfg.RateLimitPublicPerMin, 60))
		mountModules(api, cfg, deps, log)
	})

	return r
}

// mountModules monta los handlers de cada modulo de dominio.
//
// PENDIENTE (fase de integracion): registrar aqui los RegisterRoutes de cada
// modulo, con sus middlewares de autenticacion y autorizacion por grupo.
func mountModules(api chi.Router, cfg *config.Config, deps *Deps, log *slog.Logger) {
	// Ejemplo del patron de montaje:
	//
	// api.Group(func(public chi.Router) {
	//     publicnews.RegisterRoutes(public, newsHandler)
	//     standingshttp.RegisterRoutes(public, standingsHandler)
	// })
	//
	// api.Group(func(admin chi.Router) {
	//     admin.Use(middleware.Authenticate(deps.Tokens))
	//     admin.Use(middleware.RequireRole(contract.RoleAdmin))
	//     tournamenthttp.RegisterRoutes(admin, tournamentHandler)
	// })
	_ = cfg
	_ = deps
	_ = log
}

// buildDeps construye las dependencias de infraestructura.
func buildDeps(ctx context.Context, cfg *config.Config) (*Deps, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	rdb, err := redis.NewClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		pool.Close()
		return nil, err
	}

	return &Deps{
		Pool:        pool,
		Redis:       rdb,
		RateLimiter: redis.NewRateLimiter(rdb.Raw()),
	}, nil
}

// errorHandler devuelve un handler que responde 500 cuando el arranque de
// dependencias falla. Evita que el proceso acepte trafico sin base de datos.
func errorHandler(err error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	})
}
