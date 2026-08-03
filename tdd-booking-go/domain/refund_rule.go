package domain

type RefundRule interface {
	CalculateRefund(totalPrice float64) float64
}

type FullRefund struct{}

func (f FullRefund) CalculateRefund(totalPrice float64) float64 {
	return 0
}

type PartialRefund struct{}

func (p PartialRefund) CalculateRefund(totalPrice float64) float64 {
	return totalPrice * 0.5
}

type NoRefund struct{}

func (n NoRefund) CalculateRefund(totalPrice float64) float64 {
	return totalPrice
}

func GetRefundRule(daysUntilCheckIn int) RefundRule {
	if daysUntilCheckIn > 7 {
		return FullRefund{}
	} else if daysUntilCheckIn >= 1 {
		return PartialRefund{}
	}
	return NoRefund{}
}
