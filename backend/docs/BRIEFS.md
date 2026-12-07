# Briefs por modulo — FutsalPro Backend

Cada agente recibe UN modulo. Los modulos son disjuntos en archivos: nadie
toca los archivos de otro modulo. El unico terreno compartido es
`internal/shared/` (contrato, events, ports), que ya esta completo y es
**de solo lectura** para los agentes.

Si un agente necesita una capacidad de otro modulo, la resuelve de una de
estas dos formas:

1. Define la interfaz minima que necesita **en su propio paquete**
   (patron "consumer owns the interface"). No importa el modulo ajeno.
2. Publica/suscribe un evento via `internal/shared/events`.

Nunca modifiques `internal/shared/`, `internal/platform/`,
`internal/adapters/http/respond/`, `internal/adapters/http/middleware/`,
`internal/adapters/postgres/{pool,tx}.go`, `internal/adapters/redis/`,
`internal/adapters/ws/`, `cmd/`, `migrations/`, `AGENTS.md`, `Makefile`,
`scripts/`. Si necesitas algo ahi, dilo en tu reporte final.

---

## Mapa de modulos

| # | Modulo | Carpetas que le pertenecen | Spec |
| :-- | :--- | :--- | :--- |
| 1 | `auth` | `internal/domain/auth/`, `internal/usecase/auth/`, `internal/adapters/postgres/auth/`, `internal/adapters/http/auth/` | 02 §3.1, §4 auth |
| 2 | `tournament` | `internal/domain/tournament/`, `internal/usecase/tournament/`, `internal/adapters/postgres/tournament/`, `internal/adapters/http/admin/` | 02 §3.2, 04 §3.2 |
| 3 | `roster` | `internal/domain/roster/`, `internal/usecase/roster/`, `internal/usecase/captain/`, `internal/adapters/postgres/roster/`, `internal/adapters/http/captain/` | 02 §3.3 |
| 4 | `fixture` | `internal/domain/fixture/`, `internal/usecase/fixture/`, `internal/adapters/postgres/fixture/`, `internal/adapters/http/admin/` (subcarpeta `fixture/`) | 02 §3.4 |
| 5 | `mesa` | `internal/domain/match/`, `internal/usecase/mesa/`, `internal/adapters/postgres/match/`, `internal/adapters/http/mesa/` | 02 §3.5, §6 |
| 6 | `standings` | `internal/domain/standings/`, `internal/usecase/standings/`, `internal/adapters/postgres/standings/`, `internal/adapters/http/public/` | 02 §3.6, 04 §6.3 |
| 7 | `news` | `internal/domain/news/`, `internal/usecase/news/`, `internal/usecase/public/`, `internal/adapters/postgres/news/`, `internal/adapters/http/public/` (subcarpeta `news/`) | 02 §3.7 |

**Nota sobre las carpetas `admin/` y `public/`:** las comparten los modulos 2,
4, 6 y 7. Para evitar colisiones, cada modulo crea **subcarpetas propias**
dentro de ellas:

- `internal/adapters/http/admin/tournament/`
- `internal/adapters/http/admin/fixture/`
- `internal/adapters/http/public/standings/`
- `internal/adapters/http/public/news/`

Dos modulos jamas escriben en el mismo directorio.

---

## Contrato compartido (ya implementado, no tocar)

### `internal/shared/contract`

```go
type Role string         // ADMIN | REFEREE | CAPTAIN | PUBLIC
type OperatorRole string // CLOCK | EVENTS | ADMIN

type Principal struct { UserID, TournamentID, TeamID string; Role Role }
type Identity  struct { DeviceID string; OperatorRole OperatorRole }

type AppError struct { Code, Message string; Details map[string]any }
func Validation(msg string, details map[string]any) *AppError
func Unauthorized(msg string) *AppError
func Forbidden(msg string) *AppError
func NotFound(msg string) *AppError
func Conflict(msg string) *AppError
func InvalidState(msg string) *AppError
func Internal(cause error) *AppError
func AsAppError(err error) *AppError
func (e *AppError) WithDetails(map[string]any) *AppError
func (e *AppError) HTTPStatus() int

type Envelope struct { Data any; Meta *Meta; Error *ErrorPayload }
```

Codigos: `ErrValidation`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`,
`ErrConflict`, `ErrRegistrationClosed`, `ErrInvalidState`, `ErrRateLimited`,
`ErrInternal`, `ErrIdempotency`, `ErrPayloadTooLarge`.

### `internal/shared/ports`

```go
type TxManager interface {
    WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
type TokenService interface {
    IssueAccessToken(ctx context.Context, p contract.Principal) (string, error)
    VerifyAccessToken(ctx context.Context, token string) (contract.Principal, error)
    IssueRefreshToken(ctx context.Context, userID string) (string, error)
    ConsumeRefreshToken(ctx context.Context, token string) (string, error)
}
type PasswordHasher interface {
    Hash(value string) (string, error)
    Verify(hash, value string) bool
}
type Cache interface {
    Get(ctx context.Context, key string) ([]byte, error)
    Set(ctx context.Context, key string, value []byte, ttlSeconds int) error
    Delete(ctx context.Context, key string) error
    DeletePrefix(ctx context.Context, prefix string) error
}
type RateLimiter interface {
    Allow(ctx context.Context, key string, limit int, windowSeconds int) (bool, error)
}
type EventPublisher interface { Publish(ev events.Event) }
```

Ademas: `ports.WithPrincipal(ctx, p)`, `ports.MustPrincipal(ctx)`,
`ports.WithIdentity(ctx, id)`, `ports.IdentityFrom(ctx)`.

### `internal/shared/events`

```go
type Topic string  // TopicTournament | TopicMatch | TopicStandings | TopicNews
type Type string   // MATCH_SCORE_UPDATED, MATCH_CLOCK_SYNC, MATCH_EVENT_ADDED,
                   // MATCH_EVENT_VOIDED, MATCH_FINISHED, MATCH_STARTED,
                   // STANDINGS_INVALIDATED, NEWS_PUBLISHED, TOURNAMENT_UPDATED
type Event struct {
    Type Type; Topic Topic; TournamentID, MatchID string
    Payload map[string]any; StateVersion int64; OccurredAt time.Time
}
type Publisher interface { Publish(ev Event) }
```

### `internal/platform`

- `clock.Clock` (interfaz `Now() time.Time`, `NowUTC() time.Time`), `clock.New()`, `clock.NewFake(t)` con `Advance(d)`.
- `idgen.Generator`: `UUID()`, `InvitationToken(slug)`, `AccessCode()`, `MutationID()`.
- `logger.New(env)`, `logger.FromContext(ctx)`.
- `config.Load()` -> `*config.Config` con `DatabaseURL`, `RedisAddr`, `JWTSecret`, TTLs, `Argon*`, `RateLimit*`, `CacheTTL`.

### `internal/adapters/http/respond`

`respond.OK(w,r,data)`, `respond.OKWithMeta(w,r,data,meta)`, `respond.Created`,
`respond.NoContent`, `respond.Error(w,r,err)`,
`respond.DecodeJSON(w,r,dst)`, `respond.DecodeStrictJSON(w,r,dst)`,
`respond.QueryInt(r,key,def)`, `respond.QueryBool(r,key,def)`.

### `internal/adapters/http/middleware`

`middleware.RequestID`, `middleware.Logging`, `middleware.Recoverer`,
`middleware.CORS(origins)`, `middleware.Authenticate(tokens)`,
`middleware.RequireRole(roles...)`, `middleware.RateLimitByIP(limiter,limit,win)`,
`middleware.RateLimitByIPAndPath(...)`, `middleware.ClientIP(r)`.

### `internal/adapters/postgres`

```go
pool, err := postgres.NewPool(ctx, databaseURL)   // *postgres.Pool (embebe *pgxpool.Pool)
txm := postgres.NewTxManager(pool.Pool)            // *postgres.TxManager
querier := txm.Resolve(ctx)                        // postgres.DBTX
```

`postgres.DBTX` tiene `Query`, `QueryRow`, `Exec` (compatible con
`*pgxpool.Pool` y `pgx.Tx`).

### `internal/adapters/redis`

`redis.NewClient(ctx, addr, password, db)`, `redis.NewCache(rdb)`,
`redis.NewRateLimiter(rdb)`.

### `internal/adapters/ws`

`ws.NewHub()`, `hub.Join(room, client)`, `hub.Leave(room, clientID)`,
`hub.BroadcastTournament(slug, msg)`, `hub.BroadcastMatch(matchID, msg)`,
`hub.Publish(ev)` (implementa `events.Publisher`).

---

## Inventario de endpoints (02 §4)

Publico:
```
GET  /api/v1/home
GET  /api/v1/news?tournamentSlug=&category=&limit=&offset=
GET  /api/v1/tournaments/:slug
GET  /api/v1/tournaments/:slug/standings
GET  /api/v1/tournaments/:slug/matches
GET  /api/v1/tournaments/:slug/matches/:matchId
GET  /api/v1/tournaments/:slug/players?teamId=&q=
GET  /api/v1/tournaments/:slug/awards
GET  /api/v1/time
```

Auth / Capitanes:
```
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/invitations/redeem
POST /api/v1/auth/captain/login
GET  /api/v1/captain/team
POST /api/v1/captain/players
PATCH /api/v1/captain/players/:playerId
DELETE /api/v1/captain/players/:playerId
```

Admin (ROLE ADMIN):
```
POST  /api/v1/admin/tournaments
PATCH /api/v1/admin/tournaments/:id/config
POST  /api/v1/admin/tournaments/:id/invitations
GET   /api/v1/admin/tournaments/:id/invitations
POST  /api/v1/admin/tournaments/:id/matches
POST  /api/v1/admin/tournaments/:id/matches/round-robin
PATCH /api/v1/admin/matches/:matchId/override
POST  /api/v1/admin/news
PATCH /api/v1/admin/news/:newsId
DELETE /api/v1/admin/news/:newsId
```

Mesa tecnica (ROLE REFEREE o ADMIN):
```
POST /api/v1/mesa/matches/:matchId/claim
POST /api/v1/mesa/matches/:matchId/clock
POST /api/v1/mesa/matches/:matchId/events
POST /api/v1/mesa/matches/:matchId/events/:eventId/undo
POST /api/v1/mesa/matches/:matchId/sync
```

Infraestructura (fuera de `/api/v1`):
```
GET /healthz   GET /readyz
```

WebSocket:
```
WS /ws/tournaments/:slug/public
WS /ws/matches/:matchId/mesa
```

---

## Reparto de endpoints entre modulos

- **auth**: `/auth/login`, `/auth/refresh`, `/auth/captain/login`
- **roster**: `/invitations/redeem`, `/captain/*`
- **tournament**: `POST/PATCH /admin/tournaments*`, `GET /tournaments/:slug`
- **fixture**: `/admin/tournaments/:id/matches*`, `/admin/matches/:matchId/override`
- **mesa**: `/mesa/*`
- **standings**: `/tournaments/:slug/standings`, `/tournaments/:slug/players`, `/tournaments/:slug/awards`
- **news**: `/news`, `/admin/news*`
- **public** (usecase/public, modulo news): `/home`, `/tournaments/:slug/matches`, `/tournaments/:slug/matches/:matchId`, `/time`

Los handlers exponen funciones `RegisterXRoutes(r chi.Router, deps ...)`.
La integracion (fase posterior) los monta en `cmd/api/router.go`.

Convencion de firma para que la integracion sea trivial:

```go
// en internal/adapters/http/<area>/<sub>/routes.go
func RegisterRoutes(r chi.Router, h *Handler)
```

El `Handler` se construye en su paquete con un constructor explicito:
`NewHandler(deps Deps) *Handler` y `type Deps struct { ... }`.

---

## Reglas de ORM/SQL

- SQL a mano con `pgx`. Sin ORM.
- Usa siempre parametros ($1, $2). Nunca concatenar strings con input.
- Nombres de tabla en snake_case, en `ORDER BY` usa nombres de columna.
- Mapea filas a structs del paquete `domain/` correspondiente.
- Errores de DB: envuelvelos con `fmt.Errorf("...: %w", err)`.
- Traduce errores de violacion de unicidad de Postgres (`pgconn.PgError`
  code `23505`) a `contract.Conflict`.

---

## Verificacion antes de reportar

```bash
cd backend
go build ./...
go vet ./...
go test ./... -count=1
bash scripts/check-structure.sh
```

Los cuatro deben pasar. `check-structure.sh` es la garantia mecanica de la
regla "sin archivos monoliticos": max 400 lineas y 40 KB por archivo, max
25 archivos `.go` por directorio, y archivos con nombres genericos
(`utils.go`, `helpers.go`, `common.go`, `service.go`, `handler.go`,
`types.go`, `manager.go`) limitados a 150 lineas.

Si un archivo tuyo se pasa del limite: **divídelo**. No subas el limite.
