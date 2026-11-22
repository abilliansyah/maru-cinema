package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// UserStore is a MySQL-backed service.UserRepository.
type UserStore struct {
	db *sql.DB
}

// NewUserStore constructs a UserStore.
func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

var _ service.UserRepository = (*UserStore)(nil)

// ByEmail returns the user with the given (already normalized) email.
func (s *UserStore) ByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT id, email, password_hash, display_name, created_at FROM users WHERE email = ?`

	var u domain.User
	err := s.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt)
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
	const query = `SELECT id, email, password_hash, display_name, created_at FROM users WHERE id = ?`

	var u domain.User
	err := s.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("loading user by id %d: %w", id, err)
	}
	return u, nil
}

// Create inserts a new user and returns it with its assigned id.
func (s *UserStore) Create(ctx context.Context, u domain.User) (domain.User, error) {
	const query = `INSERT INTO users (email, password_hash, display_name, created_at) VALUES (?, ?, ?, ?)`

	res, err := s.db.ExecContext(ctx, query, u.Email, u.PasswordHash, u.DisplayName, u.CreatedAt)
	if isDuplicate(err) {
		return domain.User{}, domain.ErrEmailTaken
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

func isDuplicate(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
