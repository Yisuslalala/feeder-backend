package services

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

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

	mac, err := normalizeMacAddress(feeder.MacAddress)
	if err != nil {
		return err
	}
	feeder.MacAddress = mac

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

func normalizeMacAddress(raw string) (string, error) {
	value := strings.TrimSpace(raw)

	if len(value) == 12 {
		value = value[0:2] + ":" + value[2:4] + ":" + value[4:6] + ":" + value[6:8] + ":" + value[8:10] + ":" + value[10:12]
	}

	mac, err := net.ParseMAC(value)
	if err != nil || len(mac) != 6 {
		return "", ErrInvalidMacAddress
	}

	return mac.String(), nil
}
