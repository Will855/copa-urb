-- 0002_indexes.down.sql — revierte los indices de rendimiento.

DROP INDEX IF EXISTS idx_news_posts_published;
DROP INDEX IF EXISTS idx_processed_mutations_match;
DROP INDEX IF EXISTS idx_match_events_tournament_stats;
DROP INDEX IF EXISTS idx_match_events_active_match;
DROP INDEX IF EXISTS idx_matches_tournament_schedule;
DROP INDEX IF EXISTS idx_teams_tournament;
DROP INDEX IF EXISTS idx_invitations_tournament_status;
