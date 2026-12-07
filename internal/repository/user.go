package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// UserStore is a MySQL-backed service.UserRepository and service.ProfileRepository.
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
)

// ByEmail returns the user with the given (already normalized) email.
func (s *UserStore) ByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT id, email, username, bio, password_hash, display_name, created_at FROM users WHERE email = ?`

	var u domain.User
	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Username, &u.Bio, &u.PasswordHash, &u.DisplayName, &u.CreatedAt,
	)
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
	const query = `SELECT id, email, username, bio, password_hash, display_name, created_at FROM users WHERE id = ?`

	var u domain.User
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Username, &u.Bio, &u.PasswordHash, &u.DisplayName, &u.CreatedAt,
	)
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
	const query = `SELECT id, email, username, bio, password_hash, display_name, created_at FROM users WHERE username = ?`

	normalized := domain.NormalizeUsername(username)
	var u domain.User
	err := s.db.QueryRowContext(ctx, query, normalized).Scan(
		&u.ID, &u.Email, &u.Username, &u.Bio, &u.PasswordHash, &u.DisplayName, &u.CreatedAt,
	)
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
