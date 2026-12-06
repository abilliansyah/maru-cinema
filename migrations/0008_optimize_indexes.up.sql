-- =============================================================================
-- Migration: 0008_optimize_indexes.up.sql
-- Drop redundant indexes covered by UNIQUE constraints and add FULLTEXT,
-- composite catalog, reverse genre, and watchlist indexes idempotently.
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Drop redundant indexes (already backed by UNIQUE constraints)
-- -----------------------------------------------------------------------------

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'users'
  AND index_name = 'idx_users_email';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE users DROP INDEX idx_users_email', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'genres'
  AND index_name = 'idx_genres_slug';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE genres DROP INDEX idx_genres_slug', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'films'
  AND index_name = 'idx_films_slug';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE films DROP INDEX idx_films_slug', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series'
  AND index_name = 'idx_series_slug';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE series DROP INDEX idx_series_slug', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- -----------------------------------------------------------------------------
-- 2. Add optimized FULLTEXT, composite catalog, reverse genre, and watchlist indexes
-- -----------------------------------------------------------------------------

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'films'
  AND index_name = 'ft_films_search';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE films ADD FULLTEXT INDEX ft_films_search (title, synopsis)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series'
  AND index_name = 'ft_series_title';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE series ADD FULLTEXT INDEX ft_series_title (title, original_title)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'films'
  AND index_name = 'idx_films_catalog';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE films ADD INDEX idx_films_catalog (licensed, release_year, published_at)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series'
  AND index_name = 'idx_series_catalog';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE series ADD INDEX idx_series_catalog (licensed, first_air_year, published_at)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'film_genres'
  AND index_name = 'idx_fg_genre_film';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE film_genres ADD INDEX idx_fg_genre_film (genre_id, film_id)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series_genres'
  AND index_name = 'idx_sg_genre_series';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE series_genres ADD INDEX idx_sg_genre_series (genre_id, series_id)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'watchlist_items'
  AND index_name = 'idx_watchlist_user_added';
SET @sql = IF(@idx_exists = 0, 'ALTER TABLE watchlist_items ADD INDEX idx_watchlist_user_added (user_id, added_at)', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
