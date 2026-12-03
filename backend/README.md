# FutsalPro — Backend

Backend de la plataforma de la **Copa Inter-Urbanizaciones Futsal**: un
sistema multi-torneo, en tiempo real y *offline-first* para competencias de
futbol 5 entre urbanizaciones.

## Stack

| Capa | Tecnologia |
| :--- | :--- |
| Lenguaje | Go 1.22+ |
| HTTP | `chi` v5 |
| WebSocket | `coder/websocket` |
| Base de datos | PostgreSQL 16 + `pgx/v5` (SQL tipado a mano, sin ORM) |
| Cache / PubSub | Redis 7 (`redis/go-redis/v9`) |
| Autenticacion | JWT HS256 + Argon2id |
| Migraciones | SQL versionado (`golang-migrate`) |
| Tests | `testing` + `testify` |

## Estructura

```
backend/
├── cmd/
│   ├── api/              # punto de entrada: DI manual + graceful shutdown
│   └── migrate/          # runner de migraciones
├── internal/
│   ├── shared/           # transversal: contrato, eventos, puertos
│   │   ├── contract/     #   roles, AppError, envelope JSON
│   │   ├── events/       #   catalogo de eventos + bus
│   │   └── ports/        #   interfaces de infraestructura
│   ├── platform/         # config, logger, clock, idgen
│   ├── domain/           # entidades y reglas puras (sin infra)
│   │   ├── tournament/    #   configuracion y reglas del torneo
│   │   ├── roster/       #   invitaciones, equipos, jugadores
│   │   ├── match/        #   maquina de estados, reloj, eventos
│   │   ├── standings/    #   tabla, desempates, cuadro de honor
│   │   └── news/         #   noticias y comunicados
│   ├── usecase/          # orquestacion transaccional
│   │   ├── auth/  tournament/  roster/  captain/
│   │   ├── fixture/  mesa/  standings/  news/  public/
│   ├── adapters/
│   │   ├── http/         # handlers + middlewares
│   │   ├── postgres/     # repositorios (implementan puertos)
│   │   ├── redis/        # cache, rate limiter
│   │   └── ws/           # hub de salas
│   └── migrations/       # SQL versionado
├── docs/                 # briefs y plan de integracion
└── scripts/              # verificador de estructura
```

## Regla de construccion: nada de archivos monoliticos

El requisito mas importante del proyecto. No es una guia, es una
restriccion **verificada mecanicamente** por `scripts/check-structure.sh`,
que corre en CI y falla el build.

| Limite | Valor |
| :--- | :--- |
| Lineas por archivo `.go` | 400 |
| Bytes por archivo `.go` | 40 KB |
| Archivos `.go` por directorio | 25 |
| Archivos de nombre generico (`utils.go`, `handlers.go`, ...) | 150 lineas |

```bash
bash scripts/check-structure.sh
```

Un archivo = **una responsabilidad**. Si el nombre del archivo necesita
"and", esta mal dividido. Si un archivo se pasa del limite: **divídelo**.

## Puesta en marcha

```bash
# 1. Infraestructura de desarrollo
docker compose -f deploy/docker-compose.dev.yml up -d

# 2. Configuracion
cp deploy/.env.example .env   # y ajusta los valores

# 3. Migraciones
export DATABASE_URL="postgres://copaurb:copaurb_dev@localhost:5433/copaurb?sslmode=disable"
export JWT_SECRET="al-menos-32-caracteres-para-desarrollo-local"
go run ./cmd/migrate up

# 4. Levantar la API
export REDIS_ADDR="localhost:6380"
go run ./cmd/api
```

Endpoints de infraestructura: `GET /healthz` (liveness) y `GET /readyz`
(readiness, comprueba Postgres y Redis).

## Desarrollo

```bash
make build        # compila
make test         # tests
make test-race    # tests con detector de carreras
make lint         # estructura + go vet
make fmt          # formatea
```

## API

Prefijo `/api/v1`. Envelope de exito `{ "data": ..., "meta": ... }`,
de error `{ "error": { "code", "message", "details" } }`.

### Publico
```
GET  /home                          # agregado de portada
GET  /news?tournamentSlug=&category=
GET  /tournaments/:slug
GET  /tournaments/:slug/standings
GET  /tournaments/:slug/matches
GET  /tournaments/:slug/matches/:matchId
GET  /tournaments/:slug/players?teamId=&q=
GET  /tournaments/:slug/awards
GET  /time                          # hora autoritativa del servidor (clock skew)
```

### Autenticacion y capitanes
```
POST /auth/login
POST /auth/refresh
POST /invitations/redeem
POST /auth/captain/login
GET    /captain/team
POST   /captain/players
PATCH  /captain/players/:playerId
DELETE /captain/players/:playerId
```

### Administracion (`ADMIN`)
```
POST   /admin/tournaments
PATCH  /admin/tournaments/:id/config
POST   /admin/tournaments/:id/invitations
GET    /admin/tournaments/:id/invitations
POST   /admin/tournaments/:id/matches
POST   /admin/tournaments/:id/matches/round-robin
PATCH  /admin/matches/:matchId/override
POST   /admin/news
PATCH  /admin/news/:newsId
DELETE /admin/news/:newsId
```

### Mesa tecnica (`REFEREE` o `ADMIN`)
```
POST /mesa/matches/:matchId/claim
POST /mesa/matches/:matchId/clock
POST /mesa/matches/:matchId/events
POST /mesa/matches/:matchId/events/:eventId/undo
POST /mesa/matches/:matchId/sync
```

### WebSocket
```
WS /ws/tournaments/:slug/public    # visores, solo lectura
WS /ws/matches/:matchId/mesa       # mesa tecnica, requiere JWT
```

## Principios de dominio

1. **Multi-torneo nativo.** Toda entidad pertenece a un `tournament_id`. Ninguna
   regla (duracion, limite de faltas, tarjetas, desempates) se quema en codigo:
   se leen de la configuracion del torneo.
2. **Event sourcing ligero.** El marcador deriva de eventos atomicos e
   inmutables; el *Deshacer* es anulacion logica (`voided_at`), nunca borrado.
3. **Reloj autoritativo.** Solo se persisten transiciones de estado
   (`period`, `is_running`, `started_at_utc`, `accumulated_ms`). El cliente
   calcula el tiempo localmente con correccion de desfase.
4. **Segregacion dual.** El Operador 1 (reloj) y el Operador 2 (eventos) operan
   sobre comandos disjuntos: no hay carrera entre las dos tablets.
5. **Idempotencia.** Todo comando lleva `client_mutation_id`; el backend
   garantiza aplicacion exactamente una vez al reconectar tras perder senal.

## Documentacion

- `AGENTS.md` — contrato de construccion para agentes.
- `docs/BRIEFS.md` — reparto de modulos y contrato compartido.
- `docs/INTEGRACION.md` — plan de wiring y router.
- `../docs/` — arquitectura del sistema (sincronizada con Notion).
