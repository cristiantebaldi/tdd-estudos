package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/cristiantebaldi/tdd-booking-go/application"
)

type BookingController struct {
	bookingService *application.BookingService
}

func NewBookingController(bookingService *application.BookingService) *BookingController {
	return &BookingController{
		bookingService: bookingService,
	}
}

type CreateBookingRequest struct {
	PropertyID string `json:"propertyId"`
	GuestID    string `json:"guestId"`
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate"`
	GuestCount int    `json:"guestCount"`
}

type BookingResponse struct {
	ID         string    `json:"id"`
	PropertyID string    `json:"propertyId"`
	GuestID    string    `json:"guestId"`
	StartDate  time.Time `json:"startDate"`
	EndDate    time.Time `json:"endDate"`
	GuestCount int       `json:"guestCount"`
	TotalPrice float64   `json:"totalPrice"`
	Status     string    `json:"status"`
}

type CreateBookingResponse struct {
	Message string          `json:"message"`
	Booking BookingResponse `json:"booking"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func (c *BookingController) CreateBooking(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req CreateBookingRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "JSON inválido"})
		return
	}

	startDate, err := parseFlexibleDate(req.StartDate)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "Data de início ou fim inválida."})
		return
	}

	endDate, err := parseFlexibleDate(req.EndDate)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "Data de início ou fim inválida."})
		return
	}

	if req.GuestCount < 1 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "O número de hóspedes deve ser maior que zero."})
		return
	}

	dto := application.CreateBookingDTO{
		PropertyID: req.PropertyID,
		GuestID:    req.GuestID,
		StartDate:  startDate,
		EndDate:    endDate,
		GuestCount: req.GuestCount,
	}

	booking, err := c.bookingService.CreateBooking(r.Context(), dto)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
		return
	}

	res := CreateBookingResponse{
		Message: "Booking created successfully",
		Booking: BookingResponse{
			ID:         booking.ID(),
			PropertyID: booking.Property().ID(),
			GuestID:    booking.Guest().ID(),
			StartDate:  booking.DateRange().StartDate(),
			EndDate:    booking.DateRange().EndDate(),
			GuestCount: booking.GuestCount(),
			TotalPrice: booking.TotalPrice(),
			Status:     string(booking.Status()),
		},
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func (c *BookingController) CancelBooking(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	bookingID := r.PathValue("id")

	err := c.bookingService.CancelBooking(r.Context(), bookingID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "Reserva não encontrada."})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Reserva cancelada com sucesso."})
}

func parseFlexibleDate(val string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02", val); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02T15:04:05.000Z", val); err == nil {
		return t, nil
	}
	return time.Time{}, errors.New("invalid date format")
}
