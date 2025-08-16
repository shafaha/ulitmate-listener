package requests

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/ultimate-listener/request-service/kafka"
	"github.com/ultimate-listener/request-service/models"
	"github.com/ultimate-listener/request-service/store/requests"
)

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrNotFound       = errors.New("request not found")
)

type requestService struct {
	store    *requests.RequestStore
	producer *kafka.Producer
}

func NewRequestService(store *requests.RequestStore, producer *kafka.Producer) *requestService {
	return &requestService{
		store:    store,
		producer: producer,
	}
}

func (s *requestService) validateRequest(req *models.Request) error {
	if req.Type != "general" && req.Type != "medical" {
		log.Println("Invalid request type:", req.Type)
		return ErrInvalidRequest
	}
	return nil
}

func (s *requestService) CreateRequest(ctx context.Context, req *models.Request) error {
	if err := s.validateRequest(req); err != nil {
		log.Println("Error publishing request event:", err)
		return err
	}

	if err := s.store.Create(ctx, req); err != nil {
		log.Println("Error publishing request event:", err)
		return err
	}

	// TODO: Implement PublishRequestEvent in kafka.Producer
	if err := s.producer.PublishRequestEvent(req); err != nil {
		log.Println("Error publishing request event:", err)
		return err
	}

	return nil
}

func (s *requestService) GetRequest(ctx context.Context, id uuid.UUID) (*models.Request, error) {
	req, err := s.store.Get(ctx, id)
	if err != nil {
		log.Println("Error publishing request event:", err)
		return nil, err
	}
	if req == nil {
		log.Println("Request not found")
		return nil, ErrNotFound
	}
	return req, nil
}

func (s *requestService) UpdateRequest(ctx context.Context, req *models.Request) error {
	if err := s.validateRequest(req); err != nil {
		log.Println("Error publishing request event:", err)
		return err
	}

	if err := s.store.Update(ctx, req); err != nil {
		if err.Error() == "request not found" {
			log.Println("Request not found")
			return ErrNotFound
		}
		return err
	}

	// TODO: Implement PublishRequestEvent in kafka.Producer
	if err := s.producer.PublishRequestEvent(req); err != nil {
		log.Println("Error publishing request event:", err)
		return err
	}

	return nil
}

func (s *requestService) DeleteRequest(ctx context.Context, id uuid.UUID) error {
	if err := s.store.Delete(ctx, id); err != nil {
		if err.Error() == "request not found" {
			log.Println("Error publishing request event:", err)
			return ErrNotFound
		}
		return err
	}
	return nil
}

func (s *requestService) ListRequests(ctx context.Context, filters map[string]interface{}) ([]*models.Request, error) {
	return s.store.List(ctx, filters)
}
