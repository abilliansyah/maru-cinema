package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// SeriesStore is a MySQL-backed service.SeriesRepository.
type SeriesStore struct {
	db *sql.DB
}

// NewSeriesStore constructs a SeriesStore.
func NewSeriesStore(db *sql.DB) *SeriesStore {
	return &SeriesStore{db: db}
}

var _ service.SeriesRepository = (*SeriesStore)(nil)

func (s *SeriesStore) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	const query = `
		SELECT id, idlix_id, slug, title, original_title, overview, poster_path, backdrop_path,
		       first_air_date, first_air_year, number_of_seasons, number_of_episodes,
		       vote_average, trailer_url, stream_url, licensed, published_at
		FROM series
		WHERE slug = ?`

	row := s.db.QueryRowContext(ctx, query, slug)
	ser, err := scanSeries(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	if err != nil {
		return domain.Series{}, fmt.Errorf("loading series by slug %q: %w", slug, err)
	}

	genres, err := s.genresFor(ctx, ser.ID)
	if err == nil {
		ser.Genres = genres
	}
	return ser, nil
}

func (s *SeriesStore) ByID(ctx context.Context, id int64) (domain.Series, error) {
	const query = `
		SELECT id, idlix_id, slug, title, original_title, overview, poster_path, backdrop_path,
		       first_air_date, first_air_year, number_of_seasons, number_of_episodes,
		       vote_average, trailer_url, stream_url, licensed, published_at
		FROM series
		WHERE id = ?`

	row := s.db.QueryRowContext(ctx, query, id)
	ser, err := scanSeries(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	if err != nil {
		return domain.Series{}, fmt.Errorf("loading series by id %d: %w", id, err)
	}

	genres, err := s.genresFor(ctx, ser.ID)
	if err == nil {
		ser.Genres = genres
	}
	return ser, nil
}

func (s *SeriesStore) List(ctx context.Context, filter service.SeriesFilter) ([]domain.Series, error) {
	query, args := buildSeriesListQuery(filter, false)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing series: %w", err)
	}
	defer rows.Close()

	var result []domain.Series
	for rows.Next() {
		ser, err := scanSeries(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning series: %w", err)
		}
		result = append(result, ser)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating series: %w", err)
	}
	if err := s.loadGenresForSeries(ctx, result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *SeriesStore) Count(ctx context.Context, filter service.SeriesFilter) (int, error) {
	query, args := buildSeriesListQuery(filter, true)
	var count int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting series: %w", err)
	}
	return count, nil
}

// Related returns published series sharing genres with seriesID, ordered by genre overlap and rating.
func (s *SeriesStore) Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
	if limit <= 0 {
		limit = 12
	}
	if limit > 24 {
		limit = 24
	}
	const query = `
		SELECT s.id, s.idlix_id, s.slug, s.title, s.original_title, s.overview,
		       s.poster_path, s.backdrop_path, s.first_air_date, s.first_air_year,
		       s.number_of_seasons, s.number_of_episodes, s.vote_average,
		       s.trailer_url, s.stream_url, s.licensed, s.published_at
		FROM series s
		JOIN series_genres sg ON sg.series_id = s.id
		JOIN series_genres target ON target.genre_id = sg.genre_id AND target.series_id = ?
		WHERE s.id <> ? AND s.licensed = 1 AND s.published_at <= NOW()
		GROUP BY s.id
		ORDER BY COUNT(DISTINCT sg.genre_id) DESC, COALESCE(s.vote_average, 0) DESC, s.first_air_year DESC, s.id DESC
		LIMIT ?`

	rows, err := s.db.QueryContext(ctx, query, seriesID, seriesID, limit)
	if err != nil {
		return nil, fmt.Errorf("loading related series for %d: %w", seriesID, err)
	}
	defer rows.Close()

	result := make([]domain.Series, 0)
	for rows.Next() {
		ser, err := scanSeries(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning related series: %w", err)
		}
		result = append(result, ser)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating related series: %w", err)
	}
	if len(result) > 0 {
		if err := s.loadGenresForSeries(ctx, result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (s *SeriesStore) GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error) {
	const query = `
		SELECT id, series_id, idlix_season_id, season_number, name, overview, poster_path, air_date, episode_count
		FROM series_seasons
		WHERE series_id = ?
		ORDER BY season_number ASC`

	rows, err := s.db.QueryContext(ctx, query, seriesID)
	if err != nil {
		return nil, fmt.Errorf("loading seasons: %w", err)
	}
	defer rows.Close()

	var seasons []domain.Season
	for rows.Next() {
		var sn domain.Season
		var idlixID, name, overview, poster, airDate sql.NullString
		if err := rows.Scan(
			&sn.ID, &sn.SeriesID, &idlixID, &sn.SeasonNumber,
			&name, &overview, &poster, &airDate, &sn.EpisodeCount,
		); err != nil {
			return nil, err
		}
		sn.IDLIXSeasonID = idlixID.String
		sn.Name = name.String
		sn.Overview = overview.String
		sn.PosterPath = poster.String
		sn.AirDate = airDate.String
		seasons = append(seasons, sn)
	}
	return seasons, nil
}

func (s *SeriesStore) GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error) {
	const query = `
		SELECT id, series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url
		FROM series_episodes
		WHERE season_id = ?
		ORDER BY episode_number ASC`

	rows, err := s.db.QueryContext(ctx, query, seasonID)
	if err != nil {
		return nil, fmt.Errorf("loading episodes: %w", err)
	}
	defer rows.Close()

	var episodes []domain.Episode
	for rows.Next() {
		var ep domain.Episode
		var idlixID, name, overview, still, airDate, streamURL sql.NullString
		if err := rows.Scan(
			&ep.ID, &ep.SeriesID, &ep.SeasonID, &idlixID,
			&ep.EpisodeNumber, &name, &overview, &still, &airDate,
			&ep.RuntimeMin, &streamURL,
		); err != nil {
			return nil, err
		}
		ep.IDLIXEpisodeID = idlixID.String
		ep.Name = name.String
		ep.Overview = overview.String
		ep.StillPath = still.String
		ep.AirDate = airDate.String
		ep.StreamURL = streamURL.String
		episodes = append(episodes, ep)
	}
	return episodes, rows.Err()
}

func (s *SeriesStore) GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error) {
	const query = `
		SELECT id, series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url
		FROM series_episodes
		WHERE series_id = ?
		ORDER BY season_id ASC, episode_number ASC`

	rows, err := s.db.QueryContext(ctx, query, seriesID)
	if err != nil {
		return nil, fmt.Errorf("loading episodes for series %d: %w", seriesID, err)
	}
	defer rows.Close()

	var episodes []domain.Episode
	for rows.Next() {
		var ep domain.Episode
		var idlixID, name, overview, still, airDate, streamURL sql.NullString
		if err := rows.Scan(
			&ep.ID, &ep.SeriesID, &ep.SeasonID, &idlixID,
			&ep.EpisodeNumber, &name, &overview, &still, &airDate,
			&ep.RuntimeMin, &streamURL,
		); err != nil {
			return nil, err
		}
		ep.IDLIXEpisodeID = idlixID.String
		ep.Name = name.String
		ep.Overview = overview.String
		ep.StillPath = still.String
		ep.AirDate = airDate.String
		ep.StreamURL = streamURL.String
		episodes = append(episodes, ep)
	}
	return episodes, rows.Err()
}

func (s *SeriesStore) GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	const query = `
		SELECT e.id, e.series_id, e.season_id, e.idlix_episode_id, e.episode_number,
		       e.name, e.overview, e.still_path, e.air_date, e.runtime_min, e.stream_url
		FROM series_episodes e
		JOIN series_seasons sn ON e.season_id = sn.id
		JOIN series s ON e.series_id = s.id
		WHERE s.slug = ? AND sn.season_number = ? AND e.episode_number = ?
		LIMIT 1`

	var ep domain.Episode
	var idlixID, name, overview, still, airDate, streamURL sql.NullString
	err := s.db.QueryRowContext(ctx, query, seriesSlug, seasonNum, episodeNum).Scan(
		&ep.ID, &ep.SeriesID, &ep.SeasonID, &idlixID,
		&ep.EpisodeNumber, &name, &overview, &still, &airDate,
		&ep.RuntimeMin, &streamURL,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Episode{}, domain.ErrEpisodeNotFound
	}
	if err != nil {
		return domain.Episode{}, fmt.Errorf("loading episode s%de%d for %q: %w", seasonNum, episodeNum, seriesSlug, err)
	}
	ep.IDLIXEpisodeID = idlixID.String
	ep.Name = name.String
	ep.Overview = overview.String
	ep.StillPath = still.String
	ep.AirDate = airDate.String
	ep.StreamURL = streamURL.String
	return ep, nil
}

func (s *SeriesStore) SaveSeason(ctx context.Context, seriesID int64, sn domain.Season) (int64, error) {
	const query = `
		INSERT INTO series_seasons (
			series_id, idlix_season_id, season_number, name, overview, poster_path, air_date, episode_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			idlix_season_id = COALESCE(VALUES(idlix_season_id), idlix_season_id),
			name = VALUES(name),
			overview = CASE WHEN VALUES(overview) != '' THEN VALUES(overview) ELSE overview END,
			poster_path = CASE WHEN VALUES(poster_path) != '' THEN VALUES(poster_path) ELSE poster_path END,
			air_date = VALUES(air_date),
			episode_count = GREATEST(episode_count, VALUES(episode_count))`

	res, err := s.db.ExecContext(ctx, query,
		seriesID, sn.IDLIXSeasonID, sn.SeasonNumber, sn.Name, sn.Overview, sn.PosterPath, sn.AirDate, sn.EpisodeCount,
	)
	if err != nil {
		return 0, err
	}
	snID, err := res.LastInsertId()
	if err != nil || snID == 0 {
		_ = s.db.QueryRowContext(ctx, "SELECT id FROM series_seasons WHERE series_id = ? AND season_number = ?", seriesID, sn.SeasonNumber).Scan(&snID)
	}
	return snID, nil
}

func (s *SeriesStore) SaveEpisode(ctx context.Context, seriesID, seasonID int64, e domain.Episode) error {
	const query = `
		INSERT INTO series_episodes (
			series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			idlix_episode_id = COALESCE(VALUES(idlix_episode_id), idlix_episode_id),
			name = VALUES(name),
			overview = CASE WHEN VALUES(overview) != '' THEN VALUES(overview) ELSE overview END,
			still_path = CASE WHEN VALUES(still_path) != '' THEN VALUES(still_path) ELSE still_path END,
			air_date = VALUES(air_date),
			runtime_min = VALUES(runtime_min),
			stream_url = VALUES(stream_url)`

	_, err := s.db.ExecContext(ctx, query,
		seriesID, seasonID, e.IDLIXEpisodeID, e.EpisodeNumber, e.Name, e.Overview, e.StillPath, e.AirDate, e.RuntimeMin, e.StreamURL,
	)
	return err
}

func (s *SeriesStore) SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error {
	if len(episodes) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning episode batch transaction: %w", err)
	}
	defer tx.Rollback()

	placeholders := make([]string, len(episodes))
	args := make([]any, 0, len(episodes)*10)
	for i, e := range episodes {
		placeholders[i] = "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
		args = append(args,
			seriesID, seasonID, e.IDLIXEpisodeID, e.EpisodeNumber,
			e.Name, e.Overview, e.StillPath, e.AirDate, e.RuntimeMin, e.StreamURL,
		)
	}

	query := fmt.Sprintf(`
		INSERT INTO series_episodes (series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url)
		VALUES %s
		ON DUPLICATE KEY UPDATE
			idlix_episode_id = COALESCE(VALUES(idlix_episode_id), idlix_episode_id),
			name = VALUES(name),
			overview = CASE WHEN VALUES(overview) != '' THEN VALUES(overview) ELSE overview END,
			still_path = CASE WHEN VALUES(still_path) != '' THEN VALUES(still_path) ELSE still_path END,
			air_date = VALUES(air_date),
			runtime_min = VALUES(runtime_min),
			stream_url = VALUES(stream_url)`, strings.Join(placeholders, ", "))

	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("batch saving episodes: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing episode batch transaction: %w", err)
	}
	return nil
}

func (s *SeriesStore) UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE series SET
			overview = CASE WHEN overview = '' THEN ? ELSE overview END,
			trailer_url = CASE WHEN trailer_url = '' THEN ? ELSE trailer_url END
		WHERE id = ?`,
		overview, trailerURL, seriesID,
	)
	return err
}

func (s *SeriesStore) genresFor(ctx context.Context, seriesID int64) ([]domain.Genre, error) {
	const query = `
		SELECT g.id, g.name, g.slug
		FROM genres g
		JOIN series_genres sg ON g.id = sg.genre_id
		WHERE sg.series_id = ?
		ORDER BY g.name ASC`

	rows, err := s.db.QueryContext(ctx, query, seriesID)
	if err != nil {
		return nil, fmt.Errorf("loading genres for series %d: %w", seriesID, err)
	}
	defer rows.Close()

	var genres []domain.Genre
	for rows.Next() {
		var g domain.Genre
		if err := rows.Scan(&g.ID, &g.Name, &g.Slug); err != nil {
			return nil, err
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}

func (s *SeriesStore) loadGenresForSeries(ctx context.Context, list []domain.Series) error {
	if len(list) == 0 {
		return nil
	}

	seriesIDs := make([]any, len(list))
	placeholders := make([]string, len(list))
	seriesIndex := make(map[int64]*domain.Series, len(list))
	for i := range list {
		seriesIDs[i] = list[i].ID
		placeholders[i] = "?"
		seriesIndex[list[i].ID] = &list[i]
	}

	query := fmt.Sprintf(`
		SELECT sg.series_id, g.id, g.slug, g.name
		FROM genres g
		JOIN series_genres sg ON sg.genre_id = g.id
		WHERE sg.series_id IN (%s)
		ORDER BY g.name ASC`, strings.Join(placeholders, ","))

	rows, err := s.db.QueryContext(ctx, query, seriesIDs...)
	if err != nil {
		return fmt.Errorf("batch loading series genres: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			seriesID int64
			g        domain.Genre
		)
		if err := rows.Scan(&seriesID, &g.ID, &g.Slug, &g.Name); err != nil {
			return fmt.Errorf("scanning batch series genre: %w", err)
		}
		if ser, ok := seriesIndex[seriesID]; ok {
			ser.Genres = append(ser.Genres, g)
		}
	}
	return rows.Err()
}

func buildSeriesListQuery(filter service.SeriesFilter, countOnly bool) (string, []any) {
	var (
		where []string
		args  []any
		join  string
	)

	where = append(where, "s.licensed = 1", "s.published_at <= NOW()")

	if filter.GenreSlug != "" {
		join = " JOIN series_genres sg ON s.id = sg.series_id JOIN genres g ON sg.genre_id = g.id"
		where = append(where, "g.slug = ?")
		args = append(args, filter.GenreSlug)
	}

	if filter.YearFrom > 0 {
		where = append(where, "s.first_air_year >= ?")
		args = append(args, filter.YearFrom)
	}
	if filter.YearTo > 0 {
		where = append(where, "s.first_air_year <= ?")
		args = append(args, filter.YearTo)
	}
	if trimmed := strings.TrimSpace(filter.Query); trimmed != "" {
		if ft := buildFulltextBooleanQuery(trimmed); len([]rune(trimmed)) >= 3 && ft != "" {
			where = append(where, "MATCH(s.title, s.original_title) AGAINST(? IN BOOLEAN MODE)")
			args = append(args, ft)
		} else {
			where = append(where, "(s.title LIKE ? OR s.title LIKE ?)")
			args = append(args, trimmed+"%", "% "+trimmed+"%")
		}
	}

	var sb strings.Builder
	if countOnly {
		sb.WriteString("SELECT COUNT(DISTINCT s.id) FROM series s")
	} else {
		sb.WriteString(`
			SELECT s.id, s.idlix_id, s.slug, s.title, s.original_title, s.overview,
			       s.poster_path, s.backdrop_path, s.first_air_date, s.first_air_year,
			       s.number_of_seasons, s.number_of_episodes, s.vote_average,
			       s.trailer_url, s.stream_url, s.licensed, s.published_at
			FROM series s`)
	}

	sb.WriteString(join)
	sb.WriteString(" WHERE ")
	sb.WriteString(strings.Join(where, " AND "))

	if !countOnly {
		switch filter.Sort {
		case "recent":
			sb.WriteString(" ORDER BY s.published_at DESC, s.id DESC")
		case "year":
			sb.WriteString(" ORDER BY s.first_air_year DESC, s.id DESC")
		case "rating":
			sb.WriteString(" ORDER BY COALESCE(s.vote_average, 0) DESC, s.first_air_year DESC, s.id DESC")
		case "popular":
			sb.WriteString(" ORDER BY (SELECT COUNT(*) FROM user_media_logs uml WHERE uml.media_type = 'series' AND uml.media_slug = s.slug AND (uml.watched = 1 OR uml.liked = 1)) DESC, COALESCE(s.vote_average, 0) DESC, s.id DESC")
		case "title":
			sb.WriteString(" ORDER BY s.title ASC, s.id ASC")
		default:
			sb.WriteString(" ORDER BY s.id DESC")
		}
		if filter.Limit > 0 {
			sb.WriteString(" LIMIT ?")
			args = append(args, filter.Limit)
		}
		if filter.Offset > 0 {
			sb.WriteString(" OFFSET ?")
			args = append(args, filter.Offset)
		}
	}

	return sb.String(), args
}

type seriesScanner interface {
	Scan(dest ...any) error
}

func scanSeries(s seriesScanner) (domain.Series, error) {
	var (
		ser           domain.Series
		idlixID       sql.NullString
		origTitle     sql.NullString
		overview      sql.NullString
		poster        sql.NullString
		backdrop      sql.NullString
		firstAirDate  sql.NullString
		voteAvg       sql.NullString
		trailerURL    sql.NullString
		streamURL     sql.NullString
		publishedAt   sql.NullTime
	)

	err := s.Scan(
		&ser.ID, &idlixID, &ser.Slug, &ser.Title, &origTitle,
		&overview, &poster, &backdrop, &firstAirDate,
		&ser.FirstAirYear, &ser.NumberOfSeasons, &ser.NumberOfEpisodes,
		&voteAvg, &trailerURL, &streamURL, &ser.Licensed, &publishedAt,
	)
	if err != nil {
		return domain.Series{}, err
	}

	ser.IDLIXID = idlixID.String
	ser.OriginalTitle = origTitle.String
	ser.Overview = overview.String
	ser.PosterPath = poster.String
	ser.BackdropPath = backdrop.String
	ser.FirstAirDate = firstAirDate.String
	if voteAvg.Valid && voteAvg.String != "" {
		if v, err := strconv.ParseFloat(voteAvg.String, 64); err == nil {
			ser.VoteAverage = v
		}
	}
	ser.TrailerURL = trailerURL.String
	ser.StreamURL = streamURL.String
	if publishedAt.Valid {
		ser.PublishedAt = publishedAt.Time
	}
	return ser, nil
}

