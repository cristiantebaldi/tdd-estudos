package domain

import (
	"errors"
	"math"
	"time"
)

type BookingStatus string

const (
	BookingStatusConfirmed BookingStatus = "CONFIRMED"
	BookingStatusCancelled BookingStatus = "CANCELLED"
)

type Booking struct {
	id         string
	property   *Property
	guest      *User
	dateRange  *DateRange
	guestCount int
	status     BookingStatus
	totalPrice float64
}

func NewBooking(id string, property *Property, guest *User, dateRange *DateRange, guestCount int) (*Booking, error) {
	if guestCount <= 0 {
		return nil, errors.New("O número de hópedes deve ser maior que zero.")
	}
	if err := property.ValidateGuestCount(guestCount); err != nil {
		return nil, err
	}
	if !property.IsAvailable(dateRange) {
		return nil, errors.New("A propriedade não está disponível para o período selecionado.")
	}

	booking := &Booking{
		id:         id,
		property:   property,
		guest:      guest,
		dateRange:  dateRange,
		guestCount: guestCount,
		status:     BookingStatusConfirmed,
		totalPrice: property.CalculateTotalPrice(dateRange),
	}

	property.AddBooking(booking)
	return booking, nil
}

func RestoreBooking(id string, property *Property, guest *User, dateRange *DateRange, guestCount int, status BookingStatus, totalPrice float64) *Booking {
	booking := &Booking{
		id:         id,
		property:   property,
		guest:      guest,
		dateRange:  dateRange,
		guestCount: guestCount,
		status:     status,
		totalPrice: totalPrice,
	}
	property.AddBooking(booking)
	return booking
}

func (b *Booking) ID() string {
	return b.id
}

func (b *Booking) Property() *Property {
	return b.property
}

func (b *Booking) Guest() *User {
	return b.guest
}

func (b *Booking) DateRange() *DateRange {
	return b.dateRange
}

func (b *Booking) GuestCount() int {
	return b.guestCount
}

func (b *Booking) Status() BookingStatus {
	return b.status
}

func (b *Booking) TotalPrice() float64 {
	return b.totalPrice
}

func (b *Booking) Cancel(currentDate time.Time) error {
	if b.status == BookingStatusCancelled {
		return errors.New("A reserva já está cancelada.")
	}

	checkInDate := b.dateRange.StartDate()
	diff := checkInDate.Sub(currentDate)
	daysUntilCheckIn := int(math.Ceil(diff.Hours() / 24.0))

	refundRule := GetRefundRule(daysUntilCheckIn)
	b.totalPrice = refundRule.CalculateRefund(b.totalPrice)
	b.status = BookingStatusCancelled
	return nil
}
