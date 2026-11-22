-- =============================================================================
-- Migration: 000001_init_schema.down.sql
-- Rollback for MARU Film & TV Series Streaming Platform Schema
-- =============================================================================

DROP TABLE IF EXISTS watchlist_items;
DROP TABLE IF EXISTS series_episodes;
DROP TABLE IF EXISTS series_seasons;
DROP TABLE IF EXISTS series_genres;
DROP TABLE IF EXISTS series;
DROP TABLE IF EXISTS film_genres;
DROP TABLE IF EXISTS films;
DROP TABLE IF EXISTS genres;
DROP TABLE IF EXISTS users;
