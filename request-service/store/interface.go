package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/ultimate-listener/request-service/models"
)

type RequestStore interface {
	Create(ctx context.Context, request *models.Request) error
	Get(ctx context.Context, id uuid.UUID) (*models.Request, error)
	Update(ctx context.Context, request *models.Request) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filters map[string]interface{}) ([]*models.Request, error)
}

type MedicalRequestStore interface {
	Create(ctx context.Context, request *models.MedicalRequest) error
	Get(ctx context.Context, id uuid.UUID) (*models.MedicalRequest, error)
	Update(ctx context.Context, request *models.MedicalRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filters map[string]interface{}) ([]*models.MedicalRequest, error)
}
