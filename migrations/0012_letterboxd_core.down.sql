DROP TABLE IF EXISTS list_likes;
DROP TABLE IF EXISTS user_list_items;
DROP TABLE IF EXISTS user_lists;
DROP TABLE IF EXISTS review_likes;
DROP TABLE IF EXISTS user_media_logs;

ALTER TABLE users
    DROP INDEX uq_users_username,
    DROP COLUMN username,
    DROP COLUMN bio;
