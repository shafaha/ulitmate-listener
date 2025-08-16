package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/ultimate-listener/request-service/models"
)

type RequestService interface {
	CreateRequest(ctx context.Context, request *models.Request) error
	GetRequest(ctx context.Context, id uuid.UUID) (*models.Request, error)
	UpdateRequest(ctx context.Context, request *models.Request) error
	DeleteRequest(ctx context.Context, id uuid.UUID) error
	ListRequests(ctx context.Context, filters map[string]interface{}) ([]*models.Request, error)
}

type MedicalRequestService interface {
	CreateMedicalRequest(ctx context.Context, request *models.MedicalRequest) error
	GetMedicalRequest(ctx context.Context, id uuid.UUID) (*models.MedicalRequest, error)
	UpdateMedicalRequest(ctx context.Context, request *models.MedicalRequest) error
	DeleteMedicalRequest(ctx context.Context, id uuid.UUID) error
	ListMedicalRequests(ctx context.Context, filters map[string]interface{}) ([]*models.MedicalRequest, error)
}
