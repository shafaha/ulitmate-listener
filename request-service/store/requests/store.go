package requests

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/ultimate-listener/request-service/models"
)

type RequestStore struct {
	db *sql.DB
}

func NewRequestStore(db *sql.DB) *RequestStore {
	return &RequestStore{db: db}
}

func (s *RequestStore) Create(ctx context.Context, req *models.Request) error {
	query := `
		INSERT INTO requests (
			topic, credit_rate, problem, status, requester_id, created_by, updated_by, claimed_by, type
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) RETURNING id, created_at, updated_at`

	err := s.db.QueryRowContext(ctx, query,
		req.Topic,
		req.CreditRate,
		req.Problem,
		req.Status,
		req.RequesterID,
		req.CreatedBy,
		req.UpdatedBy,
		req.ClaimedBy,
		req.Type,
	).Scan(&req.ID, &req.CreatedAt, &req.UpdatedAt)

	return err
}

func (s *RequestStore) Get(ctx context.Context, id uuid.UUID) (*models.Request, error) {
	query := `
		SELECT id, topic, credit_rate, problem, created_at, updated_at, status,
			   requester_id, created_by, updated_by, claimed_by, type
		FROM requests
		WHERE id = $1`

	req := &models.Request{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&req.ID,
		&req.Topic,
		&req.CreditRate,
		&req.Problem,
		&req.CreatedAt,
		&req.UpdatedAt,
		&req.Status,
		&req.RequesterID,
		&req.CreatedBy,
		&req.UpdatedBy,
		&req.ClaimedBy,
		&req.Type,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return req, nil
}

func (s *RequestStore) Update(ctx context.Context, req *models.Request) error {
	query := `
		UPDATE requests
		SET topic = $1,
			credit_rate = $2,
			problem = $3,
			status = $4,
			requester_id = $5,
			updated_by = $6,
			claimed_by = $7,
			type = $8,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
		RETURNING updated_at`

	result := s.db.QueryRowContext(ctx, query,
		req.Topic,
		req.CreditRate,
		req.Problem,
		req.Status,
		req.RequesterID,
		req.UpdatedBy,
		req.ClaimedBy,
		req.Type,
		req.ID,
	)

	if err := result.Scan(&req.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return errors.New("request not found")
		}
		return err
	}

	return nil
}

func (s *RequestStore) Delete(ctx context.Context, id uuid.UUID) error {
	query := "DELETE FROM requests WHERE id = $1"
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("request not found")
	}

	return nil
}

func (s *RequestStore) List(ctx context.Context, filters map[string]interface{}) ([]*models.Request, error) {
	query := `
		SELECT id, topic, credit_rate, problem, created_at, updated_at, status,
			   requester_id, created_by, updated_by, claimed_by, type
		FROM requests
		WHERE 1=1`

	var args []interface{}
	argPos := 1

	if typ, ok := filters["type"]; ok {
		query += ` AND type = $` + strconv.Itoa(argPos)
		args = append(args, typ)
		argPos++
	}

	if requesterID, ok := filters["requester_id"]; ok {
		query += ` AND requester_id = $` + strconv.Itoa(argPos)
		args = append(args, requesterID)
		argPos++
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []*models.Request
	for rows.Next() {
		req := &models.Request{}
		err := rows.Scan(
			&req.ID,
			&req.Topic,
			&req.CreditRate,
			&req.Problem,
			&req.CreatedAt,
			&req.UpdatedAt,
			&req.Status,
			&req.RequesterID,
			&req.CreatedBy,
			&req.UpdatedBy,
			&req.ClaimedBy,
			&req.Type,
		)
		if err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return requests, nil
}
