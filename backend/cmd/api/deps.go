package main

import (
	"context"
	"log/slog"

	"github.com/copaurb/futsalpro/backend/internal/adapters/bridge"
	fixturehttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/fixture"
	rosteradminhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/roster"
	tournamenthttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/admin/tournament"
	authhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/auth"
	captainhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/captain"
	mesahttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/mesa"
	fixturepubhttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/fixture"
	newshttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/news"
	standingshttp "github.com/copaurb/futsalpro/backend/internal/adapters/http/public/standings"
	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	authpg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/auth"
	fixturepg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/fixture"
	matchpg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/match"
	newspg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/news"
	rosterpg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/roster"
	standingspg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/standings"
	tournamentpg "github.com/copaurb/futsalpro/backend/internal/adapters/postgres/tournament"
	"github.com/copaurb/futsalpro/backend/internal/adapters/redis"
	"github.com/copaurb/futsalpro/backend/internal/adapters/ws"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/auth"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
	"github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/copaurb/futsalpro/backend/internal/usecase/mesa"
	"github.com/copaurb/futsalpro/backend/internal/usecase/news"
	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
	rosteruc "github.com/copaurb/futsalpro/backend/internal/usecase/roster"
	"github.com/copaurb/futsalpro/backend/internal/usecase/standings"
	"github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// Deps agrupa todo lo que el router necesita para montar las rutas:
// infraestructura, bus de eventos y handlers HTTP ya construidos.
type Deps struct {
	Pool        *postgres.Pool
	Redis       *redis.Client
	Tokens      ports.TokenService
	RateLimiter ports.RateLimiter
	Hub         *ws.Hub
	Bus         *events.Bus

	Auth       *authhttp.Handler
	Captain    *captainhttp.Handler
	Mesa       *mesahttp.Handler
	Tournament *tournamenthttp.Handler
	Fixture    *fixturehttp.Handler
	News       *newshttp.Handler
	Standings  *standingshttp.Handler
	// RosterAdmin es la administracion de invitaciones (rol ADMIN).
	RosterAdmin *rosteradminhttp.Handler
	// PublicFixture es el calendario publico de partidos (sin auth).
	PublicFixture *fixturepubhttp.Handler
}

// buildDeps construye la infraestructura y cablea los casos de uso.
//
// El DI es manual y explicito: primero los adaptadores de infraestructura,
// luego los repositorios, luego los casos de uso y por ultimo los handlers.
func buildDeps(ctx context.Context, cfg *config.Config, log *slog.Logger) (*Deps, error) {
	infra, err := buildInfra(ctx, cfg)
	if err != nil {
		return nil, err
	}

	clk := clock.New()
	ids := idgen.New()
	txm := postgres.NewTxManager(infra.Pool.Pool)

	// Bus de eventos en memoria + hub de WebSockets suscrito a todos los
	// topics: los modulos publican, el hub enruta a las salas.
	bus := events.NewBus()
	hub := ws.NewHubWithOrigins(cfg.CORSOrigins)
	for _, topic := range []events.Topic{
		events.TopicMatch, events.TopicStandings, events.TopicNews, events.TopicTournament,
	} {
		bus.Subscribe(topic, hub.Publish)
	}

	// --- auth -------------------------------------------------------------
	authRepo := authpg.NewRepository(txm)
	tokens := auth.NewTokenService(
		cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL, authRepo, clk, ids,
	)
	hasher := auth.NewArgon2HasherWithParams(
		cfg.ArgonMemory, cfg.ArgonTime, cfg.ArgonThreads, cfg.ArgonKeyLen,
	)
	authSvc := auth.NewService(authRepo, hasher, tokens, txm, cfg.CaptainPINLength)

	// --- tournament -------------------------------------------------------
	tournamentSvc := tournament.New(tournament.Deps{
		Repo:      tournamentpg.NewRepository(txm),
		Roster:    bridge.NewRosterCounter(txm),
		Publisher: bus,
		Clock:     clk,
	})

	// La sala publica se identifica por slug: se suscribe un puente que
	// traduce el tournament_id de los eventos al slug de la sala.
	publicRoom := bridge.NewPublicRoomBroadcaster(tournamentSvc, hub)
	for _, topic := range []events.Topic{
		events.TopicMatch, events.TopicStandings, events.TopicNews, events.TopicTournament,
	} {
		bus.Subscribe(topic, publicRoom.Publish)
	}

	// --- captain ----------------------------------------------------------
	captainSvc := captain.NewService(
		rosterpg.NewCaptainRepo(txm),
		rosterpg.NewTournamentRules(txm),
		tokens,
		hasher,
		txm,
		ids,
		clk,
		cfg.CaptainPINLength,
	)

	// --- mesa -------------------------------------------------------------
	matchRepo := matchpg.New(txm)
	mesaSvc := mesa.New(mesa.Deps{
		Repository: matchRepo,
		Rules:      bridge.NewMatchRules(tournamentSvc),
		Players:    matchRepo,
		Clock:      clk,
		Publisher:  bus,
		TxManager:  txm,
	})

	// --- fixture ----------------------------------------------------------
	fixtureSvc := fixture.NewService(fixture.Deps{
		Repository: fixturepg.NewRepo(txm),
		TxManager:  txm,
		Clock:      clk,
		Publisher:  bus,
	})

	// --- standings --------------------------------------------------------
	standingsSvc := standings.NewService(standings.Deps{
		Repository: standingspg.NewRepository(txm),
		Cache:      infra.Cache,
		Publisher:  bus,
		Clock:      clk,
		CacheTTL:   cfg.CacheTTL,
	})

	// --- news + public ----------------------------------------------------
	newsSvc := news.NewService(newspg.NewRepository(txm), clk, bus)
	publicSvc := public.NewService(newspg.NewHomeRepository(txm), infra.Cache, clk)
	publicSvc.SubscribeCacheInvalidation(bus)

	// --- roster (invitaciones) --------------------------------------------
	// El limite de invitaciones activas lo aporta el modulo tournament a
	// traves del puerto TournamentCapacityProvider del propio caso de uso.
	rosterSvc := rosteruc.NewService(
		rosterpg.NewInvitationRepo(txm),
		rosterpg.NewTournamentCapacity(txm),
		ids,
		clk,
	)

	log.Info("deps_built", "topics", 4, "modules", 7)

	return &Deps{
		Pool:        infra.Pool,
		Redis:       infra.Redis,
		Tokens:      authSvc,
		RateLimiter: infra.RateLimiter,
		Hub:         hub,
		Bus:         bus,

		Auth: authhttp.NewHandler(authhttp.Deps{
			Service:               authSvc,
			AccessTokenTTLSeconds: int(cfg.AccessTokenTTL.Seconds()),
		}),
		Captain: captainhttp.NewHandler(captainhttp.Deps{
			CaptainService: captainSvc,
			Tokens:         authSvc,
		}),
		Mesa: mesahttp.NewHandler(mesahttp.Deps{Service: mesaSvc}),
		Tournament: tournamenthttp.NewHandler(tournamenthttp.Deps{
			Service: tournamentSvc,
			// Tokens se deja nil a proposito: el grupo /admin ya aplica
			// middleware.Authenticate, y el handler solo exige el rol.
		}),
		Fixture: fixturehttp.NewHandler(fixturehttp.Deps{Service: fixtureSvc}),
		News: newshttp.NewHandler(newshttp.Deps{
			News:   newsSvc,
			Public: publicSvc,
		}),
		Standings: standingshttp.NewHandler(standingshttp.Deps{Service: standingsSvc}),
		RosterAdmin: rosteradminhttp.NewHandler(rosteradminhttp.Deps{
			Service: rosterSvc,
		}),
		PublicFixture: fixturepubhttp.NewHandler(fixturepubhttp.Deps{
			Matches:     fixtureSvc,
			Tournaments: tournamentSvc,
			Teams:       standingsSvc,
		}),
	}, nil
}

// infra agrupa los adaptadores de infraestructura puros.
type infra struct {
	Pool        *postgres.Pool
	Redis       *redis.Client
	Cache       ports.Cache
	RateLimiter ports.RateLimiter
}

// buildInfra abre las conexiones a Postgres y Redis.
func buildInfra(ctx context.Context, cfg *config.Config) (*infra, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	rdb, err := redis.NewClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		pool.Close()
		return nil, err
	}

	return &infra{
		Pool:        pool,
		Redis:       rdb,
		Cache:       redis.NewCache(rdb.Raw()),
		RateLimiter: redis.NewRateLimiter(rdb.Raw()),
	}, nil
}
