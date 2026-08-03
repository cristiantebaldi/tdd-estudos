package domain

import (
	"testing"
)

func TestProperty(t *testing.T) {
	t.Run("deve criar uma instância de Property com todos os atributos", func(t *testing.T) {
		property, err := NewProperty("1", "Casa na praia", "Uma bela casa na praia", 4, 200)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if property.ID() != "1" {
			t.Errorf("esperava ID '1', obteve %s", property.ID())
		}
		if property.Name() != "Casa na praia" {
			t.Errorf("esperava Name 'Casa na praia', obteve %s", property.Name())
		}
		if property.Description() != "Uma bela casa na praia" {
			t.Errorf("esperava Description 'Uma bela casa na praia', obteve %s", property.Description())
		}
		if property.MaxGuests() != 4 {
			t.Errorf("esperava MaxGuests 4, obteve %d", property.MaxGuests())
		}
		if property.BasePricePerNight() != 200 {
			t.Errorf("esperava BasePricePerNight 200, obteve %f", property.BasePricePerNight())
		}
	})

	t.Run("deve lançar um erro se o nome for vazio", func(t *testing.T) {
		_, err := NewProperty("1", "", "Descrição", 4, 200)
		if err == nil {
			t.Fatal("esperava um erro, obteve nil")
		}
		if err.Error() != "O nome é obrigatório" {
			t.Errorf("mensagem de erro incorreta: esperava 'O nome é obrigatório', obteve '%s'", err.Error())
		}
	})

	t.Run("deve lançar um erro se o número máximo de hóspedes for zero ou negativo", func(t *testing.T) {
		_, err := NewProperty("1", "Casa", "Descrição", 0, 200)
		if err == nil {
			t.Fatal("esperava um erro, obteve nil")
		}
		if err.Error() != "O número máximo de hóspedes deve ser maior que zero" {
			t.Errorf("mensagem de erro incorreta: esperava 'O número máximo de hóspedes deve ser maior que zero', obteve '%s'", err.Error())
		}
	})

	t.Run("deve validar o número máximo de hóspedes", func(t *testing.T) {
		property, err := NewProperty("1", "Casa de Campo", "Descrição", 5, 150)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		err = property.ValidateGuestCount(6)
		if err == nil {
			t.Fatal("esperava erro de excesso de hóspedes, obteve nil")
		}
		expectedErr := "Número máximo de hóspedes excedido. Máximo permitido: 5."
		if err.Error() != expectedErr {
			t.Errorf("mensagem de erro incorreta: esperava '%s', obteve '%s'", expectedErr, err.Error())
		}
	})

	t.Run("não deve aplicar desconto para estadias menores que 7 noites", func(t *testing.T) {
		property, err := NewProperty("1", "Apartamento", "Descrição", 2, 100)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-10"), parseDate("2024-12-16"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		totalPrice := property.CalculateTotalPrice(dateRange)
		if totalPrice != 600 {
			t.Errorf("esperava preço total 600, obteve %f", totalPrice)
		}
	})

	t.Run("deve aplicar desconto para estadias de 7 ou mais noites", func(t *testing.T) {
		property, err := NewProperty("1", "Apartamento", "Descrição", 2, 100)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-10"), parseDate("2024-12-17"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		totalPrice := property.CalculateTotalPrice(dateRange)
		if totalPrice != 630 {
			t.Errorf("esperava preço total 630, obteve %f", totalPrice)
		}
	})

	t.Run("deve verificar disponibilidade da propriedade", func(t *testing.T) {
		property, err := NewProperty("1", "Apartamento", "Descrição", 4, 200)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		user, err := NewUser("1", "Maria Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange2, err := NewDateRange(parseDate("2024-12-22"), parseDate("2024-12-27"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		_, err = NewBooking("1", property, user, dateRange, 2)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if property.IsAvailable(dateRange) {
			t.Error("esperava que a propriedade não estivesse disponível no período dateRange")
		}
		if property.IsAvailable(dateRange2) {
			t.Error("esperava que a propriedade não estivesse disponível no período dateRange2 (sobreposição)")
		}
	})
}
