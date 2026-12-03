-- =====================================================================
-- 0002_indexes.up.sql
-- Indices de rendimiento definidos en docs/04-base-de-datos.md seccion 5.
--
-- Se aplican en una migracion aparte porque 0001 ya fue aplicada en los
-- entornos existentes: las migraciones aplicadas nunca se editan.
-- =====================================================================

-- Listar tokens disponibles y contar cupos en el Panel Admin.
CREATE INDEX IF NOT EXISTS idx_invitations_tournament_status
    ON invitations (tournament_id, status);

-- Carga rapida de equipos para selector y calculo de tabla.
CREATE INDEX IF NOT EXISTS idx_teams_tournament
    ON teams (tournament_id);

-- Feed publico, ubicacion instantanea de partidos LIVE y calendario.
CREATE INDEX IF NOT EXISTS idx_matches_tournament_schedule
    ON matches (tournament_id, status, scheduled_at_utc);

-- Linea de tiempo de acta en vivo, excluyendo eventos anulados.
-- Es un indice parcial: solo indexa eventos activos, que son los que se leen.
CREATE INDEX IF NOT EXISTS idx_match_events_active_match
    ON match_events (match_id, occurred_at_utc)
    WHERE voided_at_utc IS NULL;

-- Agregacion veloz de Pichichi, tarjetas, Fair Play y suspensiones.
CREATE INDEX IF NOT EXISTS idx_match_events_tournament_stats
    ON match_events (tournament_id, event_type, player_id)
    WHERE voided_at_utc IS NULL;

-- Diagnostico de sincronizaciones offline por partido.
CREATE INDEX IF NOT EXISTS idx_processed_mutations_match
    ON processed_mutations (match_id, processed_at_utc DESC);

-- Carga rapida de portada y feed de noticias publicadas.
-- Parcial por is_published: el listado publico siempre filtra por ese estado.
CREATE INDEX IF NOT EXISTS idx_news_posts_published
    ON news_posts (is_pinned DESC, published_at_utc DESC)
    WHERE is_published = TRUE;
