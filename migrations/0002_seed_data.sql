-- 0002_seed_data.sql
-- Sample data untuk testing dan development
-- Run with: mysql -h 127.0.0.1 -P 3306 -u root film_api < migrations/0002_seed_data.sql

USE film_api;

-- ---------------------------------------------------------------------------
-- Insert Genres
-- ---------------------------------------------------------------------------
INSERT INTO genres (slug, name) VALUES 
  ('action', 'Action'),
  ('adventure', 'Adventure'),
  ('comedy', 'Comedy'),
  ('crime', 'Crime'),
  ('drama', 'Drama'),
  ('fantasy', 'Fantasy'),
  ('horror', 'Horror'),
  ('mystery', 'Mystery'),
  ('romance', 'Romance'),
  ('sci-fi', 'Sci-Fi'),
  ('thriller', 'Thriller'),
  ('animation', 'Animation'),
  ('documentary', 'Documentary'),
  ('family', 'Family'),
  ('war', 'War')
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- ---------------------------------------------------------------------------
-- Insert Sample Films
-- ---------------------------------------------------------------------------
INSERT INTO films (slug, title, synopsis, poster_url, trailer_url, release_year, runtime_min, licensed, published_at) VALUES
(
  'inception',
  'Inception',
  'A thief who steals corporate secrets through the use of dream-sharing technology is given the inverse task of planting an idea into the mind of a C.E.O., but his tragic past may doom the project and his team to disaster.',
  'https://image.tmdb.org/t/p/w500/oYuLEt3zVCKq57qu2F8dT7NIa6f.jpg',
  'https://www.youtube.com/embed/YoHD9XEInc0',
  2010,
  148,
  1,
  NOW()
),
(
  'interstellar',
  'Interstellar',
  'A team of explorers travel through a wormhole in space in an attempt to ensure humanity\'s survival. When Earth becomes uninhabitable in the future, a farmer and ex-NASA pilot, Joseph Cooper, is tasked to pilot a spacecraft, along with a team of researchers, to find a new planet for humans.',
  'https://image.tmdb.org/t/p/w500/gEU2QniE6E77NI6lCU6MxlNBvIx.jpg',
  'https://www.youtube.com/embed/zSWdZVtXT7E',
  2014,
  169,
  1,
  NOW()
),
(
  'the-dark-knight',
  'The Dark Knight',
  'When the menace known as the Joker wreaks havoc and chaos on the people of Gotham, Batman must accept one of the greatest psychological and physical tests of his ability to fight injustice. With the help of Lt. Jim Gordon and District Attorney Harvey Dent, Batman sets out to dismantle the remaining criminal organizations.',
  'https://image.tmdb.org/t/p/w500/qJ2tW6WMUDux911r6m7haRef0WH.jpg',
  'https://www.youtube.com/embed/EXeTwQWrcwY',
  2008,
  152,
  1,
  NOW()
),
(
  'pulp-fiction',
  'Pulp Fiction',
  'The lives of two mob hitmen, a boxer, a gangster and his wife, and a pair of diner bandits intertwine in four tales of violence and redemption. A burger-loving hit man, his philosophical partner, a drug-addled gangster\'s moll and a washed-up boxer converge in this sprawling, comedic crime caper.',
  'https://image.tmdb.org/t/p/w500/d5iIlFn5s0ImszYzBPb8JPIfbXD.jpg',
  'https://www.youtube.com/embed/s7EdQ4FqbhY',
  1994,
  154,
  1,
  NOW()
),
(
  'fight-club',
  'Fight Club',
  'An insomniac office worker and a devil-may-care soap maker form an underground fight club that evolves into much more. Discontented with his capitalistic lifestyle, a white-collared insomniac forms an underground fight club with Tyler Durden, a careless soap salesman.',
  'https://image.tmdb.org/t/p/w500/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg',
  'https://www.youtube.com/embed/qtRKdVHc-cE',
  1999,
  139,
  1,
  NOW()
),
(
  'the-matrix',
  'The Matrix',
  'A computer hacker learns from mysterious rebels about the true nature of his reality and his role in the war against its controllers. Thomas A. Anderson is a man living two lives. By day he is an average computer programmer and by night a hacker known as Neo.',
  'https://image.tmdb.org/t/p/w500/f89U3ADr1oiB1s9GkdPOEpXUk5H.jpg',
  'https://www.youtube.com/embed/vKQi3bBA1y8',
  1999,
  136,
  1,
  NOW()
),
(
  'parasite',
  'Parasite',
  'All unemployed, Ki-taek\'s family takes peculiar interest in the wealthy and glamorous Parks for their livelihood until they get entangled in an unexpected incident. Greed and class discrimination threaten the newly formed symbiotic relationship between the wealthy Park family and the destitute Kim clan.',
  'https://image.tmdb.org/t/p/w500/7IiTTgloJzvGI1TAYymCfbfl3vT.jpg',
  'https://www.youtube.com/embed/5xH0HfJHsaY',
  2019,
  132,
  1,
  NOW()
),
(
  'the-shawshank-redemption',
  'The Shawshank Redemption',
  'Two imprisoned men bond over a number of years, finding solace and eventual redemption through acts of common decency. Framed in the 1940s for the double murder of his wife and her lover, upstanding banker Andy Dufresne begins a new life at the Shawshank prison.',
  'https://image.tmdb.org/t/p/w500/q6y0Go1tsGEsmtFryDOJo3dEmqu.jpg',
  'https://www.youtube.com/embed/6hB3S9bIaco',
  1994,
  142,
  1,
  NOW()
),
(
  'the-godfather',
  'The Godfather',
  'The aging patriarch of an organized crime dynasty transfers control of his clandestine empire to his reluctant son. Spanning the years 1945 to 1955, a chronicle of the fictional Italian-American Corleone crime family.',
  'https://image.tmdb.org/t/p/w500/3bhkrj58Vtu7enYsRolD1fZdja1.jpg',
  'https://www.youtube.com/embed/sY1S34973zA',
  1972,
  175,
  1,
  NOW()
),
(
  'forrest-gump',
  'Forrest Gump',
  'The presidencies of Kennedy and Johnson, the Vietnam War, the Watergate scandal and other historical events unfold from the perspective of an Alabama man with an IQ of 75, whose only desire is to be reunited with his childhood sweetheart.',
  'https://image.tmdb.org/t/p/w500/saHP97rTPS5eLmrLQEcANmKrsFl.jpg',
  'https://www.youtube.com/embed/bLvqoHBptjg',
  1994,
  142,
  1,
  NOW()
),
(
  'the-lord-of-the-rings',
  'The Lord of the Rings: The Return of the King',
  'Gandalf and Aragorn lead the World of Men against Sauron\'s army to draw his gaze from Frodo and Sam as they approach Mount Doom with the One Ring. The final confrontation between the forces of good and evil fighting for control of the future of Middle-earth.',
  'https://image.tmdb.org/t/p/w500/rCzpDGLbOoPwLjy3OAm5NUPOTrC.jpg',
  'https://www.youtube.com/embed/r5X-hFf6Bwo',
  2003,
  201,
  1,
  NOW()
),
(
  'gladiator',
  'Gladiator',
  'A former Roman General sets out to exact vengeance against the corrupt emperor who murdered his family and sent him into slavery. Maximus is a powerful Roman general, loved by the people and the aging Emperor, Marcus Aurelius.',
  'https://image.tmdb.org/t/p/w500/ty8TGRuvJLPUmAR1H1nRIsgwvim.jpg',
  'https://www.youtube.com/embed/owK1qxDselE',
  2000,
  155,
  1,
  NOW()
),
(
  'avatar',
  'Avatar',
  'A paraplegic Marine dispatched to the moon Pandora on a unique mission becomes torn between following his orders and protecting the world he feels is his home. Jake Sully lives with his newfound family formed on the extrasolar moon Pandora.',
  'https://image.tmdb.org/t/p/w500/jRXYjXNq0Cs2TcJjLkki24MLp7u.jpg',
  'https://www.youtube.com/embed/5PSNL1qE6VY',
  2009,
  162,
  1,
  NOW()
),
(
  'avengers-endgame',
  'Avengers: Endgame',
  'After the devastating events of Avengers: Infinity War, the universe is in ruins. With the help of remaining allies, the Avengers assemble once more in order to reverse Thanos\' actions and restore balance to the universe.',
  'https://image.tmdb.org/t/p/w500/or06FN3Dka5tukK1e9sl16pB3iy.jpg',
  'https://www.youtube.com/embed/TcMBFSGVi1c',
  2019,
  181,
  1,
  NOW()
),
(
  'joker',
  'Joker',
  'In Gotham City, mentally troubled comedian Arthur Fleck is disregarded and mistreated by society. He then embarks on a downward spiral of revolution and bloody crime. This path brings him face-to-face with his alter-ego: the Joker.',
  'https://image.tmdb.org/t/p/w500/udDclJoHjfjb8Ekgsd4FDteOkCU.jpg',
  'https://www.youtube.com/embed/zAGVQLHvwOY',
  2019,
  122,
  1,
  NOW()
)
ON DUPLICATE KEY UPDATE 
  title = VALUES(title),
  synopsis = VALUES(synopsis),
  poster_url = VALUES(poster_url),
  trailer_url = VALUES(trailer_url),
  release_year = VALUES(release_year),
  runtime_min = VALUES(runtime_min),
  licensed = VALUES(licensed),
  published_at = VALUES(published_at);

-- ---------------------------------------------------------------------------
-- Link Films with Genres
-- ---------------------------------------------------------------------------

-- Inception: Action, Sci-Fi, Thriller
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'inception'
  AND g.slug IN ('action', 'sci-fi', 'thriller');

-- Interstellar: Sci-Fi, Drama, Adventure
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'interstellar'
  AND g.slug IN ('sci-fi', 'drama', 'adventure');

-- The Dark Knight: Action, Crime, Thriller
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'the-dark-knight'
  AND g.slug IN ('action', 'crime', 'thriller');

-- Pulp Fiction: Crime, Drama, Thriller
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'pulp-fiction'
  AND g.slug IN ('crime', 'drama', 'thriller');

-- Fight Club: Drama, Thriller
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'fight-club'
  AND g.slug IN ('drama', 'thriller');

-- The Matrix: Action, Sci-Fi
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'the-matrix'
  AND g.slug IN ('action', 'sci-fi');

-- Parasite: Drama, Thriller, Comedy
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'parasite'
  AND g.slug IN ('drama', 'thriller', 'comedy');

-- The Shawshank Redemption: Drama, Crime
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'the-shawshank-redemption'
  AND g.slug IN ('drama', 'crime');

-- The Godfather: Crime, Drama
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'the-godfather'
  AND g.slug IN ('crime', 'drama');

-- Forrest Gump: Drama, Romance, Comedy
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'forrest-gump'
  AND g.slug IN ('drama', 'romance', 'comedy');

-- The Lord of the Rings: Adventure, Fantasy, Action
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'the-lord-of-the-rings'
  AND g.slug IN ('adventure', 'fantasy', 'action');

-- Gladiator: Action, Drama, Adventure
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'gladiator'
  AND g.slug IN ('action', 'drama', 'adventure');

-- Avatar: Action, Adventure, Fantasy, Sci-Fi
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'avatar'
  AND g.slug IN ('action', 'adventure', 'fantasy', 'sci-fi');

-- Avengers Endgame: Action, Adventure, Sci-Fi
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'avengers-endgame'
  AND g.slug IN ('action', 'adventure', 'sci-fi');

-- Joker: Crime, Drama, Thriller
INSERT IGNORE INTO film_genres (film_id, genre_id)
SELECT f.id, g.id
FROM films f
CROSS JOIN genres g
WHERE f.slug = 'joker'
  AND g.slug IN ('crime', 'drama', 'thriller');