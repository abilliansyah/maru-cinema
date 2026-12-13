package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// FilmStore is a MySQL-backed service.FilmRepository.
type FilmStore struct {
	db *sql.DB
}

// NewFilmStore constructs a FilmStore.
func NewFilmStore(db *sql.DB) *FilmStore {
	return &FilmStore{db: db}
}

// Compile-time proof the adapter satisfies the port it implements.
var _ service.FilmRepository = (*FilmStore)(nil)

// BySlug returns the film with the given slug, with its genres loaded.
func (s *FilmStore) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	const query = `
		SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE(vote_average, 7.5), licensed, published_at
		FROM films
		WHERE slug = ?`

	row := s.db.QueryRowContext(ctx, query, slug)
	film, err := scanFilm(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	if err != nil {
		return domain.Film{}, fmt.Errorf("loading film by slug %q: %w", slug, err)
	}
	genres, err := s.genresFor(ctx, film.ID)
	if err != nil {
		return domain.Film{}, err
	}
	film.Genres = genres
	return film, nil
}

// ByID returns the film with the given id.
func (s *FilmStore) ByID(ctx context.Context, id int64) (domain.Film, error) {
	const query = `
		SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE(vote_average, 7.5), licensed, published_at
		FROM films
		WHERE id = ?`

	row := s.db.QueryRowContext(ctx, query, id)
	film, err := scanFilm(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	if err != nil {
		return domain.Film{}, fmt.Errorf("loading film by id %d: %w", id, err)
	}
	genres, err := s.genresFor(ctx, film.ID)
	if err != nil {
		return domain.Film{}, err
	}
	film.Genres = genres
	return film, nil
}

func buildFilmFilterClauses(filter service.FilmFilter) (joins string, where string, args []any) {
	wheres := []string{"f.licensed = 1", "f.published_at <= NOW()"}
	if filter.GenreSlug != "" {
		joins = `
		JOIN film_genres fg ON fg.film_id = f.id
		JOIN genres g ON g.id = fg.genre_id`
		wheres = append(wheres, "g.slug = ?")
		args = append(args, filter.GenreSlug)
	}

	if filter.YearFrom > 0 {
		wheres = append(wheres, "f.release_year >= ?")
		args = append(args, filter.YearFrom)
	}
	if filter.YearTo > 0 {
		wheres = append(wheres, "f.release_year <= ?")
		args = append(args, filter.YearTo)
	}

	where = " WHERE " + strings.Join(wheres, " AND ")
	return joins, where, args
}

// List returns published films matching the filter.
func (s *FilmStore) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	joins, where, args := buildFilmFilterClauses(filter)
	var orderBy string
	switch filter.Sort {
	case "recent":
		orderBy = " ORDER BY f.published_at DESC, f.id DESC"
	case "rating":
		orderBy = " ORDER BY COALESCE(f.vote_average, 0) DESC, f.release_year DESC, f.id DESC"
	case "popular":
		orderBy = " ORDER BY (SELECT COUNT(*) FROM user_media_logs uml WHERE uml.media_type = 'film' AND uml.media_slug = f.slug AND (uml.watched = 1 OR uml.liked = 1)) DESC, COALESCE(f.vote_average, 0) DESC, f.id DESC"
	case "title":
		orderBy = " ORDER BY f.title ASC, f.id ASC"
	case "", "year":
		orderBy = " ORDER BY f.release_year DESC, f.published_at DESC"
	default:
		orderBy = " ORDER BY f.release_year DESC, f.published_at DESC"
	}
	query := `
		SELECT f.id, f.slug, f.title, f.synopsis, f.poster_url, f.trailer_url, f.stream_url, f.release_year, f.runtime_min, COALESCE(f.vote_average, 7.5), f.licensed, f.published_at
		FROM films f` + joins + where + orderBy + ` LIMIT ? OFFSET ?`

	args = append(args, clampLimit(filter.Limit), max(filter.Offset, 0))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing films: %w", err)
	}
	defer rows.Close()

	films, err := collectFilms(rows)
	if err != nil {
		return nil, err
	}
	if err := s.loadGenresForFilms(ctx, films); err != nil {
		return nil, err
	}
	return films, nil
}

// Related returns published films sharing genres with filmID, ordered by genre overlap and rating.
func (s *FilmStore) Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error) {
	if limit <= 0 {
		limit = 12
	}
	if limit > 24 {
		limit = 24
	}
	const query = `
		SELECT f.id, f.slug, f.title, f.synopsis, f.poster_url, f.trailer_url, f.stream_url,
		       f.release_year, f.runtime_min, COALESCE(f.vote_average, 7.5), f.licensed, f.published_at
		FROM films f
		JOIN film_genres fg ON fg.film_id = f.id
		JOIN film_genres target ON target.genre_id = fg.genre_id AND target.film_id = ?
		WHERE f.id <> ? AND f.licensed = 1 AND f.published_at <= NOW()
		GROUP BY f.id
		ORDER BY COUNT(DISTINCT fg.genre_id) DESC, COALESCE(f.vote_average, 0) DESC, f.release_year DESC, f.id DESC
		LIMIT ?`

	rows, err := s.db.QueryContext(ctx, query, filmID, filmID, limit)
	if err != nil {
		return nil, fmt.Errorf("loading related films for %d: %w", filmID, err)
	}
	defer rows.Close()

	films, err := collectFilms(rows)
	if err != nil {
		return nil, err
	}
	if len(films) == 0 {
		return []domain.Film{}, nil
	}
	if err := s.loadGenresForFilms(ctx, films); err != nil {
		return nil, err
	}
	return films, nil
}

// Count returns the total number of published films matching the filter.
func (s *FilmStore) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	joins, where, args := buildFilmFilterClauses(filter)
	query := "SELECT COUNT(DISTINCT f.id) FROM films f" + joins + where

	var count int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting films: %w", err)
	}
	return count, nil
}

// ListGenres returns genres with published item counts for "film" or "series".
func (s *FilmStore) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	query := `
		SELECT g.slug, g.name, COUNT(DISTINCT f.id) AS media_count
		FROM genres g
		JOIN film_genres fg ON fg.genre_id = g.id
		JOIN films f ON f.id = fg.film_id
		WHERE f.licensed = 1 AND f.published_at <= NOW()
		GROUP BY g.id, g.slug, g.name
		ORDER BY g.name ASC`
	if mediaType == "series" {
		query = `
			SELECT g.slug, g.name, COUNT(DISTINCT s.id) AS media_count
			FROM genres g
			JOIN series_genres sg ON sg.genre_id = g.id
			JOIN series s ON s.id = sg.series_id
			WHERE s.licensed = 1 AND s.published_at <= NOW()
			GROUP BY g.id, g.slug, g.name
			ORDER BY g.name ASC`
	}

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listing genres for %q: %w", mediaType, err)
	}
	defer rows.Close()

	genres := make([]domain.GenreWithCount, 0)
	for rows.Next() {
		var g domain.GenreWithCount
		if err := rows.Scan(&g.Slug, &g.Name, &g.Count); err != nil {
			return nil, fmt.Errorf("scanning genre with count: %w", err)
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}

var fulltextOperatorReplacer = strings.NewReplacer(
	"+", " ",
	"-", " ",
	"<", " ",
	">", " ",
	"(", " ",
	")", " ",
	"~", " ",
	"*", " ",
	`"`, " ",
	"@", " ",
)

// innodbDefaultStopwords mirrors MySQL InnoDB's built-in FULLTEXT stopword list.
// Requiring these with '+' in BOOLEAN MODE causes searches like "the sixth" or "lord of the rings"
// to miss exact matches because InnoDB does not index stopwords.
var innodbDefaultStopwords = map[string]struct{}{
	"a": {}, "about": {}, "an": {}, "are": {}, "as": {}, "at": {},
	"be": {}, "by": {}, "com": {}, "de": {}, "en": {}, "for": {},
	"from": {}, "how": {}, "i": {}, "in": {}, "is": {}, "it": {},
	"la": {}, "of": {}, "on": {}, "or": {}, "that": {}, "the": {},
	"this": {}, "to": {}, "was": {}, "what": {}, "when": {}, "where": {},
	"who": {}, "will": {}, "with": {}, "und": {}, "www": {},
}

// buildFulltextBooleanQuery sanitizes user input for MySQL FULLTEXT BOOLEAN MODE
// by stripping boolean operators, skipping InnoDB stopwords and tokens shorter than
// InnoDB's 3-char minimum token size, and formatting each remaining token as +<token>*.
func buildFulltextBooleanQuery(q string) string {
	sanitized := fulltextOperatorReplacer.Replace(q)
	fields := strings.Fields(sanitized)
	if len(fields) == 0 {
		return ""
	}
	tokens := make([]string, 0, len(fields))
	for _, f := range fields {
		low := strings.ToLower(f)
		if len([]rune(low)) < 3 {
			continue
		}
		if _, isStopword := innodbDefaultStopwords[low]; isStopword {
			continue
		}
		tokens = append(tokens, "+"+f+"*")
	}
	return strings.Join(tokens, " ")
}

// compactAlnum strips whitespace and common title punctuation (spaces, hyphens, colons, apostrophes, dots)
// so compound-word spacing mismatches like "avengers end game" match "Avengers: Endgame" and "spiderman" matches "Spider-Man".
func compactAlnum(q string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(q) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Search returns licensed, published films whose title or synopsis matches the query with prefix and relevance ranking.
func (s *FilmStore) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil, nil
	}

	exact := trimmed
	prefix := trimmed + "%"
	wordPrefix := "% " + trimmed + "%"

	var (
		rows *sql.Rows
		err  error
	)

	if ftQuery := buildFulltextBooleanQuery(trimmed); len([]rune(trimmed)) >= 3 && ftQuery != "" {
		const stmt = `
			SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE(vote_average, 7.5), licensed, published_at
			FROM films
			WHERE licensed = 1 AND published_at <= NOW()
				AND MATCH(title, synopsis) AGAINST(? IN BOOLEAN MODE)
			ORDER BY
				CASE
					WHEN title = ? THEN 1
					WHEN title LIKE ? THEN 2
					WHEN title LIKE ? THEN 3
					ELSE 4
				END ASC,
				COALESCE(vote_average, 7.5) DESC,
				release_year DESC,
				published_at DESC
			LIMIT ?`

		rows, err = s.db.QueryContext(ctx, stmt,
			ftQuery,
			exact, prefix, wordPrefix,
			clampLimit(limit),
		)
	} else {
		const stmt = `
			SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE(vote_average, 7.5), licensed, published_at
			FROM films
			WHERE licensed = 1 AND published_at <= NOW()
				AND (title LIKE ? OR title LIKE ?)
			ORDER BY
				CASE
					WHEN title = ? THEN 1
					WHEN title LIKE ? THEN 2
					ELSE 3
				END ASC,
				COALESCE(vote_average, 7.5) DESC,
				release_year DESC,
				published_at DESC
			LIMIT ?`

		rows, err = s.db.QueryContext(ctx, stmt,
			prefix, wordPrefix,
			exact, prefix,
			clampLimit(limit),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("searching films: %w", err)
	}
	defer rows.Close()

	films, err := collectFilms(rows)
	if err != nil {
		return nil, err
	}

	// Tier-2 fallback: when strict FULLTEXT/prefix returns 0 rows, match against normalized
	// compact title (ignoring spaces, colons, hyphens, apostrophes, dots) so queries like
	// "avengers end game" match "Avengers: Endgame" and "spiderman" matches "Spider-Man".
	if len(films) == 0 {
		if compact := compactAlnum(trimmed); len(compact) >= 3 {
			const fallbackStmt = `
				SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE(vote_average, 7.5), licensed, published_at
				FROM films
				WHERE licensed = 1 AND published_at <= NOW()
					AND REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(LOWER(title), ' ', ''), '-', ''), ':', ''), '''', ''), '.', '') LIKE ?
				ORDER BY
					COALESCE(vote_average, 7.5) DESC,
					release_year DESC,
					published_at DESC
				LIMIT ?`

			fbRows, fbErr := s.db.QueryContext(ctx, fallbackStmt, "%"+compact+"%", clampLimit(limit))
			if fbErr == nil {
				defer fbRows.Close()
				if fbFilms, collectErr := collectFilms(fbRows); collectErr == nil {
					films = fbFilms
				}
			}
		}
	}

	if err := s.loadGenresForFilms(ctx, films); err != nil {
		return nil, err
	}
	return films, nil
}

func (s *FilmStore) genresFor(ctx context.Context, filmID int64) ([]domain.Genre, error) {
	const query = `
		SELECT g.id, g.slug, g.name
		FROM genres g
		JOIN film_genres fg ON fg.genre_id = g.id
		WHERE fg.film_id = ?
		ORDER BY g.name`

	rows, err := s.db.QueryContext(ctx, query, filmID)
	if err != nil {
		return nil, fmt.Errorf("loading genres for film %d: %w", filmID, err)
	}
	defer rows.Close()

	var genres []domain.Genre
	for rows.Next() {
		var g domain.Genre
		if err := rows.Scan(&g.ID, &g.Slug, &g.Name); err != nil {
			return nil, fmt.Errorf("scanning genre: %w", err)
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}

func (s *FilmStore) loadGenresForFilms(ctx context.Context, films []domain.Film) error {
	if len(films) == 0 {
		return nil
	}

	filmIDs := make([]any, len(films))
	placeholders := make([]string, len(films))
	filmIndex := make(map[int64]*domain.Film, len(films))
	for i := range films {
		filmIDs[i] = films[i].ID
		placeholders[i] = "?"
		filmIndex[films[i].ID] = &films[i]
	}

	query := fmt.Sprintf(`
		SELECT fg.film_id, g.id, g.slug, g.name
		FROM genres g
		JOIN film_genres fg ON fg.genre_id = g.id
		WHERE fg.film_id IN (%s)
		ORDER BY g.name`, strings.Join(placeholders, ","))

	rows, err := s.db.QueryContext(ctx, query, filmIDs...)
	if err != nil {
		return fmt.Errorf("batch loading genres: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			filmID int64
			g      domain.Genre
		)
		if err := rows.Scan(&filmID, &g.ID, &g.Slug, &g.Name); err != nil {
			return fmt.Errorf("scanning batch genre: %w", err)
		}
		if f, ok := filmIndex[filmID]; ok {
			f.Genres = append(f.Genres, g)
		}
	}
	return rows.Err()
}

type filmScanner interface {
	Scan(dest ...any) error
}

func applyFilmNulls(f *domain.Film, voteAvg sql.NullFloat64, publishedAt sql.NullTime) {
	if voteAvg.Valid {
		f.VoteAverage = voteAvg.Float64
	} else {
		f.VoteAverage = 7.5
	}
	if publishedAt.Valid {
		f.PublishedAt = publishedAt.Time
	}
}

func scanFilmRow(scanner filmScanner) (domain.Film, error) {
	var (
		f           domain.Film
		voteAvg     sql.NullFloat64
		publishedAt sql.NullTime
	)
	err := scanner.Scan(
		&f.ID, &f.Slug, &f.Title, &f.Synopsis, &f.PosterURL, &f.TrailerURL, &f.StreamURL,
		&f.ReleaseYear, &f.RuntimeMin, &voteAvg, &f.Licensed, &publishedAt,
	)
	if err != nil {
		return domain.Film{}, err
	}
	applyFilmNulls(&f, voteAvg, publishedAt)
	return f, nil
}

func scanFilm(row *sql.Row) (domain.Film, error) {
	return scanFilmRow(row)
}

func collectFilms(rows *sql.Rows) ([]domain.Film, error) {
	var films []domain.Film
	for rows.Next() {
		f, err := scanFilmRow(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning film: %w", err)
		}
		films = append(films, f)
	}
	return films, rows.Err()
}

func clampLimit(limit int) int {
	if limit <= 0 || limit > 200 {
		return 20
	}
	return limit
}
