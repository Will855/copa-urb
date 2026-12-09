# 02. Arquitectura Backend — Copa Inter-Urbanizaciones Futsal

## 1. Estilo Arquitectonico: Monolito Modular Hexagonal

El backend se estructura como un **monolito modular bajo Arquitectura Hexagonal (Puertos y Adaptadores)** en **Go**. Esto permite desplegar un unico binario de ultra baja latencia mientras se mantiene un aislamiento estricto entre las reglas de negocio del futsal y los detalles de infraestructura (HTTP, WebSockets, PostgreSQL, Redis).

```mermaid
flowchart TB
    subgraph Adapters_In["Adaptadores de Entrada (Driving)"]
        REST["HTTP REST Handlers (chi)"]
        WS["WebSocket Hub (coder/websocket)"]
    end

    subgraph Core["Nucleo de Aplicacion y Dominio (Sin dependencias externas)"]
        UC["Casos de Uso (Services / Commands / Queries)"]
        DOM["Entidades, Maquina de Estados y Motor de Reglas"]
        PORTS["Interfaces (Repositories, Clock, PubSub, Auth)"]
    end

    subgraph Adapters_Out["Adaptadores de Salida (Driven)"]
        PG["PostgreSQL Repo (pgx + sqlc)"]
        RED["Redis PubSub & RateLimiter"]
        JWT["Token & Hasher (Ed25519/HS256 + Argon2id)"]
    end

    REST --> UC
    WS --> UC
    UC --> DOM
    UC --> PORTS
    PG -.implementa.-> PORTS
    RED -.implementa.-> PORTS
    JWT -.implementa.-> PORTS
```

### Equivalencia de Stack (Go vs Rust)

Si el equipo decide implementar finalmente en **Rust**, el diseno de capas y modulos se mapea directamente:
- **HTTP Router:** `go-chi/chi` -> `axum`
- **WebSockets:** `coder/websocket` -> `axum::extract::ws` (`tokio-tungstenite`)
- **DB & SQL Tipado:** `pgx/v5` + `sqlc` -> `sqlx` (`postgres`, macros verificadas)
- **Validacion:** `go-playground/validator` -> `validator` / `serde`
- **Tareas en background / timers:** `goroutines` + `context` -> `tokio::spawn` + `CancellationToken`

---

## 2. Estructura de Directorios (Backend Go)

```text
backend/
├── cmd/
│   └── api/
│       └── main.go                 # Punto de entrada, DI manual y graceful shutdown
├── internal/
│   ├── domain/                     # Entidades puras y logica de negocio sin SQL/HTTP
│   │   ├── tournament/             # Configuracion, reglas futsal, desempates
│   │   ├── roster/                 # Equipos, jugadores, dorsales, invitaciones
│   │   ├── match/                  # Maquina de estados, reloj, eventos, faltas
│   │   ├── standings/              # Calculo puro de tabla, rankings y suspensiones
│   │   └── news/                   # Comunicados, avisos y noticias editoriales
│   ├── usecase/                    # Orquestacion transaccional (Ports & UseCases)
│   │   ├── admin/                  # Configuracion, tokens, fixture, noticias, actas
│   │   ├── captain/                # Canje de token, CRUD plantilla con deadline
│   │   ├── mesa/                   # Comandos duales (Reloj/Eventos) + Sync offline
│   │   └── public/                 # Home agregado, noticias y consultas de solo lectura
│   ├── adapters/
│   │   ├── http/                   # Handlers, middlewares (JWT, RBAC, CORS, RateLimit)
│   │   ├── ws/                     # Hub de salas por torneo y por partido
│   │   ├── postgres/               # Repositorios sqlc + transacciones ACID
│   │   └── redis/                  # PubSub multi-instancia y cache de tabla/rankings
│   └── platform/                   # Config, logger JSON estructurado, reloj UTC, IDs
├── migrations/                     # Migraciones SQL versionadas (goose / golang-migrate)
└── sql/                            # Queries SQL fuente para sqlc
```

---

## 3. Modulos de Dominio y Responsabilidades

### 3.1 `auth` (Autenticacion y Control de Acceso RBAC)
Gestiona la identidad segun el nivel de friccion requerido por cada rol:
- **Admin (`ADMIN`):** autenticacion por email/usuario y contrasena (Argon2id) con emision de `access_token` (JWT corto, ej. 15 min) y `refresh_token` (cookie `HttpOnly`, `Secure`, `SameSite=Lax`). Alcance global o por `tournament_id`.
- **Arbitro / Mesa (`REFEREE`):** usuario/clave asignado por el Admin (o codigo de mesa por torneo/jornada) que emite un JWT con rol `REFEREE`. Al conectarse a un partido en mesa, reclama un rol operativo (`OPERATOR_CLOCK` o `OPERATOR_EVENTS`).
- **Capitan (`CAPTAIN`):** flujo sin registro previo pesado:
  1. Canjea el token de invitacion (`INV-XXXX-XX`) entregando nombre de equipo, color, nombre del capitan y un **PIN numerico** (6 digitos por defecto; la longitud la fija `CAPTAIN_PIN_LENGTH`, admitidos 6 a 8) definido por el capitan en ese instante.
  2. El backend hashea el PIN con Argon2id y emite un JWT de sesion `CAPTAIN` ligado estrictamente a su `team_id` y `tournament_id`.
  3. Re-ingresos posteriores usan `(token_invitacion o codigo_equipo + PIN)`.
- **Publico / Jugadores (`PUBLIC`):** acceso abierto de solo lectura sin autenticacion (protegido por cache y rate limiting).

### 3.2 `tournament` (Configuracion Maestra Multi-Torneo)
Cada torneo encapsula sus propias reglas dinamicas:
- **Inscripcion:** `name`, `slug`, `max_teams`, `min_players`, `max_players`, `registration_deadline_utc`, `status` (`DRAFT`, `OPEN`, `IN_PROGRESS`, `FINISHED`).
- **Reglas Futsal:** `half_duration_minutes`, `clock_type` (`RUNNING` | `STOPPAGE`), `timeouts_per_half`, `accumulated_fouls_limit`.
- **Disciplina y Desempate:** `yellow_cards_suspension`, `red_card_penalty_minutes`, y arreglo ordenado `tiebreakers` con valores permitidos: `GOAL_DIFF`, `GOALS_FOR`, `HEAD_TO_HEAD`, `FAIR_PLAY`.

### 3.3 `invitations` & `roster` (Equipos y Plantillas)
- **Generacion de Tokens:** valida `active_invitations_count < tournament.max_teams`. Genera codigo unico legible (`INV-<SLUG>-<RAND>`).
- **Canje Atomico:** en una sola transaccion SQL marca la invitacion como `REDEEMED`, crea el equipo (`teams`) y crea automaticamente al jugador capitan inicial (`is_captain = true`).
- **Reglas de Plantilla (enforcing en servidor):**
  - Bloqueo estricto si `now_utc > tournament.registration_deadline_utc` (retorna `403 REGISTRATION_CLOSED`).
  - Unicidad de `jersey_number` dentro del mismo `team_id`.
  - Limite superior `players_count < tournament.max_players` al insertar.
  - Al marcar `is_captain = true` en un jugador, desmarca al capitan previo del equipo de forma atomica.

### 3.4 `fixture` (Calendario y Actas)
- **Creacion Manual:** valida `home_team_id != away_team_id` y que ambos pertenezcan al mismo torneo.
- **Generador Round-Robin:** calcula los pares `(i, j)` sin partido existente en fase regular y crea los encuentros faltantes en estado `SCHEDULED`.
- **Edicion Administrativa de Acta:** permite al Admin corregir goles o estado de un partido (`SCHEDULED`, `LIVE`, `FINISHED`), deteniendo el reloj si deja de estar `LIVE` y registrando un registro de auditoria (`admin_override`).

### 3.5 `mesa` (Consola Dual en Vivo y Reloj Autoritativo)
Modela el ciclo de vida del partido y sus reglas de futsal:
- **Maquina de Estados del Partido:** `SCHEDULED` -> `LIVE` -> `FINISHED` (solo reversible por `ADMIN`).
- **Reloj Autoritativo:** almacena `clock_period` (`1` o `2`), `clock_is_running`, `clock_started_at_utc`, `clock_accumulated_ms`.
  - *Iniciar:* valida que no este `FINISHED`, pasa partido a `LIVE`, fija `clock_started_at_utc = server_now`.
  - *Pausar:* calcula `delta = server_now - clock_started_at_utc`, suma a `clock_accumulated_ms`, limpia `clock_started_at_utc`.
  - *Cambio de Periodo (`1 <-> 2`):* pausa el reloj, reinicia `clock_accumulated_ms = 0`, **reinicia a 0 las faltas acumuladas y los timeouts usados del periodo** (regla oficial de futsal).
- **Regla de Reloj Cronometrado (`STOPPAGE`):** cuando `tournament.clock_type == 'STOPPAGE'`, registrar un evento `TIMEOUT` o `FOUL` detiene el reloj automaticamente en la misma transaccion atomica.
- **Eventos de Jugador (`GOAL`, `YELLOW`, `RED`):**
  - Incrementan el marcador (`GOAL`) en el mismo commit.
  - Calculan el minuto oficial: `offset_periodo + floor(elapsed_ms / 60000) + 1`.
  - Soportan anulacion (`UNDO`) marcando el evento como `voided_at` y recalculando marcador/estado sin borrar el rastro historico.
- **Cierre Oficial (`FINISH`):** exige obligatoriamente `mvp_player_id` perteneciente a uno de los dos equipos del partido.

### 3.6 `standings_stats` (Motor de Calculo Puro)
Modulo sin estado que procesa partidos `LIVE` y `FINISHED` (excluyendo eventos anulados):
- **Tabla de Posiciones:** calcula `PJ`, `PG`, `PE`, `PP`, `GF`, `GC`, `DG`, `PTS` (3 victoria, 1 empate) y `fair_play_points` (`YELLOW = 1`, `RED = 3`). Aplica en orden la lista `tournament.tiebreakers`:
  1. `GOAL_DIFF`: mayor diferencia de goles.
  2. `GOALS_FOR`: mayor goles a favor.
  3. `HEAD_TO_HEAD`: resultado del duelo directo entre los equipos empatados.
  4. `FAIR_PLAY`: menor puntaje de tarjetas.
  5. Desempate final deterministico: orden alfabetico por nombre.
- **Suspensiones y Estadisticas Individuales:**
  - `is_suspended = true` si `reds > 0` o `(yellows > 0 && yellows % yellow_cards_suspension == 0)`.
- **Cuadro de Honor:**
  - *Pichichi:* Top jugadores por `goals` DESC.
  - *Valla Menos Vencida:* Top arqueros (`is_goalkeeper = true` y `matches_played > 0`) ordenados por `goals_conceded / matches_played` ASC.
  - *MVP del Torneo:* Top jugadores por cantidad de premios `mvps` DESC.

### 3.7 `news` (Portal Home y Comunicados Oficiales)
Gestiona noticias, avisos de programacion, sanciones y resumen agregado para la portada (`/`):
- **Contenido:** `title`, `slug`, `summary`, `body_md`, `category` (`AVISO` | `TORNEO` | `RESULTADO` | `DISCIPLINA`), `is_pinned`, `is_published`, `published_at_utc` y `tournament_id` opcional (si es `NULL`, la noticia es global para toda la plataforma).
- **Agregador `GET /home`:** retorna en una sola llamada cacheada (Redis, TTL corto 5-15 s) los partidos `LIVE` en curso, los torneos activos/proximos con accesos directos y las ultimas noticias publicadas ordenadas por `is_pinned DESC, published_at_utc DESC`.

---

## 4. Diseno de API REST (v1)

Prefijo base: `/api/v1`. Formato JSON estandar con envoltorio `{ "data": ..., "meta": ... }` y errores normalizados RFC 7807 / `{ "error": { "code", "message", "details" } }`.

### Endpoints Publicos (Sin Auth)
| Metodo | Ruta | Descripcion |
| :--- | :--- | :--- |
| `GET` | `/home` | Agregado de portada: partidos `LIVE` globales, torneos activos/proximos y noticias recientes |
| `GET` | `/news` | Listado paginado de noticias (`?tournamentSlug=&category=`) |
| `GET` | `/tournaments/:slug` | Configuracion publica, reglas y resumen del torneo |
| `GET` | `/tournaments/:slug/standings` | Tabla de posiciones calculada y criterios aplicados |
| `GET` | `/tournaments/:slug/matches` | Calendario, partido en vivo destacado y resultados |
| `GET` | `/tournaments/:slug/matches/:matchId` | Detalle de acta y linea de tiempo de eventos |
| `GET` | `/tournaments/:slug/players` | Directorio oficial filtrable (`?teamId=&q=`) con estadisticas |
| `GET` | `/tournaments/:slug/players/:playerId/events` | Reporte del jugador: sus eventos de mesa (anulados incluidos) y sus MVP, por partido |
| `GET` | `/tournaments/:slug/awards` | Cuadro de honor (Pichichi, Valla Menos Vencida, MVP) |
| `GET` | `/time` | Hora autoritativa del servidor UTC para calcular *clock skew* |

### Endpoints de Autenticacion y Capitanes
| Metodo | Ruta | Rol | Descripcion |
| :--- | :--- | :--- | :--- |
| `POST` | `/auth/login` | Publico | Login de Admin o Arbitro (retorna access + refresh) |
| `POST` | `/auth/refresh` | Auth | Renovacion de access token |
| `POST` | `/invitations/redeem` | Publico | Canjea token + crea equipo + define PIN de capitan |
| `POST` | `/auth/captain/login` | Publico | Re-ingreso de capitan con codigo de equipo/token + PIN |
| `GET` | `/captain/team` | `CAPTAIN` | Obtiene plantilla actual y estado de `registration_deadline` |
| `POST` | `/captain/players` | `CAPTAIN` | Inscribe jugador (valida deadline, dorsal, cupo) |
| `PATCH` | `/captain/players/:playerId` | `CAPTAIN` | Edita jugador o transfiere capitania |
| `DELETE` | `/captain/players/:playerId` | `CAPTAIN` | Elimina jugador antes del cierre |

### Endpoints de Administracion (`ADMIN`)
| Metodo | Ruta | Descripcion |
| :--- | :--- | :--- |
| `POST` | `/admin/tournaments` | Crea nuevo torneo/edicion |
| `PATCH` | `/admin/tournaments/:id/config` | Actualiza parametros generales, reglas futsal, disciplina y desempate |
| `POST` | `/admin/tournaments/:id/invitations` | Genera token de invitacion para urbanizacion |
| `GET` | `/admin/tournaments/:id/invitations` | Lista tokens y estado de canje |
| `POST` | `/admin/tournaments/:id/matches` | Programa partido manual |
| `POST` | `/admin/tournaments/:id/matches/round-robin` | Genera todos contra todos faltantes |
| `PATCH` | `/admin/matches/:matchId/override` | Edicion administrativa de marcador/estado |
| `POST` | `/admin/news` | Crea noticia o comunicado (global o ligado a un torneo) |
| `PATCH` | `/admin/news/:newsId` | Edita, fija (`is_pinned`) o publica/despublica una noticia |
| `DELETE` | `/admin/news/:newsId` | Elimina una noticia |

### Endpoints de Mesa Tecnica y Sync Offline (`REFEREE` / `ADMIN`)
| Metodo | Ruta | Descripcion |
| :--- | :--- | :--- |
| `POST` | `/mesa/matches/:matchId/claim` | Reclama rol en mesa (`CLOCK` o `EVENTS`) para la sesion del dispositivo |
| `POST` | `/mesa/matches/:matchId/clock` | Acciones `START`, `PAUSE`, `SWITCH_PERIOD`, `TIMEOUT`, `FINISH` |
| `POST` | `/mesa/matches/:matchId/events` | Registra `GOAL`, `FOUL`, `YELLOW`, `RED` |
| `POST` | `/mesa/matches/:matchId/events/:eventId/undo` | Anula evento logicamente y revierte marcador |
| `POST` | `/mesa/matches/:matchId/sync` | Sincronizacion por lotes de cola offline (`mutations[]`) |

---

## 5. Arquitectura en Tiempo Real (WebSockets)

El backend mantiene un **WS Hub** en memoria (respaldado por Redis Pub/Sub si hay multiples replicas) con dos tipos de salas:

1. **Sala de Torneo (`/ws/tournaments/:slug/public`):**
   - Solo lectura; abierta a visores y directorio de jugadores.
   - Emite eventos ligeros: `MATCH_SCORE_UPDATED`, `MATCH_CLOCK_SYNC`, `MATCH_EVENT_ADDED`, `MATCH_EVENT_VOIDED`, `MATCH_FINISHED`, `STANDINGS_INVALIDATED`.
   - Heartbeat ping/pong cada 25 segundos.
2. **Sala de Mesa Tecnica (`/ws/matches/:matchId/mesa`):**
   - Requiere JWT `REFEREE` o `ADMIN`.
   - Mantiene presencia de operadores activos (`operator_clock_connected`, `operator_events_connected`).
   - Transmite comandos en tiempo real y confirma recepcion (`COMMAND_ACK`) con la version actualizada del partido (`state_version`).

---

## 6. Concurrencia Dual y Sincronizacion Offline-First

Para soportar **2 dispositivos simultaneos en mesa** y **perdida temporal de conexion en cancha**:

### 6.1 Segregacion de Comandos (Zero-Conflict by Design)
- **Dispositivo A (`OPERATOR_CLOCK`):** unicamente puede mutar cronometro, cambio de periodo, solicitud de timeout y cierre del partido (`FINISH`).
- **Dispositivo B (`OPERATOR_EVENTS`):** unicamente puede registrar goles, faltas acumuladas, tarjetas y deshacer eventos.
- Excepcion controlada: cuando el torneo usa reloj `STOPPAGE` y el Operador 2 registra una falta o el Operador 1 registra un timeout, la transicion de pausa del reloj ocurre de forma **atomica en base de datos**, incrementando `state_version` y notificando a ambas tablets por WebSocket.

### 6.2 Idempotencia y Cola Offline (`/sync`)
Cada mutacion originada en el frontend lleva:
- `client_mutation_id` (UUID v4 generado al tocar el boton en cancha).
- `device_id` y `operator_role` (`CLOCK` | `EVENTS`).
- `client_occurred_at_ms` y `local_match_elapsed_ms` (captura el minuto exacto aunque no haya red).

Al ejecutarse `/mesa/matches/:matchId/sync`:
1. El servidor abre una transaccion PostgreSQL y bloquea la fila del partido (`SELECT ... FOR UPDATE`).
2. Verifica cada `client_mutation_id` contra una tabla `processed_mutations` (o columna unica en eventos). Si ya existe, la omite devolviendo su resultado previo (idempotencia).
3. Aplica las mutaciones nuevas en orden cronologico local, respetando el estado actual (por ejemplo, si el partido ya fue cerrado por Admin/Operador 1 como `FINISHED`, las mutaciones tardias conflictivas se marcan como `REJECTED_MATCH_FINISHED` para revision en UI sin romper el lote).
4. Incrementa `match.state_version`, confirma la transaccion y publica un snapshot canonico al WS Hub.

---

## 7. Seguridad, Rendimiento y Observabilidad

- **Rate Limiting (Redis):**
  - Endpoints publicos: limite por IP con cache HTTP corto (`Cache-Control: public, max-age=3, stale-while-revalidate=10`) en tabla de posiciones y rankings.
  - Endpoints sensibles (`/auth/login`, `/invitations/redeem`, `/auth/captain/login`): limite estricto anti fuerza bruta (ej. 5 intentos/min por IP/token).
- **Validacion Estricta:** validacion de esquemas JSON, limites maximos de payload (64 KB) y sanitizacion de entradas.
- **Observabilidad:** logs estructurados en JSON con `request_id`, `tournament_id`, `match_id`, `operator_role` y latencia; endpoint `/healthz` (liveness) y `/readyz` (PostgreSQL + Redis check).
