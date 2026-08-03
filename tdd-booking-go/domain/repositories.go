package domain

import "context"

type UserRepository interface {
	Save(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id string) (*User, error)
}

type PropertyRepository interface {
	Save(ctx context.Context, property *Property) error
	FindByID(ctx context.Context, id string) (*Property, error)
}

type BookingRepository interface {
	Save(ctx context.Context, booking *Booking) error
	FindByID(ctx context.Context, id string) (*Booking, error)
}
