package domain

import (
	"errors"
	"math"
	"time"
)

type DateRange struct {
	startDate time.Time
	endDate   time.Time
}

func NewDateRange(startDate, endDate time.Time) (*DateRange, error) {
	if startDate.Equal(endDate) {
		return nil, errors.New("A data de início e término não podem ser iguais.")
	}
	if endDate.Before(startDate) {
		return nil, errors.New("A data de término deve ser posterior à data de início.")
	}
	return &DateRange{
		startDate: startDate,
		endDate:   endDate,
	}, nil
}

func (d *DateRange) StartDate() time.Time {
	return d.startDate
}

func (d *DateRange) EndDate() time.Time {
	return d.endDate
}

func (d *DateRange) TotalNights() int {
	diff := d.endDate.Sub(d.startDate)
	return int(math.Ceil(diff.Hours() / 24.0))
}

func (d *DateRange) Overlaps(other *DateRange) bool {
	return d.startDate.Before(other.EndDate()) && other.StartDate().Before(d.endDate)
}

type DateRangeFactory interface {
	Create(startDate, endDate time.Time) (*DateRange, error)
}

type DefaultDateRangeFactory struct{}

func (f *DefaultDateRangeFactory) Create(startDate, endDate time.Time) (*DateRange, error) {
	return NewDateRange(startDate, endDate)
}
