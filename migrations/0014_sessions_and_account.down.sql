DROP TABLE IF EXISTS email_tokens;
DROP TABLE IF EXISTS sessions;

ALTER TABLE users
    DROP COLUMN email_verified_at,
    DROP COLUMN password_changed_at;
