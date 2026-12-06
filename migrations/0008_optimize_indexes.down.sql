-- =============================================================================
-- Migration: 0008_optimize_indexes.down.sql
-- Idempotently drop the 7 optimization indexes added in 0008_optimize_indexes.up.sql.
-- =============================================================================

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'films'
  AND index_name = 'ft_films_search';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE films DROP INDEX ft_films_search', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series'
  AND index_name = 'ft_series_title';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE series DROP INDEX ft_series_title', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'films'
  AND index_name = 'idx_films_catalog';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE films DROP INDEX idx_films_catalog', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series'
  AND index_name = 'idx_series_catalog';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE series DROP INDEX idx_series_catalog', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'film_genres'
  AND index_name = 'idx_fg_genre_film';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE film_genres DROP INDEX idx_fg_genre_film', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'series_genres'
  AND index_name = 'idx_sg_genre_series';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE series_genres DROP INDEX idx_sg_genre_series', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) INTO @idx_exists
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'watchlist_items'
  AND index_name = 'idx_watchlist_user_added';
SET @sql = IF(@idx_exists > 0, 'ALTER TABLE watchlist_items DROP INDEX idx_watchlist_user_added', 'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
