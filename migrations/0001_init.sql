-- 0001_init.sql
-- Initial schema for the film streaming API (MySQL 8).
-- Run with: mysql -h 127.0.0.1 -P 3306 -u root < migrations/0001_init.sql
--
-- All tables use utf8mb4 so titles and synopses can hold the full Unicode range.

CREATE DATABASE IF NOT EXISTS film_api
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE film_api;

-- ---------------------------------------------------------------------------
-- users: registered accounts.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
  id            BIGINT          NOT NULL AUTO_INCREMENT,
  email         VARCHAR(255)    NOT NULL,
  password_hash VARCHAR(255)    NOT NULL,
  display_name  VARCHAR(120)    NOT NULL DEFAULT '',
  created_at    DATETIME        NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- films: the catalog. `licensed` marks content cleared for distribution.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS films (
  id           BIGINT          NOT NULL AUTO_INCREMENT,
  slug         VARCHAR(200)    NOT NULL,
  title        VARCHAR(300)    NOT NULL,
  synopsis     TEXT            NOT NULL,
  poster_url   VARCHAR(500)    NOT NULL DEFAULT '',
  trailer_url  VARCHAR(500)    NOT NULL DEFAULT '',
  release_year INT             NOT NULL DEFAULT 0,
  runtime_min  INT             NOT NULL DEFAULT 0,
  licensed     TINYINT(1)      NOT NULL DEFAULT 0,
  published_at DATETIME        NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_films_slug (slug),
  KEY idx_films_published_at (published_at),
  FULLTEXT KEY ft_films_title_synopsis (title, synopsis)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- genres and the film<->genre join table.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS genres (
  id   BIGINT          NOT NULL AUTO_INCREMENT,
  slug VARCHAR(100)    NOT NULL,
  name VARCHAR(100)    NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_genres_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS film_genres (
  film_id  BIGINT          NOT NULL,
  genre_id BIGINT          NOT NULL,
  PRIMARY KEY (film_id, genre_id),
  KEY idx_film_genres_genre (genre_id),
  CONSTRAINT fk_film_genres_film  FOREIGN KEY (film_id)  REFERENCES films (id)  ON DELETE CASCADE,
  CONSTRAINT fk_film_genres_genre FOREIGN KEY (genre_id) REFERENCES genres (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- watchlist_items: one row per (user, film). The PRIMARY KEY enforces the
-- "at most one entry per pair" rule at the database level.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS watchlist_items (
  user_id  BIGINT          NOT NULL,
  film_id  BIGINT          NOT NULL,
  added_at DATETIME        NOT NULL,
  PRIMARY KEY (user_id, film_id),
  KEY idx_watchlist_film (film_id),
  CONSTRAINT fk_watchlist_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT fk_watchlist_film FOREIGN KEY (film_id) REFERENCES films (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
