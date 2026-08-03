package persistence

import (
	"testing"
	"time"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
)

func parseDate(value string) time.Time {
	t, _ := time.Parse("2006-01-02", value)
	return t
}

func TestUserMapper(t *testing.T) {
	mapper := UserMapper{}

	t.Run("should map domain user to persistence entity", func(t *testing.T) {
		user, _ := domain.NewUser("1", "John Doe")
		entity := mapper.ToPersistence(user)

		if entity.ID != "1" {
			t.Errorf("expected ID '1', got %s", entity.ID)
		}
		if entity.Name != "John Doe" {
			t.Errorf("expected Name 'John Doe', got %s", entity.Name)
		}
	})

	t.Run("should map persistence entity to domain user", func(t *testing.T) {
		entity := UserEntity{
			ID:   "2",
			Name: "Jane Smith",
		}
		user := mapper.ToDomain(entity)

		if user.ID() != "2" {
			t.Errorf("expected ID '2', got %s", user.ID())
		}
		if user.Name() != "Jane Smith" {
			t.Errorf("expected Name 'Jane Smith', got %s", user.Name())
		}
	})
}

func TestPropertyMapper(t *testing.T) {
	mapper := PropertyMapper{}

	t.Run("should map domain property to persistence entity", func(t *testing.T) {
		property, _ := domain.NewProperty("1", "Beach House", "A nice house", 4, 150.0)
		entity := mapper.ToPersistence(property)

		if entity.ID != "1" {
			t.Errorf("expected ID '1', got %s", entity.ID)
		}
		if entity.Name != "Beach House" {
			t.Errorf("expected Name 'Beach House', got %s", entity.Name)
		}
		if entity.Description != "A nice house" {
			t.Errorf("expected Description 'A nice house', got %s", entity.Description)
		}
		if entity.MaxGuests != 4 {
			t.Errorf("expected MaxGuests 4, got %d", entity.MaxGuests)
		}
		if entity.BasePricePerNight != 150.0 {
			t.Errorf("expected BasePricePerNight 150.0, got %f", entity.BasePricePerNight)
		}
	})

	t.Run("should map persistence entity to domain property without bookings", func(t *testing.T) {
		entity := PropertyEntity{
			ID:                "2",
			Name:              "Cabin",
			Description:       "Cozy cabin",
			MaxGuests:         2,
			BasePricePerNight: 80.0,
		}
		property, err := mapper.ToDomain(entity)
		if err != nil {
			t.Error(err)
		}

		if property.ID() != "2" {
			t.Errorf("expected ID '2', got %s", property.ID())
		}
		if property.Name() != "Cabin" {
			t.Errorf("expected Name 'Cabin', got %s", property.Name())
		}
		if len(property.Bookings()) != 0 {
			t.Errorf("expected 0 bookings, got %d", len(property.Bookings()))
		}
	})

	t.Run("should return error when converting invalid PropertyEntity", func(t *testing.T) {
		entity := PropertyEntity{
			ID:                "3",
			Description:       "Sem nome",
			MaxGuests:         2,
			BasePricePerNight: 80.0,
		}

		_, err := mapper.ToDomain(entity)
		if err == nil {
			t.Fatal("esperava erro, obteve nil")
		}
	})
}

func TestBookingMapper(t *testing.T) {
	bookingMapper := BookingMapper{}

	t.Run("should map domain booking to persistence entity", func(t *testing.T) {
		property, _ := domain.NewProperty("prop-1", "Cabin", "Cozy cabin", 2, 80.0)
		guest, _ := domain.NewUser("user-1", "Jane")
		dateRange, _ := domain.NewDateRange(parseDate("2024-12-01"), parseDate("2024-12-05"))
		booking, _ := domain.NewBooking("b-1", property, guest, dateRange, 2)

		entity := bookingMapper.ToPersistence(booking)

		if entity.ID != "b-1" {
			t.Errorf("expected ID 'b-1', got %s", entity.ID)
		}
		if entity.PropertyID != "prop-1" {
			t.Errorf("expected PropertyID 'prop-1', got %s", entity.PropertyID)
		}
		if entity.GuestID != "user-1" {
			t.Errorf("expected GuestID 'user-1', got %s", entity.GuestID)
		}
		if entity.GuestCount != 2 {
			t.Errorf("expected GuestCount 2, got %d", entity.GuestCount)
		}
		if entity.TotalPrice != 320.0 { // 4 nights * 80
			t.Errorf("expected TotalPrice 320.0, got %f", entity.TotalPrice)
		}
		if entity.Status != "CONFIRMED" {
			t.Errorf("expected Status 'CONFIRMED', got %s", entity.Status)
		}
	})

	t.Run("should map persistence entity to domain booking", func(t *testing.T) {
		entity := BookingEntity{
			ID:         "b-2",
			PropertyID: "prop-2",
			Property: PropertyEntity{
				ID:                "prop-2",
				Name:              "Cabin",
				Description:       "Cozy cabin",
				MaxGuests:         2,
				BasePricePerNight: 80.0,
			},
			GuestID: "user-2",
			Guest: UserEntity{
				ID:   "user-2",
				Name: "Jane",
			},
			StartDate:  parseDate("2024-12-01"),
			EndDate:    parseDate("2024-12-05"),
			GuestCount: 2,
			TotalPrice: 320.0,
			Status:     "CONFIRMED",
		}

		booking, err := bookingMapper.ToDomain(entity, nil)
		if err != nil {
			t.Error(err)
		}

		if booking.ID() != "b-2" {
			t.Errorf("expected ID 'b-2', got %s", booking.ID())
		}
		if booking.Property().ID() != "prop-2" {
			t.Errorf("expected Property ID 'prop-2', got %s", booking.Property().ID())
		}
		if booking.Guest().ID() != "user-2" {
			t.Errorf("expected Guest ID 'user-2', got %s", booking.Guest().ID())
		}
		if booking.GuestCount() != 2 {
			t.Errorf("expected GuestCount 2, got %d", booking.GuestCount())
		}
		if booking.TotalPrice() != 320.0 {
			t.Errorf("expected TotalPrice 320.0, got %f", booking.TotalPrice())
		}
		if booking.Status() != domain.BookingStatusConfirmed {
			t.Errorf("expected Status 'CONFIRMED', got %s", booking.Status())
		}
	})
}
