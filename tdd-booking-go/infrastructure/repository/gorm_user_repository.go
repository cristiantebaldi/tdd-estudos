package repository

import (
	"context"
	"errors"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/persistence"
	"gorm.io/gorm"
)

type GORMUserRepository struct {
	db     *gorm.DB
	mapper persistence.UserMapper
}

func NewGORMUserRepository(db *gorm.DB) *GORMUserRepository {
	return &GORMUserRepository{
		db:     db,
		mapper: persistence.UserMapper{},
	}
}

func (r *GORMUserRepository) Save(ctx context.Context, user *domain.User) error {
	entity := r.mapper.ToPersistence(user)
	return r.db.WithContext(ctx).Save(&entity).Error
}

func (r *GORMUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var entity persistence.UserEntity
	err := r.db.WithContext(ctx).First(&entity, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return r.mapper.ToDomain(entity), nil
}
