package domain

import "testing"

func TestRefundRuleFactory(t *testing.T) {
	t.Run("deve retornar FullRefund quando a reserva for cancelada com mais de 7 dias de antecedência", func(t *testing.T) {
		rule := GetRefundRule(8)
		_, ok := rule.(FullRefund)
		if !ok {
			t.Fatalf("esperava FullRefund, obteve %T", rule)
		}
		if rule.CalculateRefund(100) != 0 {
			t.Errorf("esperava reembolso 0, obteve %f", rule.CalculateRefund(100))
		}
	})

	t.Run("deve retornar PartialRefund quando a reserva for cancelada entre 1 e 7 dias de antecedência", func(t *testing.T) {
		rule := GetRefundRule(3)
		_, ok := rule.(PartialRefund)
		if !ok {
			t.Fatalf("esperava PartialRefund, obteve %T", rule)
		}
		if rule.CalculateRefund(100) != 50 {
			t.Errorf("esperava reembolso 50, obteve %f", rule.CalculateRefund(100))
		}
	})

	t.Run("deve retornar NoRefund quando a reserva for cancelada com menos de 1 dia de antecedência", func(t *testing.T) {
		rule := GetRefundRule(0)
		_, ok := rule.(NoRefund)
		if !ok {
			t.Fatalf("esperava NoRefund, obteve %T", rule)
		}
		if rule.CalculateRefund(100) != 100 {
			t.Errorf("esperava reembolso 100, obteve %f", rule.CalculateRefund(100))
		}
	})
}
