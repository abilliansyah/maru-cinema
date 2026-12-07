ALTER TABLE users
    ADD COLUMN username VARCHAR(40) NULL,
    ADD COLUMN bio VARCHAR(300) NOT NULL DEFAULT '';

UPDATE users
SET username = CONCAT('user', id)
WHERE username IS NULL OR username = '';

ALTER TABLE users
    MODIFY COLUMN username VARCHAR(40) NOT NULL,
    ADD UNIQUE KEY uq_users_username (username);

CREATE TABLE IF NOT EXISTS user_media_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    media_type ENUM('film', 'series') NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    release_year INT NOT NULL DEFAULT 0,
    watched TINYINT(1) NOT NULL DEFAULT 1,
    liked TINYINT(1) NOT NULL DEFAULT 0,
    rating TINYINT UNSIGNED NULL,
    review_text TEXT NULL,
    contains_spoiler TINYINT(1) NOT NULL DEFAULT 0,
    watched_at DATE NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_user_media_log (user_id, media_type, media_slug),
    INDEX idx_logs_media_updated (media_type, media_slug, updated_at DESC),
    INDEX idx_logs_media_liked (media_type, media_slug, liked),
    INDEX idx_logs_user_updated (user_id, updated_at DESC),
    INDEX idx_logs_recent_reviews (updated_at DESC),
    CONSTRAINT fk_logs_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT chk_logs_rating CHECK (rating IS NULL OR (rating >= 1 AND rating <= 10))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS review_likes (
    user_id BIGINT NOT NULL,
    log_id BIGINT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, log_id),
    INDEX idx_review_likes_log (log_id),
    CONSTRAINT fk_rlike_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_rlike_log FOREIGN KEY (log_id) REFERENCES user_media_logs (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_lists (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(120) NOT NULL,
    description TEXT NULL,
    is_public TINYINT(1) NOT NULL DEFAULT 1,
    is_ranked TINYINT(1) NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_lists_user_updated (user_id, updated_at DESC),
    INDEX idx_lists_public_updated (is_public, updated_at DESC),
    CONSTRAINT fk_lists_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_list_items (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    list_id BIGINT NOT NULL,
    media_type ENUM('film', 'series') NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    release_year INT NOT NULL DEFAULT 0,
    position INT NOT NULL DEFAULT 0,
    note VARCHAR(500) NOT NULL DEFAULT '',
    added_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_list_media (list_id, media_type, media_slug),
    INDEX idx_list_items_order (list_id, position ASC, added_at ASC),
    CONSTRAINT fk_list_items_list FOREIGN KEY (list_id) REFERENCES user_lists (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS list_likes (
    user_id BIGINT NOT NULL,
    list_id BIGINT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, list_id),
    INDEX idx_list_likes_list (list_id),
    CONSTRAINT fk_llike_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_llike_list FOREIGN KEY (list_id) REFERENCES user_lists (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
