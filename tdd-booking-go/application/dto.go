package application

import "time"

type CreateBookingDTO struct {
	PropertyID string    `json:"propertyId"`
	GuestID    string    `json:"guestId"`
	StartDate  time.Time `json:"startDate"`
	EndDate    time.Time `json:"endDate"`
	GuestCount int       `json:"guestCount"`
}
