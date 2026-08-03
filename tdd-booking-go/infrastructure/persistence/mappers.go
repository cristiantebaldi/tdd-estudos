package persistence

import "github.com/cristiantebaldi/tdd-booking-go/domain"

type UserMapper struct{}

func (UserMapper) ToDomain(entity UserEntity) *domain.User {
	return domain.RestoreUser(entity.ID, entity.Name)
}

func (UserMapper) ToPersistence(domainModel *domain.User) UserEntity {
	return UserEntity{
		ID:   domainModel.ID(),
		Name: domainModel.Name(),
	}
}

type PropertyMapper struct{}

func (PropertyMapper) ToDomain(entity PropertyEntity) (*domain.Property, error) {
	property, err := domain.NewProperty(
		entity.ID,
		entity.Name,
		entity.Description,
		entity.MaxGuests,
		entity.BasePricePerNight,
	)
	if err != nil {
		return nil, err
	}

	for _, b := range entity.Bookings {
		guest, err := domain.NewUser(b.Guest.ID, b.Guest.Name)
		if err != nil {
			return nil, err
		}

		dateRange, err := domain.NewDateRange(b.StartDate, b.EndDate)
		if err != nil {
			return nil, err
		}

		domain.RestoreBooking(
			b.ID,
			property,
			guest,
			dateRange,
			b.GuestCount,
			domain.BookingStatus(b.Status),
			b.TotalPrice,
		)
	}

	return property, nil
}

func (PropertyMapper) ToPersistence(domainModel *domain.Property) PropertyEntity {
	return PropertyEntity{
		ID:                domainModel.ID(),
		Name:              domainModel.Name(),
		Description:       domainModel.Description(),
		MaxGuests:         domainModel.MaxGuests(),
		BasePricePerNight: domainModel.BasePricePerNight(),
	}
}

type BookingMapper struct{}

func (BookingMapper) ToDomain(entity BookingEntity, property *domain.Property) (*domain.Booking, error) {
	guest := UserMapper{}.ToDomain(entity.Guest)

	dateRange, err := domain.NewDateRange(entity.StartDate, entity.EndDate)
	if err != nil {
		return nil, err
	}

	if property == nil {
		property, err = PropertyMapper{}.ToDomain(entity.Property)
		if err != nil {
			return nil, err
		}
	}

	return domain.RestoreBooking(
		entity.ID,
		property,
		guest,
		dateRange,
		entity.GuestCount,
		domain.BookingStatus(entity.Status),
		entity.TotalPrice,
	), nil
}

func (BookingMapper) ToPersistence(domainModel *domain.Booking) BookingEntity {
	return BookingEntity{
		ID:         domainModel.ID(),
		PropertyID: domainModel.Property().ID(),
		Property:   PropertyMapper{}.ToPersistence(domainModel.Property()),
		GuestID:    domainModel.Guest().ID(),
		Guest:      UserMapper{}.ToPersistence(domainModel.Guest()),
		StartDate:  domainModel.DateRange().StartDate(),
		EndDate:    domainModel.DateRange().EndDate(),
		GuestCount: domainModel.GuestCount(),
		TotalPrice: domainModel.TotalPrice(),
		Status:     string(domainModel.Status()),
	}
}
