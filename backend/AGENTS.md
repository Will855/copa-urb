# AGENTS.md — FutsalPro Backend (Copa Inter-Urbanizaciones)

Contrato de construccion para TODOS los agentes que trabajen en este repo.
Leer completo antes de escribir codigo.

---

## 1. Objetivo

Backend del sistema **FutsalPro**: plataforma web multi-torneo, en tiempo real
y *offline-first* para una copa de futbol 5 (futsal) entre urbanizaciones.

Stack (decidido, no negociable):

| Capa | Tecnologia |
| :--- | :--- |
| Lenguaje | Go 1.22 |
| HTTP | `chi` v5 |
| WebSocket | `coder/websocket` |
| DB | PostgreSQL 16 + `pgx/v5` (SQL tipado a mano, sin ORM) |
| Cache / PubSub | Redis 7 (`redis/go-redis/v9`) |
| Auth | JWT HS256 + Argon2id |
| Migraciones | SQL versionado en `migrations/` |
| Tests | `testing` estandar + testify |

---

## 2. REGLA DURA: nada de archivos monoliticos

Este es el requisito mas importante del proyecto. No es una guia: es una
restriccion verificada mecanicamente por `scripts/check-structure.sh`, que
corre en CI y falla el build.

**Limites duros:**

- Maximo **400 lineas** por archivo `.go`.
- Maximo **40 KB** por archivo `.go`.
- Maximo **25 archivos `.go`** por directorio.
- Archivos con nombres genericos (`manager.go`, `utils.go`, `helpers.go`,
  `common.go`, `service.go`, `handler.go`, `types.go`) no pueden superar
  **150 lineas**.

**Como dividir en la practica:**

- Un archivo = **una responsabilidad**. Si el nombre del archivo necesita
  "and", esta mal dividido.
- Tipos relacionados van en `types.go` del paquete. Funciones de un mismo
  concepto van en archivos por concepto (`clock.go`, `events.go`, `sync.go`).
- Si un handler HTTP tiene mas de ~60 lineas, extrae la logica de negocio
  a un caso de uso en `usecase/` y deja el handler como adaptador delgado.
- Si un repositorio tiene mas de ~150 lineas, separalo por agregado
  (`tournament_repo.go`, `match_repo.go`, `team_repo.go`) en subpaquetes.
- Prefiere **muchos archivos chicos y cohesivos** sobre pocos archivos grandes.

Ejemplo de division correcta de un modulo `match`:

```
internal/domain/match/
  entity.go        # Match, MatchEvent, ClockState
  status.go        # maquina de estados SCHEDULED/LIVE/FINISHED
  clock.go         # logica del cronometro autoritativo
  events.go        # GOAL/YELLOW/RED/FOUL/TIMEOUT y sus reglas
  minute.go        # calculo de minuto oficial
  errors.go        # errores de dominio
```

---

## 3. Arquitectura: monolito modular hexagonal

```
cmd/api/                 # punto de entrada, DI manual, graceful shutdown
cmd/migrate/             # runner de migraciones
internal/
  shared/
    contract/            # tipos compartidos: roles, errores, envelope  (NO dominio)
    events/              # catalogo de eventos de dominio + bus
    ports/               # interfaces de infraestructura que consume el nucleo
  platform/              # config, logger, clock, idgen (infraestructura pura)
  domain/<modulo>/       # entidades y reglas puras. SIN imports de infra.
  usecase/<rol>/         # orquestacion transaccional. Usa solo puertos.
  adapters/
    http/<area>/         # handlers, DTOs, mapeo de request/response
    postgres/<modulo>/   # repositorios (implementan puertos)
    redis/               # cache, rate limiter, pubsub
    ws/                  # hub de salas
migrations/              # SQL versionado
```

**Reglas de dependencia (infrasible):**

1. `domain/` **no importa** `adapters/`, `platform/` ni ningun paquete
   externo de infraestructura. Solo `shared/contract`.
2. `usecase/` **no importa** `adapters/`. Depende de interfaces de
   `shared/ports` y de entidades de `domain/`.
3. `adapters/` importa `domain/` y `usecase/`, nunca al reves.
4. `shared/` no importa `domain/` ni `usecase/`.
5. Ningun `domain/<modulo>` importa otro `domain/<modulo>`. La comunicacion
   entre modulos se hace por `shared/events` (publicar/suscribir).

**Verificacion:** `go vet` no detecta esto. Si rompes una regla de capas,
el codigo no compilara de forma que se note, o un agente revisor lo marcara.

---

## 4. Patrones obligatorios

### 4.1 Errores

- El dominio **nunca** devuelve errores HTTP. Usa `*contract.AppError`.
- Errores de negocio: `contract.Validation`, `contract.NotFound`,
  `contract.Conflict`, `contract.Forbidden`, `contract.InvalidState`.
- Errores tecnicos: `contract.Internal(err)` — nunca filtres el detalle
  interno al cliente.
- Codigos de error estables en `contract` (`ErrValidation`, `ErrForbidden`, ...).

### 4.2 Transacciones

- Toda operacion que deba ser atomica usa `ports.TxManager.WithinTx`.
- Escrituras concurrentes sobre la misma fila usan `SELECT ... FOR UPDATE`.
- El repositorio usa `txManager.Resolve(ctx)` para obtener la querier:
  transaccion si hay, pool si no.

### 4.3 Idempotencia (offline-first)

- Todo comando de la mesa tecnica lleva `client_mutation_id` (UUID v4).
- `processed_mutations` garantiza aplicacion exactamente una vez.
- Si el `client_mutation_id` ya existe, devuelve el resultado previo.

### 4.4 Reloj autoritativo

- **Prohibido** llamar `time.Now()` en `domain/` o `usecase/`. Usa
  `platform/clock.Clock` inyectado.
- El reloj del partido se modela con transiciones de estado
  (`clock_is_running`, `clock_started_at_utc`, `clock_accumulated_ms`),
  **nunca** con un contador de ticks.

### 4.5 Multitenancy

- Toda entidad de negocio pertenece a un `tournament_id`.
- Ninguna regla de torneo (duracion, limite de faltas, tarjetas, desempates)
  se quema en codigo: se leen de la configuracion del torneo.

### 4.6 HTTP

- Responde siempre con el envelope de `adapters/http/respond`:
  `OK`, `OKWithMeta`, `Created`, `NoContent`, `Error`.
- Decodifica con `respond.DecodeJSON` / `respond.DecodeStrictJSON`
  (limite de 64 KB incluido).
- DTOs de request/response en archivos separados (`dto.go`), no en el handler.
- El handler no contiene logica de negocio: traduce HTTP <-> caso de uso.

### 4.7 WS

- El hub (`adapters/ws`) es el unico que escribe en sockets.
- Los modulos publican `shared/events.Event`; el hub enruta a las salas.
- Payload del WS: `events.Event` serializado a JSON.

### 4.8 Tests

- Cada caso de uso con reglas de negocio tiene test unitario.
- Usa `clock.NewFake(...)` para el tiempo; `testify` para aserciones.
- Casos criticos que DEBEN tener test: canje de invariacion, transiciones de
  reloj, calculo de minuto oficial, desempates, idempotencia de `/sync`,
  undo de evento, calculo de tabla de posiciones.

---

## 5. Base de datos

- `migrations/0001_init.up.sql` es la **fuente unica de verdad** del esquema.
- Si necesitas una tabla o columna nueva, **agrega una migracion nueva**
  (`0002_....up.sql` / `.down.sql`). Nunca edites una migracion aplicada.
- SQL tipado a mano con `pgx`. Sin ORM, sin sqlc.
- Indices segun `docs/04-base-de-datos.md` seccion 5.

---

## 6. Convenciones de codigo

- Nombre de paquete en minusculas, sin guiones: `roster`, `standings`.
- Errores de dominio tipados en `errors.go` del paquete, o `contract.AppError`.
- Comentarios en **espanol**, explaining *why* (no *what*).
- Sin numeros magicos: constantes con nombre.
- `context.Context` siempre como primer parametro.
- No ignores errores: o los manejas o los propagas con contexto (`fmt.Errorf("...: %w", err)`).
- `gofmt` siempre.

---

## 7. Como trabajar en este repo

1. Lee `AGENTS.md` (este archivo) y el doc de arquitectura de tu modulo
   en `../docs/`.
2. **No modifiques archivos fuera de tu modulo asignado.** El trabajo se
   reparte por modulos para evitar conflictos; si necesitas algo de otro
   modulo, publicalo por `shared/events` o pidelo.
3. Manten los archivos chicos. Corre `bash scripts/check-structure.sh` antes
   de terminar.
4. Corre `go build ./...` y `go test ./...` antes de reportar.
5. No commitees hasta que tu modulo compile y sus tests pasen.
