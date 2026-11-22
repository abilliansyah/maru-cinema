-- 0005_update_stream_api_key.sql
-- Update stream API key / URL untuk film-film streaming IDLIX
-- Menggunakan API endpoint resmi: https://z2.idlixku.com/api/watch/session/media
--
-- Run with: mysql -h 127.0.0.1 -P 3306 -u root film_api < migrations/0005_update_stream_api_key.sql

USE film_api;

-- Update IDLIX films stream_url to session media API
UPDATE films
SET stream_url = CONCAT('https://z2.idlixku.com/api/watch/session/media?slug=', slug)
WHERE stream_url LIKE '%idlixku.com%';

-- Verifikasi hasil update
SELECT id, slug, title, stream_url FROM films WHERE stream_url LIKE '%idlixku.com%';

