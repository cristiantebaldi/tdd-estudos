package repository

import (
	"context"
	"sync"
	"github.com/cristiantebaldi/tdd-booking-go/domain"
)

type FakeBookingRepository struct {
	mu       sync.RWMutex
	bookings map[string]*domain.Booking
}

func NewFakeBookingRepository() *FakeBookingRepository {
	return &FakeBookingRepository{
		bookings: make(map[string]*domain.Booking),
	}
}

func (r *FakeBookingRepository) Save(ctx context.Context, booking *domain.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bookings[booking.ID()] = booking
	return nil
}

func (r *FakeBookingRepository) FindByID(ctx context.Context, id string) (*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	booking, exists := r.bookings[id]
	if !exists {
		return nil, nil
	}
	return booking, nil
}

func (r *FakeBookingRepository) Bookings() []*domain.Booking {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*domain.Booking, 0, len(r.bookings))
	for _, b := range r.bookings {
		list = append(list, b)
	}
	return list
}
