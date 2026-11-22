-- 0004_fix_seed_stream_urls.sql
-- Fix: seed films (0002) tidak memiliki stream_url karena kolom baru ditambah di 0003.
-- Gunakan trailer_url (YouTube embed) sebagai stream sementara agar halaman watch
-- bisa merender iframe trailer daripada menampilkan error.
--
-- Film dari IDLIX (ingest) sudah punya stream_url → tidak tersentuh oleh UPDATE ini.
-- Run with: mysql -h 127.0.0.1 -P 3306 -u root film_api < migrations/0004_fix_seed_stream_urls.sql

USE film_api;

-- Update seed films: set stream_url = trailer_url di mana stream_url masih kosong
-- dan trailer_url tersedia (YouTube embed URL)
UPDATE films
SET stream_url = trailer_url
WHERE (stream_url IS NULL OR stream_url = '')
  AND (trailer_url IS NOT NULL AND trailer_url != '');

-- Verifikasi hasil:
-- SELECT slug, title, stream_url FROM films WHERE stream_url != '' OR stream_url IS NULL;

