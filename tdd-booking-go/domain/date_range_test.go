package domain

import (
	"testing"
	"time"
)

func parseDate(value string) time.Time {
	t, _ := time.Parse("2006-01-02", value)
	return t
}

func TestDateRange(t *testing.T) {
	t.Run("deve lançar um erro se a data de término for antes da data de início", func(t *testing.T) {
		startDate := parseDate("2024-12-25")
		endDate := parseDate("2024-12-20")

		_, err := NewDateRange(startDate, endDate)
		if err == nil {
			t.Fatal("esperava um erro, obteve nil")
		}
		if err.Error() != "A data de término deve ser posterior à data de início." {
			t.Errorf("mensagem de erro incorreta: esperava 'A data de término deve ser posterior à data de início.', obteve '%s'", err.Error())
		}
	})

	t.Run("deve criar uma instância de DateRange com a data de início e data de término, e verificar o retorno", func(t *testing.T) {
		startDate := parseDate("2024-12-20")
		endDate := parseDate("2024-12-25")

		dateRange, err := NewDateRange(startDate, endDate)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if !dateRange.StartDate().Equal(startDate) {
			t.Errorf("esperava data de início %v, obteve %v", startDate, dateRange.StartDate())
		}
		if !dateRange.EndDate().Equal(endDate) {
			t.Errorf("esperava data de término %v, obteve %v", endDate, dateRange.EndDate())
		}
	})

	t.Run("deve calcular o total de noites corretamente", func(t *testing.T) {
		startDate := parseDate("2024-12-20")
		endDate := parseDate("2024-12-25")
		dateRange, err := NewDateRange(startDate, endDate)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if dateRange.TotalNights() != 5 {
			t.Errorf("esperava 5 noites, obteve %d", dateRange.TotalNights())
		}

		startDate1 := parseDate("2024-12-10")
		endDate1 := parseDate("2024-12-25")
		dateRange1, err := NewDateRange(startDate1, endDate1)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if dateRange1.TotalNights() != 15 {
			t.Errorf("esperava 15 noites, obteve %d", dateRange1.TotalNights())
		}
	})

	t.Run("deve verificar se dois intervalos de datas se sobrepõem", func(t *testing.T) {
		dateRange1, err := NewDateRange(parseDate("2024-12-20"), parseDate("2024-12-25"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		dateRange2, err := NewDateRange(parseDate("2024-12-22"), parseDate("2024-12-27"))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if !dateRange1.Overlaps(dateRange2) {
			t.Error("esperava que as datas se sobrepusessem")
		}
	})

	t.Run("deve lançar erro se a data de início e término forem iguais", func(t *testing.T) {
		date := parseDate("2024-12-20")
		_, err := NewDateRange(date, date)
		if err == nil {
			t.Fatal("esperava um erro, obteve nil")
		}
		if err.Error() != "A data de início e término não podem ser iguais." {
			t.Errorf("mensagem de erro incorreta: esperava 'A data de início e término não podem ser iguais.', obteve '%s'", err.Error())
		}
	})
}
