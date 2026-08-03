package application

import (
	"context"
	"errors"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/google/uuid"
)

type PropertyService struct {
	propertyRepository domain.PropertyRepository
}

func NewPropertyService(propertyRepository domain.PropertyRepository) *PropertyService {
	return &PropertyService{
		propertyRepository: propertyRepository,
	}
}

func (s *PropertyService) FindPropertyByID(ctx context.Context, id string) (*domain.Property, error) {
	return s.propertyRepository.FindByID(ctx, id)
}

func (s *PropertyService) CreateProperty(ctx context.Context, name, description string, maxGuests int, basePricePerNight float64) (*domain.Property, error) {
	if name == "" {
		return nil, errors.New("O nome da propriedade é obrigatório.")
	}
	if maxGuests <= 0 {
		return nil, errors.New("A capacidade máxima deve ser maior que zero.")
	}
	if basePricePerNight <= 0 {
		return nil, errors.New("O preço base por noite é obrigatório.")
	}

	property, err := domain.NewProperty(uuid.New().String(), name, description, maxGuests, basePricePerNight)
	if err != nil {
		return nil, err
	}

	if err := s.propertyRepository.Save(ctx, property); err != nil {
		return nil, err
	}

	return property, nil
}
