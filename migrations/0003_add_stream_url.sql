-- 0003_add_stream_url.sql
-- Add stream_url column to films table for storing external stream or embed links.
-- Run with: mysql -h 127.0.0.1 -P 3306 -u root film_api < migrations/0003_add_stream_url.sql

USE film_api;

-- Add stream_url column if it does not exist
SET @col_exists = (
  SELECT COUNT(*) 
  FROM INFORMATION_SCHEMA.COLUMNS 
  WHERE TABLE_SCHEMA = 'film_api' 
    AND TABLE_NAME = 'films' 
    AND COLUMN_NAME = 'stream_url'
);

SET @stmt = IF(@col_exists = 0, 
  'ALTER TABLE films ADD COLUMN stream_url VARCHAR(1000) NOT NULL DEFAULT \'\' AFTER trailer_url', 
  'SELECT "Column stream_url already exists"'
);

PREPARE alter_if_not_exists FROM @stmt;
EXECUTE alter_if_not_exists;
DEALLOCATE PREPARE alter_if_not_exists;

