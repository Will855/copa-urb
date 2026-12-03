-- =====================================================================
-- 0003_match_events_mutation_unique.up.sql
-- Indice unico parcial sobre match_events.client_mutation_id.
--
-- Definido en docs/04-base-de-datos.md seccion 3.4: garantiza a nivel de
-- motor que una misma mutacion de la cola offline no pueda insertar dos
-- eventos, incluso si la logica de idempotencia de la aplicacion fallara.
--
-- Es parcial (WHERE client_mutation_id IS NOT NULL) porque los eventos
-- generados por el servidor (ADMIN_OVERRIDE, correcciones) no llevan
-- client_mutation_id y no deben colisionar entre si.
-- =====================================================================

CREATE UNIQUE INDEX IF NOT EXISTS uq_match_events_client_mutation
    ON match_events (client_mutation_id)
    WHERE client_mutation_id IS NOT NULL;
