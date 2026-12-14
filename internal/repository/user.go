package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// UserStore is a MySQL-backed service.UserRepository, service.ProfileRepository, and service.AccountRepository.
type UserStore struct {
	db *sql.DB
}

// NewUserStore constructs a UserStore.
func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

var (
	_ service.UserRepository    = (*UserStore)(nil)
	_ service.ProfileRepository = (*UserStore)(nil)
	_ service.AccountRepository = (*UserStore)(nil)
)

func scanUser(row *sql.Row) (domain.User, error) {
	var u domain.User
	var emailVerifiedAt sql.NullTime
	var passwordChangedAt sql.NullTime
	err := row.Scan(
		&u.ID, &u.Email, &u.Username, &u.Bio, &u.PasswordHash, &u.DisplayName, &u.CreatedAt,
		&emailVerifiedAt, &passwordChangedAt,
	)
	if err != nil {
		return domain.User{}, err
	}
	if emailVerifiedAt.Valid {
		t := emailVerifiedAt.Time
		u.EmailVerifiedAt = &t
	}
	if passwordChangedAt.Valid {
		t := passwordChangedAt.Time
		u.PasswordChangedAt = &t
	}
	return u, nil
}

// ByEmail returns the user with the given (already normalized) email.
func (s *UserStore) ByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE email = ?`

	u, err := scanUser(s.db.QueryRowContext(ctx, query, email))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("loading user by email: %w", err)
	}
	return u, nil
}

// ByID returns the user with the given id.
func (s *UserStore) ByID(ctx context.Context, id int64) (domain.User, error) {
	const query = `SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE id = ?`

	u, err := scanUser(s.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("loading user by id %d: %w", id, err)
	}
	return u, nil
}

// ByUsername returns the user with the given normalized lowercase username.
func (s *UserStore) ByUsername(ctx context.Context, username string) (domain.User, error) {
	const query = `SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE username = ?`

	normalized := domain.NormalizeUsername(username)
	u, err := scanUser(s.db.QueryRowContext(ctx, query, normalized))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("loading user by username %q: %w", normalized, err)
	}
	return u, nil
}

// Create inserts a new user and returns it with its assigned id.
func (s *UserStore) Create(ctx context.Context, u domain.User) (domain.User, error) {
	const query = `INSERT INTO users (email, username, bio, password_hash, display_name, created_at) VALUES (?, ?, ?, ?, ?, ?)`

	res, err := s.db.ExecContext(ctx, query, u.Email, u.Username, u.Bio, u.PasswordHash, u.DisplayName, u.CreatedAt)
	if dupErr := duplicateUserError(err); dupErr != nil {
		return domain.User{}, dupErr
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("creating user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.User{}, fmt.Errorf("reading new user id: %w", err)
	}
	u.ID = id
	return u, nil
}

// UpdateProfile updates display_name, username, and bio for userID and returns the updated user.
func (s *UserStore) UpdateProfile(ctx context.Context, userID int64, displayName, username, bio string) (domain.User, error) {
	const query = `UPDATE users SET display_name = ?, username = ?, bio = ? WHERE id = ?`

	_, err := s.db.ExecContext(ctx, query, displayName, username, bio, userID)
	if dupErr := duplicateUserError(err); dupErr != nil {
		return domain.User{}, dupErr
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("updating user profile %d: %w", userID, err)
	}
	return s.ByID(ctx, userID)
}

// ProfileStats aggregates a user's public activity counts, average rating, rating histogram, and public list count.
func (s *UserStore) ProfileStats(ctx context.Context, userID int64) (domain.ProfileStats, error) {
	const logStatsQuery = `
		SELECT
			COALESCE(SUM(watched = 1), 0) AS watched_count,
			COALESCE(SUM(liked = 1), 0) AS liked_count,
			COALESCE(SUM(review_text IS NOT NULL AND TRIM(review_text) <> ''), 0) AS review_count,
			COUNT(rating) AS rating_count,
			COALESCE(AVG(rating) / 2.0, 0) AS average_rating
		FROM user_media_logs
		WHERE user_id = ?`

	var stats domain.ProfileStats
	var ratingCount int
	if err := s.db.QueryRowContext(ctx, logStatsQuery, userID).Scan(
		&stats.WatchedCount,
		&stats.LikedCount,
		&stats.ReviewCount,
		&ratingCount,
		&stats.AverageRating,
	); err != nil {
		return domain.ProfileStats{}, fmt.Errorf("loading profile log stats for user %d: %w", userID, err)
	}

	const histQuery = `
		SELECT rating, COUNT(*)
		FROM user_media_logs
		WHERE user_id = ? AND rating IS NOT NULL
		GROUP BY rating`

	rows, err := s.db.QueryContext(ctx, histQuery, userID)
	if err != nil {
		return domain.ProfileStats{}, fmt.Errorf("loading profile rating histogram for user %d: %w", userID, err)
	}
	defer rows.Close()

	countsByStep := make(map[uint8]int, 10)
	for rows.Next() {
		var step uint8
		var cnt int
		if err := rows.Scan(&step, &cnt); err != nil {
			return domain.ProfileStats{}, fmt.Errorf("scanning rating histogram for user %d: %w", userID, err)
		}
		countsByStep[step] = cnt
	}
	if err := rows.Err(); err != nil {
		return domain.ProfileStats{}, fmt.Errorf("iterating rating histogram for user %d: %w", userID, err)
	}

	histogram := make([]domain.RatingBucket, 10)
	for i := 0; i < 10; i++ {
		step := uint8(i + 1)
		ratingPtr := domain.HalfStepsToRating(&step)
		histogram[i] = domain.RatingBucket{
			Rating: *ratingPtr,
			Count:  countsByStep[step],
		}
	}
	stats.RatingHistogram = histogram

	const listCountQuery = `SELECT COUNT(*) FROM user_lists WHERE user_id = ? AND is_public = 1`
	if err := s.db.QueryRowContext(ctx, listCountQuery, userID).Scan(&stats.ListCount); err != nil {
		return domain.ProfileStats{}, fmt.Errorf("loading public list count for user %d: %w", userID, err)
	}

	return stats, nil
}

// ListFavorites returns the user's ordered Top 4 favorite items (always non-nil).
func (s *UserStore) ListFavorites(ctx context.Context, userID int64) ([]domain.FavoriteItem, error) {
	const query = `
		SELECT position, media_type, media_slug, title, COALESCE(poster_url, ''), release_year
		FROM user_favorites
		WHERE user_id = ?
		ORDER BY position ASC`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("listing favorites for user %d: %w", userID, err)
	}
	defer rows.Close()

	items := make([]domain.FavoriteItem, 0, 4)
	for rows.Next() {
		var item domain.FavoriteItem
		if err := rows.Scan(
			&item.Position,
			&item.MediaType,
			&item.MediaSlug,
			&item.Title,
			&item.PosterURL,
			&item.ReleaseYear,
		); err != nil {
			return nil, fmt.Errorf("scanning favorite for user %d: %w", userID, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating favorites for user %d: %w", userID, err)
	}
	return items, nil
}

// ReplaceFavorites atomically replaces all favorite slots for userID within a transaction.
func (s *UserStore) ReplaceFavorites(ctx context.Context, userID int64, items []domain.FavoriteItem) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting favorites tx for user %d: %w", userID, err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM user_favorites WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("clearing favorites for user %d: %w", userID, err)
	}

	const insertQuery = `
		INSERT INTO user_favorites (user_id, position, media_type, media_slug, title, poster_url, release_year)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	for i, item := range items {
		if _, err := tx.ExecContext(
			ctx,
			insertQuery,
			userID,
			i+1,
			item.MediaType,
			item.MediaSlug,
			item.Title,
			item.PosterURL,
			item.ReleaseYear,
		); err != nil {
			return fmt.Errorf("inserting favorite %d for user %d: %w", i+1, userID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing favorites for user %d: %w", userID, err)
	}
	return nil
}

func (s *UserStore) watchedYears(ctx context.Context, userID int64) ([]int, error) {
	const query = `
		SELECT DISTINCT YEAR(COALESCE(watched_at, DATE(created_at))) AS y
		FROM user_media_logs
		WHERE user_id = ? AND watched = 1
		ORDER BY y DESC`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("loading watched years for user %d: %w", userID, err)
	}
	defer rows.Close()

	years := make([]int, 0)
	for rows.Next() {
		var y sql.NullInt64
		if err := rows.Scan(&y); err != nil {
			return nil, fmt.Errorf("scanning watched year for user %d: %w", userID, err)
		}
		if y.Valid && y.Int64 > 0 {
			years = append(years, int(y.Int64))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating watched years for user %d: %w", userID, err)
	}
	return years, nil
}

// Diary returns chronological watched log entries for userID, optionally filtered by year (> 0).
func (s *UserStore) Diary(ctx context.Context, userID int64, year int) (domain.DiaryResponse, error) {
	availableYears, err := s.watchedYears(ctx, userID)
	if err != nil {
		return domain.DiaryResponse{}, err
	}

	args := []any{userID}
	yearClause := ""
	if year > 0 {
		yearClause = " AND YEAR(COALESCE(watched_at, DATE(created_at))) = ?"
		args = append(args, year)
	}

	query := fmt.Sprintf(`
		SELECT
			id,
			media_type,
			media_slug,
			title,
			COALESCE(poster_url, ''),
			release_year,
			DATE_FORMAT(COALESCE(watched_at, DATE(created_at)), '%%Y-%%m-%%d') AS watched_date,
			rating,
			liked,
			(review_text IS NOT NULL AND TRIM(review_text) <> '') AS has_review,
			contains_spoiler,
			COALESCE(review_text, '')
		FROM user_media_logs
		WHERE user_id = ? AND watched = 1%s
		ORDER BY COALESCE(watched_at, DATE(created_at)) DESC, id DESC
		LIMIT 500`, yearClause)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return domain.DiaryResponse{}, fmt.Errorf("loading diary for user %d: %w", userID, err)
	}
	defer rows.Close()

	entries := make([]domain.DiaryEntry, 0)
	for rows.Next() {
		var entry domain.DiaryEntry
		var rawRating sql.NullInt64
		if err := rows.Scan(
			&entry.ID,
			&entry.MediaType,
			&entry.MediaSlug,
			&entry.Title,
			&entry.PosterURL,
			&entry.ReleaseYear,
			&entry.WatchedDate,
			&rawRating,
			&entry.Liked,
			&entry.HasReview,
			&entry.ContainsSpoiler,
			&entry.ReviewText,
		); err != nil {
			return domain.DiaryResponse{}, fmt.Errorf("scanning diary entry for user %d: %w", userID, err)
		}
		if rawRating.Valid {
			step := uint8(rawRating.Int64)
			entry.Rating = domain.HalfStepsToRating(&step)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return domain.DiaryResponse{}, fmt.Errorf("iterating diary entries for user %d: %w", userID, err)
	}

	return domain.DiaryResponse{
		Year:           year,
		AvailableYears: availableYears,
		Entries:        entries,
	}, nil
}

// DetailedStats aggregates watch counts, film runtime, top genres, release decades, and monthly activity.
func (s *UserStore) DetailedStats(ctx context.Context, userID int64, year int, currentYear int) (domain.DetailedProfileStats, error) {
	availableYears, err := s.watchedYears(ctx, userID)
	if err != nil {
		return domain.DetailedProfileStats{}, err
	}

	activityYear := currentYear
	if year > 0 {
		activityYear = year
	} else if len(availableYears) > 0 {
		activityYear = availableYears[0]
	}

	stats := domain.DetailedProfileStats{
		Year:            year,
		ActivityYear:    activityYear,
		AvailableYears:  availableYears,
		TopGenres:       make([]domain.GenreStat, 0),
		Decades:         make([]domain.DecadeStat, 0),
		MonthlyActivity: make([]domain.MonthlyStat, 12),
	}

	yearClause := ""
	baseArgs := []any{userID}
	if year > 0 {
		yearClause = " AND YEAR(COALESCE(uml.watched_at, DATE(uml.created_at))) = ?"
		baseArgs = append(baseArgs, year)
	}

	summaryQuery := fmt.Sprintf(`
		SELECT
			COUNT(*) AS total_watched,
			COALESCE(SUM(uml.media_type = 'film'), 0) AS film_count,
			COALESCE(SUM(uml.media_type = 'series'), 0) AS series_count,
			COALESCE(SUM(CASE WHEN uml.media_type = 'film' THEN COALESCE(f.runtime_min, 0) ELSE 0 END), 0) AS total_film_minutes,
			COALESCE(AVG(uml.rating) / 2.0, 0) AS average_rating
		FROM user_media_logs uml
		LEFT JOIN films f ON uml.media_type = 'film' AND f.slug = uml.media_slug
		WHERE uml.user_id = ? AND uml.watched = 1%s`, yearClause)

	if err := s.db.QueryRowContext(ctx, summaryQuery, baseArgs...).Scan(
		&stats.TotalWatched,
		&stats.FilmCount,
		&stats.SeriesCount,
		&stats.TotalFilmMinutes,
		&stats.AverageRating,
	); err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("loading detailed stats summary for user %d: %w", userID, err)
	}

	genreQuery := fmt.Sprintf(`
		SELECT t.slug, t.name, COUNT(*) AS cnt, COALESCE(AVG(t.rating) / 2.0, 0) AS avg_rating
		FROM (
			SELECT g.id, g.slug, g.name, uml.rating
			FROM user_media_logs uml
			JOIN films f ON f.slug = uml.media_slug
			JOIN film_genres fg ON fg.film_id = f.id
			JOIN genres g ON g.id = fg.genre_id
			WHERE uml.user_id = ? AND uml.watched = 1 AND uml.media_type = 'film'%s
			UNION ALL
			SELECT g.id, g.slug, g.name, uml.rating
			FROM user_media_logs uml
			JOIN series s ON s.slug = uml.media_slug
			JOIN series_genres sg ON sg.series_id = s.id
			JOIN genres g ON g.id = sg.genre_id
			WHERE uml.user_id = ? AND uml.watched = 1 AND uml.media_type = 'series'%s
		) t
		GROUP BY t.id, t.slug, t.name
		ORDER BY cnt DESC, AVG(t.rating) DESC, t.name ASC
		LIMIT 8`, yearClause, yearClause)

	genreArgs := make([]any, 0, len(baseArgs)*2)
	genreArgs = append(genreArgs, baseArgs...)
	genreArgs = append(genreArgs, baseArgs...)

	genreRows, err := s.db.QueryContext(ctx, genreQuery, genreArgs...)
	if err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("loading top genres for user %d: %w", userID, err)
	}
	defer genreRows.Close()

	for genreRows.Next() {
		var gs domain.GenreStat
		if err := genreRows.Scan(&gs.Slug, &gs.Name, &gs.Count, &gs.AverageRating); err != nil {
			return domain.DetailedProfileStats{}, fmt.Errorf("scanning genre stat for user %d: %w", userID, err)
		}
		stats.TopGenres = append(stats.TopGenres, gs)
	}
	if err := genreRows.Err(); err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("iterating genre stats for user %d: %w", userID, err)
	}

	decadeQuery := fmt.Sprintf(`
		SELECT
			CASE WHEN uml.release_year < 1980 THEN 1970 ELSE FLOOR(uml.release_year / 10) * 10 END AS decade,
			COUNT(*) AS cnt
		FROM user_media_logs uml
		WHERE uml.user_id = ? AND uml.watched = 1 AND uml.release_year > 0%s
		GROUP BY decade
		ORDER BY decade DESC`, yearClause)

	decadeRows, err := s.db.QueryContext(ctx, decadeQuery, baseArgs...)
	if err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("loading decade stats for user %d: %w", userID, err)
	}
	defer decadeRows.Close()

	for decadeRows.Next() {
		var ds domain.DecadeStat
		if err := decadeRows.Scan(&ds.Decade, &ds.Count); err != nil {
			return domain.DetailedProfileStats{}, fmt.Errorf("scanning decade stat for user %d: %w", userID, err)
		}
		if ds.Decade == 1970 {
			ds.Label = "< 1980"
		} else {
			ds.Label = fmt.Sprintf("%d-an", ds.Decade)
		}
		stats.Decades = append(stats.Decades, ds)
	}
	if err := decadeRows.Err(); err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("iterating decade stats for user %d: %w", userID, err)
	}

	const monthlyQuery = `
		SELECT MONTH(COALESCE(watched_at, DATE(created_at))) AS m, COUNT(*) AS cnt
		FROM user_media_logs
		WHERE user_id = ? AND watched = 1 AND YEAR(COALESCE(watched_at, DATE(created_at))) = ?
		GROUP BY m`

	monthRows, err := s.db.QueryContext(ctx, monthlyQuery, userID, activityYear)
	if err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("loading monthly activity for user %d: %w", userID, err)
	}
	defer monthRows.Close()

	countsByMonth := make(map[int]int, 12)
	for monthRows.Next() {
		var m, cnt int
		if err := monthRows.Scan(&m, &cnt); err != nil {
			return domain.DetailedProfileStats{}, fmt.Errorf("scanning monthly activity for user %d: %w", userID, err)
		}
		countsByMonth[m] = cnt
	}
	if err := monthRows.Err(); err != nil {
		return domain.DetailedProfileStats{}, fmt.Errorf("iterating monthly activity for user %d: %w", userID, err)
	}

	for i := 0; i < 12; i++ {
		m := i + 1
		stats.MonthlyActivity[i] = domain.MonthlyStat{
			Month: m,
			Count: countsByMonth[m],
		}
	}

	return stats, nil
}

// MarkEmailVerified sets email_verified_at for userID.
func (s *UserStore) MarkEmailVerified(ctx context.Context, userID int64, at time.Time) error {
	const query = `UPDATE users SET email_verified_at = ? WHERE id = ?`
	if _, err := s.db.ExecContext(ctx, query, at, userID); err != nil {
		return fmt.Errorf("marking email verified for user %d: %w", userID, err)
	}
	return nil
}

// UpdatePassword updates password_hash and password_changed_at for userID.
func (s *UserStore) UpdatePassword(ctx context.Context, userID int64, hash string, at time.Time) error {
	const query = `UPDATE users SET password_hash = ?, password_changed_at = ? WHERE id = ?`
	if _, err := s.db.ExecContext(ctx, query, hash, at, userID); err != nil {
		return fmt.Errorf("updating password for user %d: %w", userID, err)
	}
	return nil
}

// UpdateEmail updates email and email_verified_at for userID, mapping duplicate key errors to domain.ErrEmailTaken.
func (s *UserStore) UpdateEmail(ctx context.Context, userID int64, email string, verifiedAt time.Time) error {
	const query = `UPDATE users SET email = ?, email_verified_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, email, verifiedAt, userID)
	if dupErr := duplicateUserError(err); dupErr != nil {
		return dupErr
	}
	if err != nil {
		return fmt.Errorf("updating email for user %d: %w", userID, err)
	}
	return nil
}

// Delete removes the user account with userID.
func (s *UserStore) Delete(ctx context.Context, userID int64) error {
	const query = `DELETE FROM users WHERE id = ?`
	if _, err := s.db.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("deleting user %d: %w", userID, err)
	}
	return nil
}

func isDuplicate(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func duplicateUserError(err error) error {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		return nil
	}
	msg := strings.ToLower(mysqlErr.Message)
	if strings.Contains(msg, "uq_users_username") || strings.Contains(msg, "username") {
		return domain.ErrUsernameTaken
	}
	return domain.ErrEmailTaken
}
