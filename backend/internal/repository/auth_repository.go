package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/explorekh/backend/internal/models"
	"github.com/jmoiron/sqlx"
)

var ErrEmailExists = errors.New("email already exists")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrRefreshTokenInvalid = errors.New("invalid refresh token")

type AuthRepository struct {
	db *sqlx.DB
}

func NewAuthRepository(db *sqlx.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateUser(ctx context.Context, email, passwordHash, fullName string) (models.AuthUser, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, full_name) VALUES (?, ?, ?)`,
		email, passwordHash, fullName,
	)
	if err != nil {
		if isDuplicateKeyError(err) {
			return models.AuthUser{}, ErrEmailExists
		}
		return models.AuthUser{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.AuthUser{}, err
	}
	return r.GetUserByID(ctx, id)
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (models.AuthUser, string, error) {
	var row struct {
		models.AuthUser
		PasswordHash string `db:"password_hash"`
	}
	err := r.db.GetContext(ctx, &row, `
		SELECT id, email, password_hash, full_name, avatar_url, role, created_at
		FROM users WHERE email = ? LIMIT 1`, email)
	if errors.Is(err, sql.ErrNoRows) {
		return models.AuthUser{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return models.AuthUser{}, "", err
	}
	return row.AuthUser, row.PasswordHash, nil
}

func (r *AuthRepository) GetUserByID(ctx context.Context, id int64) (models.AuthUser, error) {
	var user models.AuthUser
	err := r.db.GetContext(ctx, &user, `
		SELECT id, email, full_name, avatar_url, role, created_at
		FROM users WHERE id = ? LIMIT 1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.AuthUser{}, sql.ErrNoRows
	}
	return user, err
}

func (r *AuthRepository) SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES (?, ?, ?)`, userID, tokenHash, expiresAt)
	return err
}

func (r *AuthRepository) GetRefreshTokenUser(ctx context.Context, tokenHash string) (int64, error) {
	var userID int64
	err := r.db.GetContext(ctx, &userID, `
		SELECT user_id FROM refresh_tokens
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > ?
		LIMIT 1`, tokenHash, time.Now())
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrRefreshTokenInvalid
	}
	return userID, err
}

func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE token_hash = ? AND revoked_at IS NULL`,
		time.Now(), tokenHash)
	return err
}

func (r *AuthRepository) RevokeUserRefreshTokens(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL`,
		time.Now(), userID)
	return err
}

func isDuplicateKeyError(err error) bool {
	return err != nil && (contains(err.Error(), "Duplicate entry") || contains(err.Error(), "duplicate key"))
}

func contains(value, part string) bool {
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
