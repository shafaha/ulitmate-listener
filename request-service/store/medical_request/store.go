package medical_request

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/ultimate-listener/request-service/models"
)

type MedicalRequestStore struct {
	db *sql.DB
}

func NewMedicalRequestStore(db *sql.DB) *MedicalRequestStore {
	return &MedicalRequestStore{db: db}
}

func (s *MedicalRequestStore) Create(ctx context.Context, req *models.MedicalRequest) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// First create the base request
	baseQuery := `
		INSERT INTO requests (
			topic, credit_rate, problem, status, requester_id, created_by, updated_by, claimed_by, type
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) RETURNING id, created_at, updated_at`

	err = tx.QueryRowContext(ctx, baseQuery,
		req.Request.Topic,
		req.Request.CreditRate,
		req.Request.Problem,
		req.Request.Status,
		req.Request.RequesterID,
		req.Request.CreatedBy,
		req.Request.UpdatedBy,
		req.Request.ClaimedBy,
		"medical",
	).Scan(&req.Request.ID, &req.Request.CreatedAt, &req.Request.UpdatedAt)

	if err != nil {
		return err
	}

	// Then create the medical request
	medicalQuery := `
		INSERT INTO medical_requests (request_id, disease, symptoms)
		VALUES ($1, $2, $3)`

	req.RequestID = req.Request.ID
	_, err = tx.ExecContext(ctx, medicalQuery,
		req.RequestID,
		req.Disease,
		req.Symptoms,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *MedicalRequestStore) Get(ctx context.Context, id uuid.UUID) (*models.MedicalRequest, error) {
	query := `
		SELECT 
			r.id, r.topic, r.credit_rate, r.problem, r.created_at, r.updated_at, r.status,
			r.requester_id, r.created_by, r.updated_by, r.claimed_by, r.type,
			m.disease, m.symptoms
		FROM requests r
		JOIN medical_requests m ON m.request_id = r.id
		WHERE r.id = $1`

	req := &models.MedicalRequest{
		Request: models.Request{},
	}

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&req.Request.ID,
		&req.Request.Topic,
		&req.Request.CreditRate,
		&req.Request.Problem,
		&req.Request.CreatedAt,
		&req.Request.UpdatedAt,
		&req.Request.Status,
		&req.Request.RequesterID,
		&req.Request.CreatedBy,
		&req.Request.UpdatedBy,
		&req.Request.ClaimedBy,
		&req.Request.Type,
		&req.Disease,
		&req.Symptoms,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	req.RequestID = req.Request.ID
	return req, nil
}

func (s *MedicalRequestStore) Update(ctx context.Context, req *models.MedicalRequest) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update base request
	baseQuery := `
		UPDATE requests
		SET topic = $1,
			credit_rate = $2,
			problem = $3,
			status = $4,
			requester_id = $5,
			updated_by = $6,
			claimed_by = $7,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
		RETURNING updated_at`

	err = tx.QueryRowContext(ctx, baseQuery,
		req.Request.Topic,
		req.Request.CreditRate,
		req.Request.Problem,
		req.Request.Status,
		req.Request.RequesterID,
		req.Request.UpdatedBy,
		req.Request.ClaimedBy,
		req.RequestID,
	).Scan(&req.Request.UpdatedAt)

	if err == sql.ErrNoRows {
		return errors.New("medical request not found")
	}
	if err != nil {
		return err
	}

	// Update medical request
	medicalQuery := `
		UPDATE medical_requests
		SET disease = $1,
			symptoms = $2
		WHERE request_id = $3`

	result, err := tx.ExecContext(ctx, medicalQuery,
		req.Disease,
		req.Symptoms,
		req.RequestID,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("medical request not found")
	}

	return tx.Commit()
}

func (s *MedicalRequestStore) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete medical request first (due to foreign key constraint)
	medicalQuery := "DELETE FROM medical_requests WHERE request_id = $1"
	result, err := tx.ExecContext(ctx, medicalQuery, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("medical request not found")
	}

	// Then delete base request
	baseQuery := "DELETE FROM requests WHERE id = $1"
	_, err = tx.ExecContext(ctx, baseQuery, id)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *MedicalRequestStore) List(ctx context.Context, filters map[string]interface{}) ([]*models.MedicalRequest, error) {
	query := `
		SELECT 
			r.id, r.topic, r.credit_rate, r.problem, r.created_at, r.updated_at, r.status,
			r.requester_id, r.created_by, r.updated_by, r.claimed_by, r.type,
			m.disease, m.symptoms
		FROM requests r
		JOIN medical_requests m ON m.request_id = r.id
		WHERE 1=1`

	var args []interface{}
	argPos := 1

	if requesterID, ok := filters["requester_id"]; ok {
		query += ` AND r.requester_id = $` + string(argPos)
		args = append(args, requesterID)
		argPos++
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []*models.MedicalRequest
	for rows.Next() {
		req := &models.MedicalRequest{
			Request: models.Request{},
		}
		err := rows.Scan(
			&req.Request.ID,
			&req.Request.Topic,
			&req.Request.CreditRate,
			&req.Request.Problem,
			&req.Request.CreatedAt,
			&req.Request.UpdatedAt,
			&req.Request.Status,
			&req.Request.RequesterID,
			&req.Request.CreatedBy,
			&req.Request.UpdatedBy,
			&req.Request.ClaimedBy,
			&req.Request.Type,
			&req.Disease,
			&req.Symptoms,
		)
		if err != nil {
			return nil, err
		}
		req.RequestID = req.Request.ID
		requests = append(requests, req)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return requests, nil
}
