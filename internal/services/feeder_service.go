package services

import (
	"context"
	"errors"
	"fmt"

	"feeder-backend/internal/models"
	"feeder-backend/internal/repositories"
)

// Defines what the service does
type FeederService interface {
	RegisterFeeder(ctx context.Context, feeder *models.Feeder) error
}

type feederService struct {
	repo repositories.FeederRepository
}

func NewFeederService(repo repositories.FeederRepository) FeederService {
	return &feederService{
		repo: repo,
	}
}

func (s *feederService) RegisterFeeder(ctx context.Context, feeder *models.Feeder) error {
	if feeder.HouseID == 0 {
		return ErrHouseIDRequired
	}

	if feeder.MacAddress == "" {
		return ErrMacAddressRequired
	}

	if err := s.repo.Create(ctx, feeder); err != nil {
		if errors.Is(err, repositories.ErrDuplicate) {
			return ErrFeederAlreadyExists
		}
		if errors.Is(err, repositories.ErrForeignKeyViolation) {
			return ErrHouseNotFound
		}
		return fmt.Errorf("register feeder: %w", err)
	}

	return nil
}
