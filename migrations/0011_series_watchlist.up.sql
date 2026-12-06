CREATE TABLE IF NOT EXISTS series_watchlist_items (
    user_id BIGINT NOT NULL,
    series_id BIGINT NOT NULL,
    added_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, series_id),
    INDEX idx_series_watchlist_user_added (user_id, added_at DESC),
    CONSTRAINT fk_swl_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_swl_series FOREIGN KEY (series_id) REFERENCES series (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
