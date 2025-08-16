package client

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/ultimate-listener/authd/models"
	"github.com/ultimate-listener/authd/util"
)

// clientStore implements ClientRepository using PostgreSQL
type clientStore struct {
	db *sql.DB
}

func NewclientStore(db *sql.DB) *clientStore {
	return &clientStore{db: db}
}

func (r *clientStore) Create(ctx context.Context, client *models.Client) error {
	query := `
		INSERT INTO clients (id, client_id, client_secret, name, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query,
		client.ID,
		client.ClientID,
		client.ClientSecret,
		client.Name,
		client.CreatedAt,
	)
	if err != nil {
		return util.Error("failed to create client")
	}
	return nil
}

func (r *clientStore) GetByClientID(ctx context.Context, clientID string) (*models.Client, error) {
	query := `
		SELECT id, client_id, client_secret, name, created_at
		FROM clients
		WHERE client_id = $1
	`
	client := &models.Client{}
	err := r.db.QueryRowContext(ctx, query, clientID).Scan(
		&client.ID,
		&client.ClientID,
		&client.ClientSecret,
		&client.Name,
		&client.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, util.ErrClientNotFound
	}
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (r *clientStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Client, error) {
	query := `
		SELECT id, client_id, client_secret, name, created_at
		FROM clients
		WHERE id = $1
	`
	client := &models.Client{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&client.ID,
		&client.ClientID,
		&client.ClientSecret,
		&client.Name,
		&client.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, util.ErrClientNotFound
	}
	if err != nil {
		return nil, err
	}
	return client, nil
}
