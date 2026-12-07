CREATE INDEX idx_films_licensed_published ON films (licensed, published_at DESC, id DESC);
