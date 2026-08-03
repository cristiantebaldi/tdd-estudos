package domain

import (
	"testing"
)

func TestBooking(t *testing.T) {
	t.Run("deve criar uma instância de Booking com todos os atributos", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 100)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		booking, err := NewBooking("1", property, user, dateRange, 2)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if booking.ID() != "1" {
			t.Errorf("esperava ID '1', obteve %s", booking.ID())
		}
		if booking.Property() != property {
			t.Errorf("esperava Property %v, obteve %v", property, booking.Property())
		}
		if booking.Guest() != user {
			t.Errorf("esperava Guest %v, obteve %v", user, booking.Guest())
		}
		if booking.DateRange() != dateRange {
			t.Errorf("esperava DateRange %v, obteve %v", dateRange, booking.DateRange())
		}
		if booking.GuestCount() != 2 {
			t.Errorf("esperava GuestCount 2, obteve %d", booking.GuestCount())
		}
	})

	t.Run("deve lançar um erro se o número de hópedes for zero ou negativo", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 5, 150)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "José Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("1", property, user, dateRange, 0)
		if err == nil {
			t.Fatal("esperava erro, obteve nil")
		}
		if err.Error() != "O número de hópedes deve ser maior que zero." {
			t.Errorf("mensagem de erro incorreta: esperava 'O número de hópedes deve ser maior que zero.', obteve '%s'", err.Error())
		}
	})

	t.Run("deve lançar um erro ao tentar reservar com número de hóspedes acima do máximo permitido", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 150)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "José Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("1", property, user, dateRange, 5)
		if err == nil {
			t.Fatal("esperava erro, obteve nil")
		}
		expectedErr := "Número máximo de hóspedes excedido. Máximo permitido: 4."
		if err.Error() != expectedErr {
			t.Errorf("mensagem de erro incorreta: esperava '%s', obteve '%s'", expectedErr, err.Error())
		}
	})

	t.Run("deve calcular o preço total com desconto", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 300)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "José Santos")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-01"), parseDate("2024-12-10"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		booking, err := NewBooking("1", property, user, dateRange, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		expectedPrice := 300.0 * 9.0 * 0.9
		if booking.TotalPrice() != expectedPrice {
			t.Errorf("esperava TotalPrice %f, obteve %f", expectedPrice, booking.TotalPrice())
		}
	})

	t.Run("não deve realizar o agendamento, quando uma propriedade não estiver disponível", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 300)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "José Santos")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-01"), parseDate("2024-12-10"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("1", property, user, dateRange, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange2, err := NewDateRange(parseDate("2024-12-02"), parseDate("2024-12-09"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("2", property, user, dateRange2, 4)
		if err == nil {
			t.Fatal("esperava erro de disponibilidade, obteve nil")
		}
		if err.Error() != "A propriedade não está disponível para o período selecionado." {
			t.Errorf("mensagem de erro incorreta: esperava 'A propriedade não está disponível para o período selecionado.', obteve '%s'", err.Error())
		}
	})

	t.Run("deve fazer o armazenamento da reserva", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 100)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("1", property, user, dateRange, 2)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user2, err := NewUser("2", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange2, err := NewDateRange(parseDate("2024-12-30"), parseDate("2024-12-31"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("2", property, user2, dateRange2, 2)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if len(property.Bookings()) != 2 {
			t.Errorf("esperava 2 reservas, obteve %d", len(property.Bookings()))
		}
	})

	t.Run("deve cancelar uma reserva sem reembolso quando faltam menos de 1 dia para o check-in", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 300)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-22"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		booking, err := NewBooking("1", property, user, dateRange, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		currentDate := parseDate("2024-12-20")
		err = booking.Cancel(currentDate)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if booking.Status() != BookingStatusCancelled {
			t.Errorf("esperava status CANCELLED, obteve %s", booking.Status())
		}
		if booking.TotalPrice() != 600 {
			t.Errorf("esperava preço total 600, obteve %f", booking.TotalPrice())
		}
	})

	t.Run("deve cancelar uma reserva com reembolso total quando a data for superior a 7 dias antes do check-in", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 300)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		booking, err := NewBooking("1", property, user, dateRange, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		currentDate := parseDate("2024-12-10")
		err = booking.Cancel(currentDate)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if booking.Status() != BookingStatusCancelled {
			t.Errorf("esperava status CANCELLED, obteve %s", booking.Status())
		}
		if booking.TotalPrice() != 0 {
			t.Errorf("esperava preço total 0 (reembolso total), obteve %f", booking.TotalPrice())
		}
	})

	t.Run("deve cancelar uma reserva com reembolso parcial quando a data estiver entre 1 e 7 dias antes do check-in", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 300)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		booking, err := NewBooking("1", property, user, dateRange, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		currentDate := parseDate("2024-12-14")
		err = booking.Cancel(currentDate)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if booking.Status() != BookingStatusCancelled {
			t.Errorf("esperava status CANCELLED, obteve %s", booking.Status())
		}
		expectedPrice := 300.0 * 5.0 * 0.5
		if booking.TotalPrice() != expectedPrice {
			t.Errorf("esperava preço total %f, obteve %f", expectedPrice, booking.TotalPrice())
		}
	})

	t.Run("não deve permitir cancelar a mesma reserva mais que uma vez", func(t *testing.T) {
		property, err := NewProperty("1", "Casa", "Descrição", 4, 100)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		booking, err := NewBooking("1", property, user, dateRange, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		currentDate := parseDate("2024-12-10")
		err = booking.Cancel(currentDate)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		err = booking.Cancel(currentDate)
		if err == nil {
			t.Fatal("esperava erro ao cancelar novamente, obteve nil")
		}
		if err.Error() != "A reserva já está cancelada." {
			t.Errorf("mensagem de erro incorreta: esperava 'A reserva já está cancelada.', obteve '%s'", err.Error())
		}
	})
}
