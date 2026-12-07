# FutsalPro — Copa Inter-Urbanizaciones de Fútbol 5

Plataforma completa para organizar y operar **copas de fútbol 5 (futsal)
entre urbanizaciones**: portal público para los espectadores, gestión de
plantillas para capitanes, panel de administración y, en el centro, la
**consola de mesa técnica** que opera un partido real en cancha — sin
cobertura y sobre **dos tablets simultáneas**.

El repositorio contiene el backend (API) y el frontend (PWA), más la
documentación de arquitectura del sistema.

```
Copa_urb/
├── backend/     API en Go (chi, PostgreSQL, Redis, WebSocket)
├── frontend/    PWA en React 19 + Vite (TypeScript, Tailwind v4, offline-first)
├── docs/        Arquitectura del sistema + landing estático del torneo
└── deploy       (dentro de backend/deploy) compose de Postgres y Redis
```

---

## 1. La pila

| Capa | Tecnología | Dónde |
| :--- | :--- | :--- |
| Lenguaje (API) | Go 1.22+ (módulo `go 1.26`) | `backend/` |
| HTTP | `chi` v5 | `backend/internal/adapters/http` |
| WebSocket | `coder/websocket` | `backend/internal/adapters/ws` |
| Base de datos | PostgreSQL 16 + `pgx/v5` (SQL a mano, sin ORM) | `backend/migrations` |
| Cache / PubSub / Rate limit | Redis 7 (`redis/go-redis/v9`) | `backend/internal/adapters/redis` |
| Autenticación | JWT HS256 + Argon2id, roles `ADMIN` / `REFEREE` / `CAPTAIN` | `backend/internal/domain/auth` |
| Migraciones | SQL versionado (`golang-migrate`) | `backend/migrations` |
| Frontend | React 19 + TypeScript + Vite 6 | `frontend/src` |
| Estilos | Tailwind CSS v4 (paleta *dark pitch*) | `frontend/src/index.css` |
| Estado servidor / cliente | TanStack Query v5 / Zustand | `frontend/src/shared` |
| Offline | Dexie.js (IndexedDB) + Workbox (`vite-plugin-pwa`) | `frontend/src/shared/offline` |
| Formularios | React Hook Form + Zod | `frontend/src/features` |
| Infraestructura local | Docker Compose (Postgres 16 + Redis 7) | `backend/deploy/docker-compose.dev.yml` |

---

## 2. Puesta en marcha

### 2.1 Requisitos

- Docker + Docker Compose
- Go 1.22 o superior (el `go.mod` pide la toolchain 1.26; con `GOTOOLCHAIN=auto`
  Go la descarga sola)
- Node.js 20 o superior (probado con 24) y npm

### 2.2 Infraestructura: PostgreSQL + Redis

El compose vive en `backend/deploy/docker-compose.dev.yml`. Levanta **solo**
dos servicios (Postgres 16 y Redis 7), con los puertos mapeados a
**5433** (Postgres) y **6380** (Redis) para no chocar con los demás
proyectos de la máquina:

```bash
cd backend
docker compose -f deploy/docker-compose.dev.yml up -d
```

Desde la raíz del repo el comando equivalente es:

```bash
docker compose -f backend/deploy/docker-compose.dev.yml up -d
```

Los contenedores se llaman `copaurb-postgres` y `copaurb-redis`.
Los datos de Postgres viven en el volumen Docker `copaurb-pgdata`.

Comprobar que están en pie:

```bash
docker ps --filter name=copaurb
# copaurb-postgres   Up (healthy)   0.0.0.0:5433->5432/tcp
# copaurb-redis      Up (healthy)   0.0.0.0:6380->6379/tcp
```

### 2.3 Configuración (variables de entorno)

**No se versiona ningún `.env`**: están en `.gitignore`. Lo que sí se versiona
son las plantillas con los **nombres** de las variables:

| Plantilla | Para qué sirve |
| :--- | :--- |
| `backend/.env.example` | Listado canónico de variables del backend, **sin valores** |
| `backend/deploy/.env.example` | Mismas variables con los valores de desarrollo por defecto |
| `frontend/.env.example` | Variables del frontend (Vite) |

```bash
# Backend
cp backend/.env.example backend/.env      # y rellena DATABASE_URL y JWT_SECRET
# o, para arrancar rápido en local:
cp backend/deploy/.env.example backend/.env

# Frontend
cp frontend/.env.example frontend/.env.local
```

Variables del backend (todas leídas por `backend/internal/platform/config/config.go`):

| Variable | Obligatoria | Para qué |
| :--- | :--- | :--- |
| `APP_ENV` | no (`development`) | `development` \| `production` |
| `HTTP_ADDR` | no (`:8080`) | Dirección de escucha de la API |
| `PUBLIC_BASE_URL` | no | URL pública usada en los enlaces que genera la API |
| `DATABASE_URL` | **sí** | Cadena de conexión a PostgreSQL |
| `REDIS_ADDR` | no (vacío) | `host:puerto` de Redis |
| `REDIS_PASSWORD` | no | Contraseña de Redis |
| `REDIS_DB` | no (`0`) | Base lógica de Redis |
| `JWT_SECRET` | **sí** | Secreto HS256, mínimo 32 caracteres |
| `ACCESS_TOKEN_TTL` | no (`15m`) | Vida del access token |
| `REFRESH_TOKEN_TTL` | no (`720h`) | Vida del refresh token |
| `ARGON_TIME` / `ARGON_MEMORY` / `ARGON_THREADS` / `ARGON_KEYLEN` | no | Parámetros de Argon2id |
| `RATE_LIMIT_PUBLIC_PER_MIN` | no (`120`) | Límite de peticiones públicas por minuto |
| `RATE_LIMIT_AUTH_PER_MIN` | no (`5`) | Límite de peticiones de autenticación por minuto |
| `CACHE_TTL` | no (`5s`) | TTL de la cache de lecturas públicas |
| `SHUTDOWN_TIMEOUT` | no (`15s`) | Timeout del *graceful shutdown* |
| `CLOCK_TYPE_FALLBACK` | no (`STOPPAGE`) | Fallback del reloj de partido sin señal |
| `CORS_ORIGINS` | no (`http://localhost:5173`) | Lista separada por comas de orígenes permitidos (CORS **y** validación del `Origin` del WebSocket) |

Variables del frontend (prefijo `VITE_`, van embebidas en el bundle):

| Variable | Para qué |
| :--- | :--- |
| `VITE_API_URL` | URL base de la API que llama el navegador (p. ej. `http://localhost:8080`) |
| `VITE_API_PROXY_TARGET` | Target del proxy de Vite en desarrollo (por defecto `http://localhost:8080`) |

> **Secretos**: ninguna clave real (Resend, Supabase, JWT, tokens de admin)
> está en el repositorio. Solo hay credenciales de desarrollo sembradas por
> `backend/cmd/seed` (ver §6) y valores de ejemplo en los `.env.example`.

### 2.4 Migraciones

```bash
cd backend
set -a && . ./.env && set +a     # exporta DATABASE_URL, JWT_SECRET, etc.
go run ./cmd/migrate up
```

También existe el atajo `make migrate-up` (desde `backend/`).

### 2.5 Levantar la API

```bash
cd backend
set -a && . ./.env && set +a
go run ./cmd/api                 # en :8080
```

O compilando el binario (más ligero en RAM para un servidor que queda en
segundo plano):

```bash
cd backend
go build -o bin/api ./cmd/api
set -a && . ./.env && set +a
setsid nohup ./bin/api > /tmp/copaurb-backend.log 2>&1 < /dev/null &
```

> **El binario no se versiona.** Antes había un `backend/api` compilado y
> commiteado (16 MB) que era un artefacto de build, no código fuente: ya no
> está en el repositorio y está en el `.gitignore` (`/backend/api` y `bin/`).
> Si alguna vez hace falta en `backend/api`, se compila con
> `cd backend && go build -o api ./cmd/api` (o `make build`, que deja el
> binario en `backend/bin/api`).

Endpoints de infraestructura:

- `GET /healthz` → liveness (200)
- `GET /readyz` → readiness; comprueba Postgres y Redis
  (`{"data":{"checks":{"postgres":{"status":"up"},"redis":{"status":"up"}},"status":"ok"}}`)

### 2.6 Levantar el frontend (PWA)

```bash
cd frontend
npm install
npm run dev                      # http://localhost:5173
```

En segundo plano:

```bash
cd frontend
setsid nohup npm run dev > /tmp/copaurb-frontend.log 2>&1 < /dev/null &
```

Otros scripts: `npm run build` (build de producción + service worker),
`npm test` (Vitest), `npm run typecheck` (`tsc -b`), `npm run e2e:*`
(guiones de Playwright).

### 2.7 Parar todo

```bash
# API
pkill -f 'backend/bin/api'          # o: pkill -f 'copaurb.*bin/api'
# Frontend
pkill -f 'vite'                     # proceso npm run dev
# Infraestructura
docker compose -f backend/deploy/docker-compose.dev.yml down
# o, si quieres borrar también el volumen de datos:
docker compose -f backend/deploy/docker-compose.dev.yml down -v
```

---

## 3. Contrato de API

Prefijo: **`/api/v1`**. Envoltorio de éxito `{ "data": ..., "meta": ... }` y
de error `{ "error": { "code", "message", "details" } }`.

| Código | HTTP | Cuándo |
| :--- | :--- | :--- |
| `VALIDATION_ERROR` | 400 | Campo inválido (`details` trae campo y razón) |
| `UNAUTHORIZED` | 401 | Sin token, token expirado o credenciales malas |
| `FORBIDDEN` | 403 | Autenticado pero sin permiso |
| `REGISTRATION_CLOSED` | 403 | Pasó la fecha límite de inscripción |
| `NOT_FOUND` | 404 | Recurso inexistente |
| `CONFLICT` | 409 | Duplicado (dorsal repetido, nombre de equipo…) |
| `INVALID_STATE` | 422 | Transición de estado no permitida |
| `RATE_LIMITED` | 429 | Demasiadas peticiones |

Autenticación: `POST /auth/login` y `POST /auth/captain/login` devuelven
`{ "data": { "accessToken", "refreshToken", "tokenType": "Bearer",
"expiresIn", "role", "userId", "fullName" } }`. El access token vive 15
minutos; se renueva con `POST /auth/refresh`. En WebSocket el token va en
**query param** (`?token=`), porque el navegador no permite cabeceras en el
handshake.

### Público

```
GET  /api/v1/home                                  # agregado de portada
GET  /api/v1/news?tournamentSlug=&category=&limit=&offset=
GET  /api/v1/tournaments/:slug
GET  /api/v1/tournaments/:slug/standings
GET  /api/v1/tournaments/:slug/matches
GET  /api/v1/tournaments/:slug/matches/:matchId
GET  /api/v1/tournaments/:slug/players?teamId=&q=&limit=&offset=
GET  /api/v1/tournaments/:slug/awards
GET  /api/v1/time                                  # reloj autoritativo (skew)
```

### Autenticación y capitanes

```
POST   /api/v1/invitations/redeem       (público)
POST   /api/v1/auth/login               (público)
POST   /api/v1/auth/refresh             (público)
POST   /api/v1/auth/captain/login       (público)
GET    /api/v1/captain/team
POST   /api/v1/captain/players
PATCH  /api/v1/captain/players/:playerId
DELETE /api/v1/captain/players/:playerId
```

### Administración (`ADMIN`)

```
POST   /api/v1/admin/tournaments
PATCH  /api/v1/admin/tournaments/:id/config
POST   /api/v1/admin/tournaments/:id/invitations
GET    /api/v1/admin/tournaments/:id/invitations
POST   /api/v1/admin/tournaments/:id/matches
POST   /api/v1/admin/tournaments/:id/matches/round-robin
PATCH  /api/v1/admin/matches/:matchId/override
POST   /api/v1/admin/news
PATCH  /api/v1/admin/news/:newsId
DELETE /api/v1/admin/news/:newsId
```

### Mesa técnica (`REFEREE` o `ADMIN`)

```
POST /api/v1/mesa/matches/:matchId/claim
POST /api/v1/mesa/matches/:matchId/clock
POST /api/v1/mesa/matches/:matchId/events
POST /api/v1/mesa/matches/:matchId/events/:eventId/undo
POST /api/v1/mesa/matches/:matchId/sync
```

### WebSocket

```
WS /ws/tournaments/:slug/public    # visores, solo lectura
WS /ws/matches/:matchId/mesa       # mesa técnica, requiere JWT
```

El **contrato completo y verificado contra el backend en ejecución** (con las
respuestas JSON literales) está en **[`docs/PROMPT-FRONTEND.md`](docs/PROMPT-FRONTEND.md)**,
que es además el prompt autocontenido con el que se construyó el frontend.
Los resúmenes por módulo están en `backend/docs/BRIEFS.md` y
`backend/docs/INTEGRACION.md`.

---

## 4. Documentación

| Documento | Contenido |
| :--- | :--- |
| [`docs/01-arquitectura-sistema.md`](docs/01-arquitectura-sistema.md) | Visión general del sistema |
| [`docs/02-arquitectura-backend.md`](docs/02-arquitectura-backend.md) | Arquitectura del backend |
| [`docs/03-arquitectura-frontend.md`](docs/03-arquitectura-frontend.md) | Arquitectura del frontend |
| [`docs/04-base-de-datos.md`](docs/04-base-de-datos.md) | Modelo de datos y migraciones |
| [`docs/PROMPT-FRONTEND.md`](docs/PROMPT-FRONTEND.md) | Contrato de API verificado + prompt de construcción del frontend |
| [`backend/README.md`](backend/README.md) | Detalle del backend (reglas de construcción, endpoints) |
| [`frontend/README.md`](frontend/README.md) | Detalle del frontend (PWA, offline, estructura) |
| `backend/AGENTS.md` | Contrato de construcción para agentes |

### Integración continua

El workflow [`/.github/workflows/ci.yml`](.github/workflows/ci.yml) vive en la
**raíz** del repositorio (GitHub solo lee `.github/workflows/` desde ahí). Levanta
Postgres 16 y Redis 7 como servicios y, sobre `backend/`, ejecuta el verificador
de estructura anti-monolito, `gofmt`, `go vet`, `go build`, los tests con
detector de carreras (`go test ./... -race`) y las migraciones. Se dispara en
cada `pull_request` y en los pushes a `master`.

### `docs/landing/landing-presentacion.html`

Landing page estática (130 KB, HTML autocontenido que carga Tailwind y las
fuentes desde CDN) usada como **presentación del torneo**: es la maqueta
visual del producto, con datos de ejemplo. Se incluye como referencia de
diseño y para abrirla en el móvil sin depender de la API; **no** es parte de
la aplicación PWA ni se sirve desde ella (si se quisiera publicar, habría
que moverla a `frontend/public/`). No contiene datos reales de jugadores
ni claves.

---

## 5. Principios de dominio

1. **Multi-torneo nativo.** Toda entidad pertenece a un `tournament_id`;
   ninguna regla (duración, límite de faltas, tarjetas, desempates) está
   quemada en el código: se lee de la configuración del torneo.
2. **Event sourcing ligero.** El marcador deriva de eventos atómicos e
   inmutables; el *Deshacer* es anulación lógica (`voided_at`), nunca borrado.
3. **Reloj autoritativo.** Solo se persisten transiciones de estado; el
   cliente calcula el tiempo localmente con corrección de desfase
   (`GET /api/v1/time`).
4. **Segregación dual.** Operador 1 (reloj) y Operador 2 (eventos) operan
   sobre comandos disjuntos: no hay carrera entre las dos tablets.
5. **Idempotencia.** Todo comando lleva `client_mutation_id`; el backend
   garantiza aplicación exactamente una vez al reconectar tras perder señal.

---

## 6. Datos de desarrollo

`backend/cmd/seed` siembra un entorno de desarrollo idempotente:

```bash
cd backend
set -a && . ./.env && set +a
go run ./cmd/seed
```

- **Admin**: `admin@copaurb.local` / `admin-dev-2026`
- Torneo: `copa-inter-urb-2026` ("Copa Inter-Urb 2026"), 4 equipos, primera
  jornada.

Son credenciales de desarrollo sin ningún valor fuera de la máquina local.

---

## 7. Uso desde el móvil (LAN)

La PWA se sirve en `http://192.168.0.60:5173/`. Para que el navegador del
móvil alcance la API y el WebSocket, el backend debe permitir ese origen:

```bash
# en backend/.env
CORS_ORIGINS=http://localhost:5173,http://127.0.0.1:5173,http://192.168.0.60:5173
```

y el frontend debe apuntar a la API por la IP de la LAN (no a `localhost`,
que en el móvil es el propio teléfono):

```bash
# en frontend/.env.local
VITE_API_URL=http://192.168.0.60:8080
```

---

## 8. Licencia

MIT — ver el fichero [`LICENSE`](LICENSE) (Copyright (c) 2026 Wilmer Lynch).
El proyecto original no traía ninguna licencia ni ninguna referencia a ella en
el código o en los README, así que se ha elegido MIT como la más permisiva y
compatible con el uso previsto del repositorio.
