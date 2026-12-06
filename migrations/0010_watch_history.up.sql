CREATE TABLE IF NOT EXISTS watch_history (
    user_id BIGINT NOT NULL,
    media_type VARCHAR(16) NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    progress_seconds INT NOT NULL DEFAULT 0,
    duration_seconds INT NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, media_type, media_slug),
    INDEX idx_history_user_updated (user_id, updated_at DESC),
    CONSTRAINT fk_history_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
