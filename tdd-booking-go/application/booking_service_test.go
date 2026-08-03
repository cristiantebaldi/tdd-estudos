package application

import (
	"context"
	"strings"
	"testing"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/repository"
)

func TestBookingService(t *testing.T) {
	ctx := context.Background()

	t.Run("deve criar uma reserva com sucesso usando repositório fake", func(t *testing.T) {
		fakeBookingRepo := repository.NewFakeBookingRepository()
		fakePropertyRepo := repository.NewFakePropertyRepository()
		fakeUserRepo := repository.NewFakeUserRepository()

		propertyService := NewPropertyService(fakePropertyRepo)
		userService := NewUserService(fakeUserRepo)
		dateRangeFactory := &domain.DefaultDateRangeFactory{}

		bookingService := NewBookingService(fakeBookingRepo, propertyService, userService, dateRangeFactory)

		dto := CreateBookingDTO{
			PropertyID: "1",
			GuestID:    "1",
			StartDate:  parseDate("2024-12-20"),
			EndDate:    parseDate("2024-12-25"),
			GuestCount: 2,
		}

		booking, err := bookingService.CreateBooking(ctx, dto)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if booking.ID() == "" {
			t.Error("esperava ID da reserva preenchido")
		}
		if booking.Status() != domain.BookingStatusConfirmed {
			t.Errorf("esperava status CONFIRMED, obteve %s", booking.Status())
		}
		if booking.TotalPrice() != 500.0 { // 5 nights * 100 basePricePerNight
			t.Errorf("esperava preço total 500.0, obteve %f", booking.TotalPrice())
		}

		savedBooking, err := fakeBookingRepo.FindByID(ctx, booking.ID())
		if err != nil {
			t.Fatalf("erro ao buscar reserva salva: %v", err)
		}
		if savedBooking == nil {
			t.Fatal("reserva não foi salva no repositório")
		}
		if savedBooking.ID() != booking.ID() {
			t.Errorf("esperava ID %s, obteve %s", booking.ID(), savedBooking.ID())
		}
	})

	t.Run("deve lançar um erro quando a propriedade não for encontrada", func(t *testing.T) {
		fakeBookingRepo := repository.NewFakeBookingRepository()
		fakePropertyRepo := repository.NewFakePropertyRepository()
		fakeUserRepo := repository.NewFakeUserRepository()

		propertyService := NewPropertyService(fakePropertyRepo)
		userService := NewUserService(fakeUserRepo)
		dateRangeFactory := &domain.DefaultDateRangeFactory{}

		bookingService := NewBookingService(fakeBookingRepo, propertyService, userService, dateRangeFactory)

		dto := CreateBookingDTO{
			PropertyID: "invalid-property-id",
			GuestID:    "1",
			StartDate:  parseDate("2024-12-20"),
			EndDate:    parseDate("2024-12-25"),
			GuestCount: 2,
		}

		_, err := bookingService.CreateBooking(ctx, dto)
		if err == nil {
			t.Fatal("esperava erro, obteve nil")
		}
		if err.Error() != "Propriedade não encontrada." {
			t.Errorf("mensagem de erro incorreta: esperava 'Propriedade não encontrada.', obteve '%s'", err.Error())
		}
	})

	t.Run("deve lançar um erro quando o usuário não for encontrado", func(t *testing.T) {
		fakeBookingRepo := repository.NewFakeBookingRepository()
		fakePropertyRepo := repository.NewFakePropertyRepository()
		fakeUserRepo := repository.NewFakeUserRepository()

		propertyService := NewPropertyService(fakePropertyRepo)
		userService := NewUserService(fakeUserRepo)
		dateRangeFactory := &domain.DefaultDateRangeFactory{}

		bookingService := NewBookingService(fakeBookingRepo, propertyService, userService, dateRangeFactory)

		dto := CreateBookingDTO{
			PropertyID: "1",
			GuestID:    "invalid-user-id",
			StartDate:  parseDate("2024-12-20"),
			EndDate:    parseDate("2024-12-25"),
			GuestCount: 2,
		}

		_, err := bookingService.CreateBooking(ctx, dto)
		if err == nil {
			t.Fatal("esperava erro, obteve nil")
		}
		if err.Error() != "Usuário não encontrado." {
			t.Errorf("mensagem de erro incorreta: esperava 'Usuário não encontrado.', obteve '%s'", err.Error())
		}
	})

	t.Run("deve lançar um erro ao tentar criar reserva para um período já reservado", func(t *testing.T) {
		fakeBookingRepo := repository.NewFakeBookingRepository()
		fakePropertyRepo := repository.NewFakePropertyRepository()
		fakeUserRepo := repository.NewFakeUserRepository()

		propertyService := NewPropertyService(fakePropertyRepo)
		userService := NewUserService(fakeUserRepo)
		dateRangeFactory := &domain.DefaultDateRangeFactory{}

		bookingService := NewBookingService(fakeBookingRepo, propertyService, userService, dateRangeFactory)

		dto := CreateBookingDTO{
			PropertyID: "1",
			GuestID:    "1",
			StartDate:  parseDate("2024-12-20"),
			EndDate:    parseDate("2024-12-25"),
			GuestCount: 2,
		}

		_, err := bookingService.CreateBooking(ctx, dto)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = bookingService.CreateBooking(ctx, dto)
		if err == nil {
			t.Fatal("esperava erro ao duplicar reserva, obteve nil")
		}
		if !strings.Contains(err.Error(), "A propriedade não está disponível para o período selecionado.") {
			t.Errorf("esperava erro de disponibilidade, obteve %v", err)
		}
	})

	t.Run("deve cancelar uma reserva existente usando o repositório fake", func(t *testing.T) {
		fakeBookingRepo := repository.NewFakeBookingRepository()
		fakePropertyRepo := repository.NewFakePropertyRepository()
		fakeUserRepo := repository.NewFakeUserRepository()

		propertyService := NewPropertyService(fakePropertyRepo)
		userService := NewUserService(fakeUserRepo)
		dateRangeFactory := &domain.DefaultDateRangeFactory{}

		bookingService := NewBookingService(fakeBookingRepo, propertyService, userService, dateRangeFactory)

		dto := CreateBookingDTO{
			PropertyID: "1",
			GuestID:    "1",
			StartDate:  parseDate("2024-12-20"),
			EndDate:    parseDate("2024-12-25"),
			GuestCount: 2,
		}

		booking, err := bookingService.CreateBooking(ctx, dto)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		err = bookingService.CancelBooking(ctx, booking.ID())
		if err != nil {
			t.Fatalf("erro ao cancelar reserva: %v", err)
		}

		canceledBooking, err := fakeBookingRepo.FindByID(ctx, booking.ID())
		if err != nil {
			t.Fatalf("erro ao buscar reserva: %v", err)
		}
		if canceledBooking.Status() != domain.BookingStatusCancelled {
			t.Errorf("esperava status CANCELLED, obteve %s", canceledBooking.Status())
		}
	})

	t.Run("deve lançar um erro ao tentar cancelar uma reserva inexistente", func(t *testing.T) {
		fakeBookingRepo := repository.NewFakeBookingRepository()
		fakePropertyRepo := repository.NewFakePropertyRepository()
		fakeUserRepo := repository.NewFakeUserRepository()

		propertyService := NewPropertyService(fakePropertyRepo)
		userService := NewUserService(fakeUserRepo)
		dateRangeFactory := &domain.DefaultDateRangeFactory{}

		bookingService := NewBookingService(fakeBookingRepo, propertyService, userService, dateRangeFactory)

		err := bookingService.CancelBooking(ctx, "invalid-id")
		if err == nil {
			t.Fatal("esperava erro, obteve nil")
		}
		if err.Error() != "Reserva não encontrada." {
			t.Errorf("mensagem de erro incorreta: esperava 'Reserva não encontrada.', obteve '%s'", err.Error())
		}
	})
}
