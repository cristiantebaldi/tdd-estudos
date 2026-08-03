package repository

import (
	"context"
	"errors"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/persistence"
	"gorm.io/gorm"
)

type GORMBookingRepository struct {
	db     *gorm.DB
	mapper persistence.BookingMapper
}

func NewGORMBookingRepository(db *gorm.DB) *GORMBookingRepository {
	return &GORMBookingRepository{
		db:     db,
		mapper: persistence.BookingMapper{},
	}
}

func (r *GORMBookingRepository) Save(ctx context.Context, booking *domain.Booking) error {
	entity := r.mapper.ToPersistence(booking)
	return r.db.WithContext(ctx).Save(&entity).Error
}

func (r *GORMBookingRepository) FindByID(ctx context.Context, id string) (*domain.Booking, error) {
	var entity persistence.BookingEntity
	err := r.db.WithContext(ctx).Preload("Guest").Preload("Property").First(&entity, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return r.mapper.ToDomain(entity, nil)
}
