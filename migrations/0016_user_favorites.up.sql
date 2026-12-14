CREATE TABLE IF NOT EXISTS user_favorites (
    user_id BIGINT NOT NULL,
    position TINYINT UNSIGNED NOT NULL,
    media_type ENUM('film', 'series') NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    release_year INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, position),
    UNIQUE KEY uq_user_fav_media (user_id, media_type, media_slug),
    CONSTRAINT fk_user_favorites_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT chk_user_favorites_position CHECK (position >= 1 AND position <= 4)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
