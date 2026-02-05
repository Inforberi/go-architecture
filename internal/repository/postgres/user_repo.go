package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"go-archeticture/internal/domain/errors"
	"go-archeticture/internal/domain/user"
	"go-archeticture/internal/infrastructure/postgres"
)

// userRepo реализует user.Repository через pgxpool.
type userRepo struct {
	pool *postgres.Pool
}

// NewUserRepo возвращает реализацию user.Repository.
func NewUserRepo(pool *postgres.Pool) user.Repository {
	return &userRepo{pool: pool}
}

const createUserSQL = `
INSERT INTO users (email, password_hash, created_at, updated_at)
VALUES ($1, $2, NOW(), NOW())
RETURNING id, email, password_hash, created_at, updated_at`

func (r *userRepo) Create(ctx context.Context, u *user.User) error {
	err := r.pool.QueryRow(ctx, createUserSQL, u.Email, u.PasswordHash).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return errors.ErrConflict
		}
		return err
	}
	return nil
}

const getByIDSQL = `SELECT id, email, password_hash, created_at, updated_at FROM users WHERE id = $1`

func (r *userRepo) GetByID(ctx context.Context, id int64) (*user.User, error) {
	var u user.User
	err := r.pool.QueryRow(ctx, getByIDSQL, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

const getByEmailSQL = `SELECT id, email, password_hash, created_at, updated_at FROM users WHERE email = $1`

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	var u user.User
	err := r.pool.QueryRow(ctx, getByEmailSQL, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

const updateUserSQL = `
UPDATE users SET email = $2, password_hash = $3, updated_at = NOW()
WHERE id = $1
RETURNING created_at, updated_at`

func (r *userRepo) Update(ctx context.Context, u *user.User) error {
	err := r.pool.QueryRow(ctx, updateUserSQL, u.ID, u.Email, u.PasswordHash).Scan(&u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return errors.ErrNotFound
		}
		if isUniqueViolation(err) {
			return errors.ErrConflict
		}
		return err
	}
	return nil
}

// isUniqueViolation проверяет pgx ошибку на unique violation (23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
