-- =====================================================================
-- 0001_init.up.sql
-- Esquema base de FutsalPro (Copa Inter-Urbanizaciones).
-- Fuente unica de verdad. Generado a partir de docs/04-base-de-datos.md
-- =====================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- ---------------------------------------------------------------------
-- 1. IDENTIDAD Y PERMISOS
-- ---------------------------------------------------------------------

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

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens (user_id) WHERE revoked_at_utc IS NULL;

-- ---------------------------------------------------------------------
-- 2. TORNEOS Y REGLAS CONFIGURABLES
-- ---------------------------------------------------------------------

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

-- ---------------------------------------------------------------------
-- 3. INVITACIONES, EQUIPOS Y JUGADORES
-- ---------------------------------------------------------------------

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

-- Un unico capitan por plantilla.
CREATE UNIQUE INDEX uq_players_single_captain_per_team
    ON players (team_id) WHERE is_captain = TRUE;

-- ---------------------------------------------------------------------
-- 4. PARTIDOS, EVENTOS DE MESA Y SYNC OFFLINE
-- ---------------------------------------------------------------------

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

-- ---------------------------------------------------------------------
-- 5. NOTICIAS Y COMUNICADOS DEL PORTAL HOME
-- ---------------------------------------------------------------------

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
