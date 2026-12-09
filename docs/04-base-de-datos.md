# 04. Arquitectura de Base de Datos — Copa Inter-Urbanizaciones Futsal

## 1. Motor y Principios de Diseno

La capa de persistencia utiliza **PostgreSQL 16** (accedida desde Go mediante `pgx/v5` + `sqlc` con tipado estatico en compilacion). El diseno garantiza:

1. **Aislamiento Multi-Torneo en Base de Datos:** mediante llaves foraneas compuestas `(team_id, tournament_id)` se impide a nivel de motor SQL que un jugador o partido cruce equipos de torneos distintos.
2. **Invariantes Fisicas y Reglas de Negocio:** restricciones `CHECK`, indices unicos parciales (`uq_players_single_captain_per_team`) e invariantes sobre el reloj (`clock_is_running` coherente con `clock_started_at_utc` y estado `LIVE`).
3. **Auditoria y Anulacion Logica (`UNDO`):** los eventos de partido nunca se eliminan fisicamente al presionar *Deshacer*; se marcan con `voided_at_utc` y se recalculan las proyecciones dentro de la misma transaccion ACID.
4. **Idempotencia Offline-First:** la tabla `processed_mutations` (combinada con `client_mutation_id` unico) garantiza que las colas `Outbox` enviadas tras reconexiones de cancha se apliquen exactamente una vez.

---

## 2. Diagrama Entidad-Relacion (ERD)

```mermaid
erDiagram
    USERS ||--o{ TOURNAMENTS : creates
    USERS ||--o{ TOURNAMENT_STAFF : assigned_to
    TOURNAMENTS ||--o{ TOURNAMENT_STAFF : has_staff
    TOURNAMENTS ||--o{ INVITATIONS : generates
    TOURNAMENTS ||--o{ TEAMS : registers
    INVITATIONS ||--o| TEAMS : redeems_into
    TEAMS ||--o{ PLAYERS : has_roster
    TOURNAMENTS ||--o{ MATCHES : schedules
    TOURNAMENTS ||--o{ NEWS_POSTS : publishes
    USERS ||--o{ NEWS_POSTS : authors
    TEAMS ||--o{ MATCHES : plays_home_away
    MATCHES ||--o{ MATCH_EVENTS : records
    PLAYERS ||--o{ MATCH_EVENTS : involved_in
    PLAYERS ||--o{ MATCHES : mvp_of
    MATCHES ||--o{ PROCESSED_MUTATIONS : deduplicates
    USERS ||--o{ REFRESH_TOKENS : owns

    TOURNAMENTS {
        uuid id PK
        text slug UK
        text name
        text status
        smallint max_teams
        smallint min_players
        smallint max_players
        timestamptz registration_deadline_utc
        smallint half_duration_minutes
        text clock_type
        smallint timeouts_per_half
        smallint accumulated_fouls_limit
        smallint yellow_cards_suspension
        smallint red_card_penalty_minutes
        text_array tiebreakers
    }

    INVITATIONS {
        uuid id PK
        uuid tournament_id FK
        text token UK
        text urbanization
        text status
        timestamptz redeemed_at_utc
    }

    TEAMS {
        uuid id PK
        uuid tournament_id FK
        uuid invitation_id FK
        text name
        text urbanization
        char color_hex
        text access_code
        text captain_pin_hash
    }

    PLAYERS {
        uuid id PK
        uuid tournament_id FK
        uuid team_id FK
        text full_name
        smallint jersey_number
        boolean is_goalkeeper
        boolean is_captain
    }

    MATCHES {
        uuid id PK
        uuid tournament_id FK
        uuid home_team_id FK
        uuid away_team_id FK
        uuid mvp_player_id FK
        text phase
        timestamptz scheduled_at_utc
        text status
        smallint home_score
        smallint away_score
        smallint home_fouls_period
        smallint away_fouls_period
        smallint home_timeouts_period
        smallint away_timeouts_period
        smallint clock_period
        boolean clock_is_running
        timestamptz clock_started_at_utc
        bigint clock_accumulated_ms
        bigint state_version
    }

    MATCH_EVENTS {
        uuid id PK
        uuid tournament_id FK
        uuid match_id FK
        uuid team_id FK
        uuid player_id FK
        uuid client_mutation_id UK
        text event_type
        smallint period
        smallint match_minute
        bigint elapsed_ms_in_period
        jsonb metadata
        timestamptz occurred_at_utc
        timestamptz voided_at_utc
    }

    NEWS_POSTS {
        uuid id PK
        uuid tournament_id FK
        uuid author_user_id FK
        text title
        text slug UK
        text category
        text summary
        text body_md
        boolean is_pinned
        boolean is_published
        timestamptz published_at_utc
    }
```

---

## 3. Diccionario de Tablas y Reglas de Integridad

### 3.1 Identidad y Permisos (`users`, `tournament_staff`, `refresh_tokens`)
- **`users`**: cuentas de `ADMIN` y `REFEREE` con `email` insensible a mayusculas (`citext`), `password_hash` en Argon2id y flag `is_active`.
- **`tournament_staff`**: relacion N:M que restringe que administradores y arbitros operan sobre cada torneo (`ADMIN` | `REFEREE`).
- **`refresh_tokens`**: almacena hashes SHA-256 de tokens de refresco para revocacion inmediata de sesiones.

### 3.2 Configuracion Multi-Torneo (`tournaments`)
Centraliza todas las reglas configurables del prototipo sin quemar constantes en codigo:
- **Inscripcion:** `max_teams` (>= 2), `min_players` (>= 3), `max_players` (>= `min_players`), `registration_deadline_utc`.
- **Reglas Futsal:** `half_duration_minutes` (5..45), `clock_type` (`RUNNING` | `STOPPAGE`), `timeouts_per_half` (>= 0), `accumulated_fouls_limit` (>= 3).
- **Disciplina y Desempates:** `yellow_cards_suspension` (>= 1), `red_card_penalty_minutes` (>= 1) y `tiebreakers TEXT[]` validado contra el conjunto `{GOAL_DIFF, GOALS_FOR, HEAD_TO_HEAD, FAIR_PLAY}`.

### 3.3 Invitaciones, Equipos y Plantillas (`invitations`, `teams`, `players`)
- **`invitations`**: `token` unico global (ej. `INV-BOSQUE-26`) para resolucion directa de URLs `?invite=TOKEN`. Estados: `AVAILABLE`, `REDEEMED`, `REVOKED`.
- **`teams`**: conserva `invitation_id` (`UNIQUE`, nullable si fue creado directo por Admin), `color_hex` validado por regex `^#[0-9A-Fa-f]{6}$`, `access_code` legible por torneo y `captain_pin_hash` (Argon2id del PIN del capitan, de la longitud configurada en `CAPTAIN_PIN_LENGTH`: 6 digitos por defecto). Expone `UNIQUE (id, tournament_id)` para integridad referencial compuesta.
- **`players`**:
  - Llave foranea compuesta `(team_id, tournament_id) REFERENCES teams(id, tournament_id)`.
  - `UNIQUE (team_id, jersey_number)` con `CHECK (jersey_number BETWEEN 1 AND 99)`.
  - Indice unico parcial `WHERE is_captain = true` sobre `team_id` para garantizar un unico capitan marcado por plantilla.

### 3.4 Partidos, Eventos y Sync Offline (`matches`, `match_events`, `processed_mutations`)
- **`matches`**:
  - `CHECK (home_team_id <> away_team_id)` y FKs compuestas contra `teams(id, tournament_id)`.
  - Invariante estricta del reloj autoritativo:
    - Si `clock_is_running = true`, entonces `clock_started_at_utc IS NOT NULL` y `status = 'LIVE'`.
    - Si `clock_is_running = false`, entonces `clock_started_at_utc IS NULL`.
  - Campos de presencia/control dual: `clock_operator_device_id`, `events_operator_device_id` y `state_version` (optimistic locking / secuencia de broadcast).
- **`match_events`**:
  - Registra `GOAL`, `YELLOW`, `RED`, `FOUL`, `TIMEOUT`, `PERIOD_SWITCH`, `ADMIN_OVERRIDE`.
  - Indice unico sobre `client_mutation_id` (`WHERE client_mutation_id IS NOT NULL`).
  - `voided_at_utc` y `voided_by_user_id` preservan historial completo cuando el Operador 2 pulsa *Deshacer*.
- **`processed_mutations`**:
  - Almacena cada comando sincronizado via `/sync` (incluidos comandos de reloj sin fila en `match_events` como `START`, `PAUSE`, `SWITCH_PERIOD`, `FINISH`) con su estado final (`APPLIED`, `REJECTED_CONFLICT`, `REJECTED_MATCH_FINISHED`).

### 3.5 Noticias y Comunicados (`news_posts`)
- **`news_posts`**:
  - Permite publicar novedades globales (`tournament_id IS NULL`) o asociadas a un torneo especifico para alimentar la portada `/` y `/noticias`.
  - Soporta categorias (`AVISO`, `TORNEO`, `RESULTADO`, `DISCIPLINA`), fijado superior (`is_pinned`) y flujo borrador/publicado (`is_published`, `published_at_utc`).

---

## 4. Esquema DDL Completo (PostgreSQL 16)

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- 1. USUARIOS Y SESIONES
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           CITEXT NOT NULL UNIQUE,
    full_name       TEXT NOT NULL,
    password_hash   TEXT NOT NULL,
    role            TEXT NOT NULL CHECK (role IN ('ADMIN', 'REFEREE')),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at_utc  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at_utc  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE refresh_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash      TEXT NOT NULL UNIQUE,
    expires_at_utc  TIMESTAMPTZ NOT NULL,
    revoked_at_utc  TIMESTAMPTZ,
    created_at_utc  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 2. TORNEOS Y REGLAS CONFIGURABLES
CREATE TABLE tournaments (
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                        TEXT NOT NULL UNIQUE,
    name                        TEXT NOT NULL,
    status                      TEXT NOT NULL DEFAULT 'OPEN'
                                CHECK (status IN ('DRAFT', 'OPEN', 'IN_PROGRESS', 'FINISHED')),
    created_by_user_id          UUID REFERENCES users(id) ON DELETE SET NULL,
    max_teams                   SMALLINT NOT NULL DEFAULT 8 CHECK (max_teams BETWEEN 2 AND 64),
    min_players                 SMALLINT NOT NULL DEFAULT 5 CHECK (min_players >= 3),
    max_players                 SMALLINT NOT NULL DEFAULT 12 CHECK (max_players >= min_players AND max_players <= 30),
    registration_deadline_utc   TIMESTAMPTZ NOT NULL,
    half_duration_minutes       SMALLINT NOT NULL DEFAULT 15 CHECK (half_duration_minutes BETWEEN 5 AND 45),
    clock_type                  TEXT NOT NULL DEFAULT 'STOPPAGE' CHECK (clock_type IN ('RUNNING', 'STOPPAGE')),
    timeouts_per_half           SMALLINT NOT NULL DEFAULT 1 CHECK (timeouts_per_half BETWEEN 0 AND 5),
    accumulated_fouls_limit     SMALLINT NOT NULL DEFAULT 5 CHECK (accumulated_fouls_limit BETWEEN 3 AND 15),
    yellow_cards_suspension     SMALLINT NOT NULL DEFAULT 2 CHECK (yellow_cards_suspension BETWEEN 1 AND 10),
    red_card_penalty_minutes    SMALLINT NOT NULL DEFAULT 2 CHECK (red_card_penalty_minutes BETWEEN 1 AND 10),
    tiebreakers                 TEXT[] NOT NULL DEFAULT ARRAY['GOAL_DIFF', 'GOALS_FOR', 'HEAD_TO_HEAD', 'FAIR_PLAY'],
    created_at_utc              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at_utc              TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_tiebreakers_valid CHECK (
        tiebreakers <@ ARRAY['GOAL_DIFF', 'GOALS_FOR', 'HEAD_TO_HEAD', 'FAIR_PLAY']::TEXT[]
        AND cardinality(tiebreakers) >= 1
    )
);

CREATE TABLE tournament_staff (
    tournament_id   UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            TEXT NOT NULL CHECK (role IN ('ADMIN', 'REFEREE')),
    assigned_at_utc TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (tournament_id, user_id)
);

-- 3. INVITACIONES, EQUIPOS Y JUGADORES
CREATE TABLE invitations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id   UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    token           TEXT NOT NULL UNIQUE,
    urbanization    TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'AVAILABLE'
                    CHECK (status IN ('AVAILABLE', 'REDEEMED', 'REVOKED')),
    redeemed_at_utc TIMESTAMPTZ,
    created_at_utc  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE teams (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id    UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    invitation_id    UUID UNIQUE REFERENCES invitations(id) ON DELETE SET NULL,
    name             TEXT NOT NULL,
    urbanization     TEXT NOT NULL,
    color_hex        CHAR(7) NOT NULL DEFAULT '#10b981' CHECK (color_hex ~ '^#[0-9A-Fa-f]{6}$'),
    captain_name     TEXT NOT NULL,
    access_code      TEXT NOT NULL,
    captain_pin_hash TEXT NOT NULL,
    created_at_utc   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at_utc   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, tournament_id),
    UNIQUE (tournament_id, name),
    UNIQUE (tournament_id, access_code)
);

CREATE TABLE players (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id   UUID NOT NULL,
    team_id         UUID NOT NULL,
    full_name       TEXT NOT NULL,
    jersey_number   SMALLINT NOT NULL CHECK (jersey_number BETWEEN 1 AND 99),
    is_goalkeeper   BOOLEAN NOT NULL DEFAULT FALSE,
    is_captain      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at_utc  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at_utc  TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (team_id, tournament_id) REFERENCES teams(id, tournament_id) ON DELETE CASCADE,
    UNIQUE (id, tournament_id),
    UNIQUE (team_id, jersey_number)
);

CREATE UNIQUE INDEX uq_players_single_captain_per_team
    ON players (team_id) WHERE is_captain = TRUE;

-- 4. PARTIDOS, EVENTOS DE MESA Y SYNC OFFLINE
CREATE TABLE matches (
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id               UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    phase                       TEXT NOT NULL,
    scheduled_at_utc            TIMESTAMPTZ NOT NULL,
    status                      TEXT NOT NULL DEFAULT 'SCHEDULED'
                                CHECK (status IN ('SCHEDULED', 'LIVE', 'FINISHED')),
    home_team_id                UUID NOT NULL,
    away_team_id                UUID NOT NULL,
    home_score                  SMALLINT NOT NULL DEFAULT 0 CHECK (home_score >= 0),
    away_score                  SMALLINT NOT NULL DEFAULT 0 CHECK (away_score >= 0),
    home_fouls_period           SMALLINT NOT NULL DEFAULT 0 CHECK (home_fouls_period >= 0),
    away_fouls_period           SMALLINT NOT NULL DEFAULT 0 CHECK (away_fouls_period >= 0),
    home_timeouts_period        SMALLINT NOT NULL DEFAULT 0 CHECK (home_timeouts_period >= 0),
    away_timeouts_period        SMALLINT NOT NULL DEFAULT 0 CHECK (away_timeouts_period >= 0),
    mvp_player_id               UUID,
    clock_period                SMALLINT NOT NULL DEFAULT 1 CHECK (clock_period IN (1, 2)),
    clock_is_running            BOOLEAN NOT NULL DEFAULT FALSE,
    clock_started_at_utc        TIMESTAMPTZ,
    clock_accumulated_ms        BIGINT NOT NULL DEFAULT 0 CHECK (clock_accumulated_ms >= 0),
    state_version               BIGINT NOT NULL DEFAULT 1 CHECK (state_version >= 1),
    clock_operator_device_id    TEXT,
    clock_operator_claimed_at   TIMESTAMPTZ,
    events_operator_device_id   TEXT,
    events_operator_claimed_at  TIMESTAMPTZ,
    created_at_utc              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at_utc              TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (home_team_id, tournament_id) REFERENCES teams(id, tournament_id) ON DELETE RESTRICT,
    FOREIGN KEY (away_team_id, tournament_id) REFERENCES teams(id, tournament_id) ON DELETE RESTRICT,
    FOREIGN KEY (mvp_player_id, tournament_id) REFERENCES players(id, tournament_id) ON DELETE SET NULL,
    CONSTRAINT chk_distinct_teams CHECK (home_team_id <> away_team_id),
    CONSTRAINT chk_clock_consistency CHECK (
        (clock_is_running = TRUE AND clock_started_at_utc IS NOT NULL AND status = 'LIVE')
        OR
        (clock_is_running = FALSE AND clock_started_at_utc IS NULL)
    )
);

CREATE TABLE match_events (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id           UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    match_id                UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    event_type              TEXT NOT NULL CHECK (
                                event_type IN ('GOAL', 'YELLOW', 'RED', 'FOUL', 'TIMEOUT', 'PERIOD_SWITCH', 'ADMIN_OVERRIDE')
                            ),
    team_id                 UUID,
    player_id               UUID,
    period                  SMALLINT NOT NULL CHECK (period IN (1, 2)),
    match_minute            SMALLINT NOT NULL CHECK (match_minute >= 1),
    elapsed_ms_in_period    BIGINT NOT NULL DEFAULT 0 CHECK (elapsed_ms_in_period >= 0),
    metadata                JSONB NOT NULL DEFAULT '{}'::jsonb,
    client_mutation_id      UUID,
    recorded_by_user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
    device_id               TEXT,
    occurred_at_utc         TIMESTAMPTZ NOT NULL DEFAULT now(),
    voided_at_utc           TIMESTAMPTZ,
    voided_by_user_id       UUID REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (team_id, tournament_id) REFERENCES teams(id, tournament_id) ON DELETE RESTRICT,
    FOREIGN KEY (player_id, tournament_id) REFERENCES players(id, tournament_id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX uq_match_events_client_mutation
    ON match_events (client_mutation_id) WHERE client_mutation_id IS NOT NULL;

CREATE TABLE processed_mutations (
    client_mutation_id      UUID PRIMARY KEY,
    match_id                UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    operator_role           TEXT NOT NULL CHECK (operator_role IN ('CLOCK', 'EVENTS', 'ADMIN')),
    command_type            TEXT NOT NULL,
    device_id               TEXT NOT NULL,
    status                  TEXT NOT NULL CHECK (
                                status IN ('APPLIED', 'REJECTED_CONFLICT', 'REJECTED_MATCH_FINISHED')
                            ),
    result_state_version    BIGINT,
    processed_at_utc        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 5. NOTICIAS Y COMUNICADOS DEL PORTAL HOME
CREATE TABLE news_posts (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id       UUID REFERENCES tournaments(id) ON DELETE SET NULL,
    author_user_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    title               TEXT NOT NULL,
    slug                TEXT NOT NULL UNIQUE,
    category            TEXT NOT NULL DEFAULT 'AVISO'
                        CHECK (category IN ('AVISO', 'TORNEO', 'RESULTADO', 'DISCIPLINA')),
    summary             TEXT NOT NULL,
    body_md             TEXT NOT NULL,
    is_pinned           BOOLEAN NOT NULL DEFAULT FALSE,
    is_published        BOOLEAN NOT NULL DEFAULT FALSE,
    published_at_utc    TIMESTAMPTZ,
    created_at_utc      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at_utc      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_news_published_at CHECK (
        (is_published = FALSE) OR (published_at_utc IS NOT NULL)
    )
);
```

---

## 5. Estrategia de Indices y Consultas Criticas

| Indice | Columnas / Filtro | Proposito |
| :--- | :--- | :--- |
| `idx_invitations_tournament_status` | `(tournament_id, status)` | Listar tokens disponibles y contar cupos en Panel Admin |
| `idx_teams_tournament` | `(tournament_id)` | Carga rapida de equipos para selector y calculo de tabla |
| `idx_players_team_number` | `(team_id, jersey_number)` | Renderizado ordenado de plantilla y modal de dorsal en mesa |
| `idx_matches_tournament_schedule` | `(tournament_id, status, scheduled_at_utc)` | Feed publico, ubicacion instantanea de partidos `LIVE` y calendario |
| `idx_match_events_active_match` | `(match_id, occurred_at_utc) WHERE voided_at_utc IS NULL` | Linea de tiempo de acta en vivo excluyendo eventos anulados |
| `idx_match_events_tournament_stats` | `(tournament_id, event_type, player_id) WHERE voided_at_utc IS NULL` | Agregacion veloz de Pichichi, tarjetas, Fair Play y suspensiones |
| `idx_processed_mutations_match` | `(match_id, processed_at_utc DESC)` | Diagnostico de sincronizaciones offline por partido |
| `idx_news_posts_published` | `(is_pinned DESC, published_at_utc DESC) WHERE is_published = TRUE` | Carga rapida de portada `/` y feed de noticias publicadas |

```sql
CREATE INDEX idx_invitations_tournament_status ON invitations (tournament_id, status);
CREATE INDEX idx_teams_tournament ON teams (tournament_id);
CREATE INDEX idx_matches_tournament_schedule ON matches (tournament_id, status, scheduled_at_utc);
CREATE INDEX idx_match_events_active_match ON match_events (match_id, occurred_at_utc) WHERE voided_at_utc IS NULL;
CREATE INDEX idx_match_events_tournament_stats ON match_events (tournament_id, event_type, player_id) WHERE voided_at_utc IS NULL;
CREATE INDEX idx_processed_mutations_match ON processed_mutations (match_id, processed_at_utc DESC);
CREATE INDEX idx_news_posts_published ON news_posts (is_pinned DESC, published_at_utc DESC) WHERE is_published = TRUE;
```

---

## 6. Transacciones Criticas y Concurrencia

### 6.1 Canje Atomico de Invitacion (`POST /invitations/redeem`)
1. `SELECT ... FROM invitations WHERE token = $1 FOR UPDATE` -> verifica `status = 'AVAILABLE'`.
2. Verifica conteo de equipos `< tournament.max_teams`.
3. `UPDATE invitations SET status = 'REDEEMED', redeemed_at_utc = now()`.
4. `INSERT INTO teams ...` y `INSERT INTO players (..., is_captain = TRUE)`.

### 6.2 Comando de Mesa y Sync Offline (`POST /mesa/...`)
1. `SELECT ... FROM matches WHERE id = $1 FOR UPDATE` (bloqueo pesimista por fila de partido, evitando race conditions entre Operador 1 y Operador 2).
2. Si existe `client_mutation_id` en `processed_mutations`, retorna inmediatamente el resultado previo (idempotencia).
3. Aplica transicion de reloj/evento (ej. si `clock_type = 'STOPPAGE'` y llega `FOUL` o `TIMEOUT` con `clock_is_running = TRUE`, calcula `delta`, actualiza `clock_accumulated_ms` y pone `clock_is_running = FALSE` en el mismo `UPDATE`).
4. Incrementa `state_version = state_version + 1`, inserta en `match_events` y `processed_mutations`, hace `COMMIT` y publica al WebSocket Hub.

### 6.3 Calculo de Estadisticas y Suspensiones
- Las vistas publicas (`standings`, `players`, `awards`) consultan `matches` (`status IN ('LIVE', 'FINISHED')`) y `match_events` (`voided_at_utc IS NULL`) en una lectura consistente, cacheada brevemente en memoria/Redis (invalidada en cada evento `GOAL`, `YELLOW`, `RED`, `FINISH` o `ADMIN_OVERRIDE`).
- Para torneos de escala comunitaria (<= 64 equipos, cientos de eventos por torneo), el calculo en memoria en Go sobre los eventos activos del torneo tarda < 1 ms, garantizando consistencia exacta con los criterios de desempate dinamicos sin necesidad de mantener triggers complejos de tablas materializadas.

---

## 7. Estrategia de Migraciones y Backups

- **Migraciones:** archivos SQL secuenciales versionados (`0001_init.up.sql` / `0001_init.down.sql`) ejecutados con `goose` o `golang-migrate` antes del arranque de la API.
- **Respaldo:** `pg_dump` automatizado diario en formato comprimido + WAL archiving para recuperacion *point-in-time* en torneos activos.
