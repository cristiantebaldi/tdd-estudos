package domain

import (
	"errors"
	"fmt"
)

type Property struct {
	id                string
	name              string
	description       string
	maxGuests         int
	basePricePerNight float64
	bookings          []*Booking
}

func NewProperty(id, name, description string, maxGuests int, basePricePerNight float64) (*Property, error) {
	if name == "" {
		return nil, errors.New("O nome é obrigatório")
	}
	if maxGuests <= 0 {
		return nil, errors.New("O número máximo de hóspedes deve ser maior que zero")
	}
	if basePricePerNight <= 0 {
		return nil, errors.New("O preço base por noite deve ser maior que zero.")
	}
	return &Property{
		id:                id,
		name:              name,
		description:       description,
		maxGuests:         maxGuests,
		basePricePerNight: basePricePerNight,
		bookings:          []*Booking{},
	}, nil
}

func RestoreProperty(id, name, description string, maxGuests int, basePricePerNight float64, bookings []*Booking) *Property {
	return &Property{
		id:                id,
		name:              name,
		description:       description,
		maxGuests:         maxGuests,
		basePricePerNight: basePricePerNight,
		bookings:          bookings,
	}
}

func (p *Property) ID() string {
	return p.id
}

func (p *Property) Name() string {
	return p.name
}

func (p *Property) Description() string {
	return p.description
}

func (p *Property) MaxGuests() int {
	return p.maxGuests
}

func (p *Property) BasePricePerNight() float64 {
	return p.basePricePerNight
}

func (p *Property) ValidateGuestCount(guestCount int) error {
	if guestCount > p.maxGuests {
		return fmt.Errorf("Número máximo de hóspedes excedido. Máximo permitido: %d.", p.maxGuests)
	}
	return nil
}

func (p *Property) CalculateTotalPrice(dateRange *DateRange) float64 {
	totalNights := dateRange.TotalNights()
	totalPrice := float64(totalNights) * p.basePricePerNight
	if totalNights >= 7 {
		totalPrice *= 0.9
	}
	return totalPrice
}

func (p *Property) IsAvailable(dateRange *DateRange) bool {
	for _, b := range p.bookings {
		if b.status == BookingStatusConfirmed && b.dateRange.Overlaps(dateRange) {
			return false
		}
	}
	return true
}

func (p *Property) AddBooking(booking *Booking) {
	p.bookings = append(p.bookings, booking)
}

func (p *Property) Bookings() []*Booking {
	copied := make([]*Booking, len(p.bookings))
	copy(copied, p.bookings)
	return copied
}
