package application

import (
	"context"
	"errors"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/google/uuid"
)

type UserService struct {
	userRepository domain.UserRepository
}

func NewUserService(userRepository domain.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) FindUserByID(ctx context.Context, id string) (*domain.User, error) {
	return s.userRepository.FindByID(ctx, id)
}

func (s *UserService) CreateUser(ctx context.Context, name string) (*domain.User, error) {
	if name == "" {
		return nil, errors.New("O campo nome é obrigatório.")
	}

	user, err := domain.NewUser(uuid.New().String(), name)
	if err != nil {
		return nil, err
	}

	if err := s.userRepository.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
