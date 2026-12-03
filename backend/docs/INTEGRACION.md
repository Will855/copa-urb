# Plan de integracion (fase posterior a los modulos)

Este documento describe lo que falta despues de que los 7 modulos esten
implementados. La integracion la hace un agente dedicado (o el orquestador),
porque toca `cmd/` y el wiring transversal.

## 1. Wiring de dependencias (DI manual)

`cmd/api/router.go` debe construir, en este orden:

```
config.Load()
logger.New(env)
postgres.NewPool(ctx, cfg.DatabaseURL)      -> *postgres.Pool
postgres.NewTxManager(pool.Pool)             -> *postgres.TxManager
redis.NewClient(ctx, addr, pass, db)         -> *redis.Client
redis.NewCache(rdb)                          -> ports.Cache
redis.NewRateLimiter(rdb)                    -> ports.RateLimiter
ws.NewHub()                                  -> *ws.Hub  (events.Publisher)
events.NewBus()                              -> bus de eventos en memoria
```

El hub WS se suscribe al bus: `bus.Subscribe(topic, hub.Publish)` para cada
topic. Los modulos publican al `events.Publisher` (el bus).

## 2. Interfaces entre modulos a resolver

Los modulos definieron interfaces minimas "consumer owns the interface".
La integracion debe proporcionar las implementaciones:

| Interfaz (definida por) | Método | Implementa (modulo) |
| :--- | :--- | :--- |
| `roster.CaptainTokenIssuer` | `IssueCaptainToken(ctx, teamID, tournamentID) (string, error)` | auth |
| `roster.TournamentRulesProvider` | `GetRules(ctx, tournamentID) (Rules, error)` | tournament |
| `tournament.RosterCounter` | `CountPlayersInTeam(ctx, tournamentID) (int, error)` | roster |
| `match.TournamentRulesProvider` | `GetRules(ctx, tournamentID) (Rules, error)` | tournament |
| `standings.*` (lectura de matches/events) | — | ya resuelto con repo propio |

Si las firmas no coinciden exactamente, la integracion debe escribir un
**adaptador puente** en `internal/adapters/bridge/` (un archivo por puente,
pequeno), en vez de forzar cambios en los modulos.

## 3. Router HTTP

```
/healthz                 -> liveness (no toca DB)
/readyz                  -> readiness (ping a Postgres + Redis)
/api/v1/...              -> chi router con los middlewares globales
/ws/...                  -> handlers de WebSocket (upgrade)
```

Middlewares globales en `/api/v1`:
1. `middleware.RequestID`
2. `middleware.Logging`
3. `middleware.Recoverer`
4. `middleware.CORS(cfg.CORSOrigins)`
5. `middleware.RateLimitByIP(limiter, cfg.RateLimitPublicPerMin, 60)`

Middlewares por grupo:
- Publico: sin auth.
- Admin: `middleware.Authenticate(tokens)` + `middleware.RequireRole(contract.RoleAdmin)`.
- Capitan: `middleware.Authenticate(tokens)` + `middleware.RequireRole(contract.RoleCaptain, contract.RoleAdmin)`.
- Mesa: `middleware.Authenticate(tokens)` + `middleware.RequireRole(contract.RoleReferee, contract.RoleAdmin)`.

Endpoints sensibles (`/auth/login`, `/auth/captain/login`, `/invitations/redeem`)
llevan `middleware.RateLimitByIPAndPath(limiter, cfg.RateLimitAuthPerMin, 60)`.

## 4. Handlers WebSocket

Dos salas:

1. `GET /ws/tournaments/:slug/public` — solo lectura. Acepta clientes anonimos.
   Emite: MATCH_SCORE_UPDATED, MATCH_CLOCK_SYNC, MATCH_EVENT_ADDED,
   MATCH_EVENT_VOIDED, MATCH_FINISHED, STANDINGS_INVALIDATED.
   Heartbeat ping/pong cada 25s.

2. `GET /ws/matches/:matchId/mesa` — requiere JWT REFEREE o ADMIN
   (el token viaja en query param `?token=` o header; los navegadores no
   permiten headers en WS, asi que se acepta query param).
   Envia presencia de operadores y confirma comandos con COMMAND_ACK.

Cada conexion: goroutine de lectura, goroutine de escritura, canal `send`
bufferizado, `hub.Join`/`hub.Leave` con defer.

## 5. Graceful shutdown

- `signal.NotifyContext` en main (ya implementado).
- Al cerrar: cerrar hub (cerrar todos los clientes), cerrar pool, cerrar Redis.

## 6. Seed de datos de desarrollo

Un comando `cmd/seed` que cree:
- 1 Admin (`admin@copaurb.local` / password de dev).
- 1 torneo "Copa Inter-Urb 2026" con reglas STOPPAGE.
- 8 invitaciones AVAILABLE.
- 4 equipos con sus capitanes y ~7 jugadores cada uno.
- Round-robin de la primera jornada.

## 7. Deuda tecnica detectada por los modulos

### 7.1 Duplicacion de la entidad `Match`

`internal/domain/fixture/types.go` y `internal/domain/match/entity.go` declaran
cada una su propia entidad `Match` para la misma tabla `matches`:

| | `fixture.Match` | `match.Match` |
| :--- | :--- | :--- |
| Reloj | campos planos (`ClockPeriod`, `ClockIsRunning`, ...) | value object `ClockState` |
| `MVPPlayerID` | `*string` (nullable) | `string` |
| Proposito | lectura/listado + override admin | transiciones de estado en vivo |

Es una consecuencia directa de la regla "ningun `domain/<modulo>` importa otro
`domain/<modulo>`": cada modulo proyecta la fila a la forma que necesita.

**Decision pendiente.** Opciones:

1. **Dejarlo asi** (recomendado por ahora). Son dos vistas legitimas de la
   misma fila en dos contextos distintos. El coste es que un cambio de
   esquema hay que replicarlo en dos sitios.
2. **Mover `Match` a `shared/contract`**: elimina la duplicacion pero crea un
   nucleo compartido que acopla `fixture` y `match`.

Revisar en la fase de integracion si la duplicacion se vuelve un problema
real (p. ej. si aparece un tercer modulo que tambien necesite `Match`).

### 7.2 `DetailProvider` de fixture

`usecase/fixture` define `DetailProvider` (detalle de partido con linea de
tiempo). Lo consume el endpoint publico `/tournaments/:slug/matches/:matchId`.
La integracion debe inyectar la implementacion correspondiente.

## 8. Verificacion final

```bash
cd backend
go build ./... && go vet ./... && go test ./... -count=1
bash scripts/check-structure.sh

# smoke test contra la infra real
docker compose -f deploy/docker-compose.dev.yml up -d
export DATABASE_URL="postgres://copaurb:copaurb_dev@localhost:5433/copaurb?sslmode=disable"
export REDIS_ADDR="localhost:6380"
export JWT_SECRET="dev-secret-key-para-desarrollo-copaurb-2026"
go run ./cmd/migrate up
go run ./cmd/seed
go run ./cmd/api &
curl -s localhost:8080/healthz
curl -s localhost:8080/readyz
curl -s localhost:8080/api/v1/home
curl -s localhost:8080/api/v1/time
```
