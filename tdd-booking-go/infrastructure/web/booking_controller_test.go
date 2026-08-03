package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cristiantebaldi/tdd-booking-go/application"
	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/persistence"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupControllerTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	err = db.AutoMigrate(
		&persistence.UserEntity{},
		&persistence.PropertyEntity{},
		&persistence.BookingEntity{},
	)
	if err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	err = db.Create(&persistence.PropertyEntity{
		ID:                "1",
		Name:              "Propriedade de Teste",
		Description:       "Um great local",
		MaxGuests:         5,
		BasePricePerNight: 100.0,
	}).Error
	if err != nil {
		t.Fatalf("failed to seed property: %v", err)
	}

	err = db.Create(&persistence.UserEntity{
		ID:   "1",
		Name: "Usuário de Teste",
	}).Error
	if err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}

	return db
}

func TestBookingControllerE2E(t *testing.T) {
	db := setupControllerTestDB(t)

	bookingRepo := repository.NewGORMBookingRepository(db)
	propertyRepo := repository.NewGORMPropertyRepository(db)
	userRepo := repository.NewGORMUserRepository(db)

	propertyService := application.NewPropertyService(propertyRepo)
	userService := application.NewUserService(userRepo)
	dateRangeFactory := &domain.DefaultDateRangeFactory{}

	bookingService := application.NewBookingService(bookingRepo, propertyService, userService, dateRangeFactory)
	controller := NewBookingController(bookingService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /bookings", controller.CreateBooking)
	mux.HandleFunc("POST /bookings/{id}/cancel", controller.CancelBooking)

	server := httptest.NewServer(mux)
	defer server.Close()

	t.Run("deve criar uma reserva com sucesso", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"propertyId": "1",
			"guestId":    "1",
			"startDate":  "2024-12-20",
			"endDate":    "2024-12-25",
			"guestCount": 2,
		})

		resp, err := http.Post(server.URL+"/bookings", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("esperava status 201, obteve %d", resp.StatusCode)
		}

		var res CreateBookingResponse
		err = json.NewDecoder(resp.Body).Decode(&res)
		if err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if res.Message != "Booking created successfully" {
			t.Errorf("esperava mensagem 'Booking created successfully', obteve '%s'", res.Message)
		}
		if res.Booking.ID == "" {
			t.Error("esperava ID da reserva preenchido")
		}
		if res.Booking.TotalPrice != 500.0 {
			t.Errorf("esperava preço total 500.0, obteve %f", res.Booking.TotalPrice)
		}
	})

	t.Run("deve retornar 400 ao tentar criar uma reserva com data de início inválida", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"propertyId": "1",
			"guestId":    "1",
			"startDate":  "invalid-date",
			"endDate":    "2024-12-25",
			"guestCount": 2,
		})

		resp, err := http.Post(server.URL+"/bookings", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava status 400, obteve %d", resp.StatusCode)
		}

		var res ErrorResponse
		json.NewDecoder(resp.Body).Decode(&res)
		if res.Message != "Data de início ou fim inválida." {
			t.Errorf("esperava 'Data de início ou fim inválida.', obteve '%s'", res.Message)
		}
	})

	t.Run("deve retornar 400 ao tentar criar uma reserva com data de fim inválida", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"propertyId": "1",
			"guestId":    "1",
			"startDate":  "2024-12-25",
			"endDate":    "invalid-date",
			"guestCount": 2,
		})

		resp, err := http.Post(server.URL+"/bookings", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava status 400, obteve %d", resp.StatusCode)
		}

		var res ErrorResponse
		json.NewDecoder(resp.Body).Decode(&res)
		if res.Message != "Data de início ou fim inválida." {
			t.Errorf("esperava 'Data de início ou fim inválida.', obteve '%s'", res.Message)
		}
	})

	t.Run("deve retornar 400 ao tentar criar uma reserva com número de hóspedes inválido", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"propertyId": "1",
			"guestId":    "1",
			"startDate":  "2024-12-25",
			"endDate":    "2024-12-28",
			"guestCount": 0,
		})

		resp, err := http.Post(server.URL+"/bookings", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava status 400, obteve %d", resp.StatusCode)
		}

		var res ErrorResponse
		json.NewDecoder(resp.Body).Decode(&res)
		if res.Message != "O número de hóspedes deve ser maior que zero." {
			t.Errorf("esperava 'O número de hóspedes deve ser maior que zero.', obteve '%s'", res.Message)
		}
	})

	t.Run("deve retornar 400 ao tentar criar uma reserva com propertyId inválido", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"propertyId": "invalid-id",
			"guestId":    "1",
			"startDate":  "2024-12-25",
			"endDate":    "2024-12-28",
			"guestCount": 2,
		})

		resp, err := http.Post(server.URL+"/bookings", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava status 400, obteve %d", resp.StatusCode)
		}

		var res ErrorResponse
		json.NewDecoder(resp.Body).Decode(&res)
		if res.Message != "Propriedade não encontrada." {
			t.Errorf("esperava 'Propriedade não encontrada.', obteve '%s'", res.Message)
		}
	})

	t.Run("deve cancelar uma reserva", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"propertyId": "1",
			"guestId":    "1",
			"startDate":  "2024-12-01",
			"endDate":    "2024-12-05",
			"guestCount": 2,
		})

		resp, err := http.Post(server.URL+"/bookings", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("failed to send cancel request: %v", err)
		}

		defer resp.Body.Close()

		var res CreateBookingResponse
		json.NewDecoder(resp.Body).Decode(&res)
		bookingID := res.Booking.ID

		cancelResp, err := http.Post(server.URL+"/bookings/"+bookingID+"/cancel", "application/json", nil)
		if err != nil {
			t.Fatalf("failed to send cancel request: %v", err)
		}
		defer cancelResp.Body.Close()

		if cancelResp.StatusCode != http.StatusOK {
			t.Errorf("esperava status 200 ao cancelar, obteve %d", cancelResp.StatusCode)
		}

		var cancelRes map[string]string
		json.NewDecoder(cancelResp.Body).Decode(&cancelRes)
		if cancelRes["message"] != "Reserva cancelada com sucesso." {
			t.Errorf("esperava 'Reserva cancelada com sucesso.', obteve '%s'", cancelRes["message"])
		}
	})

	t.Run("deve retornar erro ao cancelar uma reserva inexistente", func(t *testing.T) {
		cancelResp, err := http.Post(server.URL+"/bookings/999/cancel", "application/json", nil)
		if err != nil {
			t.Fatalf("failed to send cancel request: %v", err)
		}
		defer cancelResp.Body.Close()

		if cancelResp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava status 400 ao cancelar reserva inexistente, obteve %d", cancelResp.StatusCode)
		}

		var cancelRes ErrorResponse
		json.NewDecoder(cancelResp.Body).Decode(&cancelRes)
		if cancelRes.Message != "Reserva não encontrada." {
			t.Errorf("esperava 'Reserva não encontrada.', obteve '%s'", cancelRes.Message)
		}
	})
}
