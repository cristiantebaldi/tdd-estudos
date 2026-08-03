package repository

import (
	"context"
	"errors"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/persistence"
	"gorm.io/gorm"
)

type GORMPropertyRepository struct {
	db     *gorm.DB
	mapper persistence.PropertyMapper
}

func NewGORMPropertyRepository(db *gorm.DB) *GORMPropertyRepository {
	return &GORMPropertyRepository{
		db:     db,
		mapper: persistence.PropertyMapper{},
	}
}

func (r *GORMPropertyRepository) Save(ctx context.Context, property *domain.Property) error {
	entity := r.mapper.ToPersistence(property)
	return r.db.WithContext(ctx).Save(&entity).Error
}

func (r *GORMPropertyRepository) FindByID(ctx context.Context, id string) (*domain.Property, error) {
	var entity persistence.PropertyEntity
	err := r.db.WithContext(ctx).Preload("Bookings").Preload("Bookings.Guest").First(&entity, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return r.mapper.ToDomain(entity)
}
