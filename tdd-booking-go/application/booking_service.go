package application

import (
	"context"
	"errors"
	"time"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/google/uuid"
)

type BookingService struct {
	bookingRepository domain.BookingRepository
	propertyService   *PropertyService
	userService       *UserService
	dateRangeFactory  domain.DateRangeFactory
}

func NewBookingService(
	bookingRepository domain.BookingRepository,
	propertyService *PropertyService,
	userService *UserService,
	dateRangeFactory domain.DateRangeFactory,
) *BookingService {
	return &BookingService{
		bookingRepository: bookingRepository,
		propertyService:   propertyService,
		userService:       userService,
		dateRangeFactory:  dateRangeFactory,
	}
}

func (s *BookingService) CreateBooking(ctx context.Context, dto CreateBookingDTO) (*domain.Booking, error) {
	property, err := s.propertyService.FindPropertyByID(ctx, dto.PropertyID)
	if err != nil {
		return nil, err
	}
	if property == nil {
		return nil, errors.New("Propriedade não encontrada.")
	}

	guest, err := s.userService.FindUserByID(ctx, dto.GuestID)
	if err != nil {
		return nil, err
	}
	if guest == nil {
		return nil, errors.New("Usuário não encontrado.")
	}

	dateRange, err := s.dateRangeFactory.Create(dto.StartDate, dto.EndDate)
	if err != nil {
		return nil, err
	}

	bookingID := uuid.New().String()
	booking, err := domain.NewBooking(bookingID, property, guest, dateRange, dto.GuestCount)
	if err != nil {
		return nil, err
	}

	err = s.bookingRepository.Save(ctx, booking)
	if err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) CancelBooking(ctx context.Context, bookingID string) error {
	booking, err := s.bookingRepository.FindByID(ctx, bookingID)
	if err != nil {
		return err
	}
	if booking == nil {
		return errors.New("Reserva não encontrada.")
	}

	err = booking.Cancel(time.Now())
	if err != nil {
		return err
	}

	return s.bookingRepository.Save(ctx, booking)
}
