-- 0001_init.down.sql — reversa completa del esquema inicial.

DROP TABLE IF EXISTS news_posts;
DROP TABLE IF EXISTS processed_mutations;
DROP TABLE IF EXISTS match_events;
DROP TABLE IF EXISTS matches;
DROP TABLE IF EXISTS players;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS invitations;
DROP TABLE IF EXISTS tournament_staff;
DROP TABLE IF EXISTS tournaments;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;

DROP EXTENSION IF EXISTS citext;
DROP EXTENSION IF EXISTS pgcrypto;
