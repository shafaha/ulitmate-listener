package medical_requests

import (
	"context"

	"github.com/google/uuid"
	"github.com/ultimate-listener/request-service/kafka"
	"github.com/ultimate-listener/request-service/models"
	"github.com/ultimate-listener/request-service/store"
)

type medicalRequestService struct {
	store    store.MedicalRequestStore
	producer *kafka.Producer
}

func NewMedicalRequestService(store store.MedicalRequestStore, producer *kafka.Producer) *medicalRequestService {
	return &medicalRequestService{
		store:    store,
		producer: producer,
	}
}

func (s *medicalRequestService) CreateMedicalRequest(ctx context.Context, request *models.MedicalRequest) error {
	userID := ctx.Value("user_id").(uuid.UUID)
	request.Request.CreatedBy = userID
	request.Request.UpdatedBy = userID
	request.Request.Type = "medical"
	request.Request.RequesterID = userID

	if err := s.store.Create(ctx, request); err != nil {
		return err
	}

	if err := s.producer.PublishMedicalRequestEvent(request); err != nil {
		// Log the error but don't fail the request
		// In production, you might want to implement retry logic
		return err
	}

	return nil
}

func (s *medicalRequestService) GetMedicalRequest(ctx context.Context, id uuid.UUID) (*models.MedicalRequest, error) {
	return s.store.Get(ctx, id)
}

func (s *medicalRequestService) UpdateMedicalRequest(ctx context.Context, request *models.MedicalRequest) error {
	userID := ctx.Value("user_id").(uuid.UUID)
	request.Request.UpdatedBy = userID

	if err := s.store.Update(ctx, request); err != nil {
		return err
	}

	if err := s.producer.PublishMedicalRequestEvent(request); err != nil {
		return err
	}

	return nil
}

func (s *medicalRequestService) DeleteMedicalRequest(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func (s *medicalRequestService) ListMedicalRequests(ctx context.Context, filters map[string]interface{}) ([]*models.MedicalRequest, error) {
	return s.store.List(ctx, filters)
}
