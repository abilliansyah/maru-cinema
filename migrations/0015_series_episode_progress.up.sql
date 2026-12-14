ALTER TABLE watch_history
    ADD COLUMN season_number INT NOT NULL DEFAULT 0,
    ADD COLUMN episode_number INT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS series_episode_progress (
    user_id BIGINT NOT NULL,
    series_slug VARCHAR(255) NOT NULL,
    season_number INT NOT NULL,
    episode_number INT NOT NULL,
    progress_seconds INT NOT NULL DEFAULT 0,
    duration_seconds INT NOT NULL DEFAULT 0,
    completed TINYINT(1) NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, series_slug, season_number, episode_number),
    INDEX idx_series_ep_progress_user_slug (user_id, series_slug),
    CONSTRAINT fk_series_ep_progress_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
