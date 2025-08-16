package refresh_token

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/ultimate-listener/authd/models"
	"github.com/ultimate-listener/authd/util"
)

type tokenStore struct {
	db *sql.DB
}

func NewTokenStore(db *sql.DB) *tokenStore {
	return &tokenStore{db: db}
}

func (r *tokenStore) Create(ctx context.Context, token *models.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query,
		token.ID,
		token.UserID,
		token.Token,
		token.ExpiresAt,
		token.CreatedAt,
	)
	if err != nil {
		return util.Error("failed to create refresh token")
	}
	return nil
}

func (r *tokenStore) GetByToken(ctx context.Context, tokenStr string) (*models.RefreshToken, error) {
	query := `
		SELECT id, user_id, token, expires_at, created_at, revoked_at
		FROM refresh_tokens
		WHERE token = $1
	`
	token := &models.RefreshToken{}
	err := r.db.QueryRowContext(ctx, query, tokenStr).Scan(
		&token.ID,
		&token.UserID,
		&token.Token,
		&token.ExpiresAt,
		&token.CreatedAt,
		&token.RevokedAt,
	)
	if err == sql.ErrNoRows {
		return nil, util.ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (r *tokenStore) Revoke(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = $1
		WHERE id = $2
	`
	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, now, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return util.ErrInvalidToken
	}

	return nil
}

func (r *tokenStore) DeleteExpired(ctx context.Context) error {
	query := `
		DELETE FROM refresh_tokens
		WHERE expires_at < $1
		OR (revoked_at IS NOT NULL AND revoked_at < $1)
	`
	_, err := r.db.ExecContext(ctx, query, time.Now())
	return err
}
