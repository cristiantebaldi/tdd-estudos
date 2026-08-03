package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cristiantebaldi/tdd-booking-go/application"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/repository"
)

func TestPropertyControllerE2E(t *testing.T) {
	fakePropertyRepo := repository.NewFakePropertyRepository()
	propertyService := application.NewPropertyService(fakePropertyRepo)
	controller := NewPropertyController(propertyService)

	mux := http.NewServeMux()
	mux.HandleFunc("/properties", controller.CreateProperty)

	t.Run("deve criar uma propriedade com sucesso", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"name":              "Casa Legal",
			"description":       "Uma casa muito legal.",
			"maxGuests":         4,
			"basePricePerNight": 120.0,
		})
		req := httptest.NewRequest(http.MethodPost, "/properties", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()

		mux.ServeHTTP(res, req)

		if res.Code != http.StatusCreated {
			t.Fatalf("esperava status 201, obteve %d", res.Code)
		}

		var response CreatePropertyResponse
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("erro ao decodificar response: %v", err)
		}

		if response.Property.Name != "Casa Legal" {
			t.Errorf("esperava nome 'Casa Legal', obteve %s", response.Property.Name)
		}
	})

	t.Run("deve retornar erro 400 quando nome estiver vazio", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"name":              "",
			"description":       "Uma casa muito legal.",
			"maxGuests":         4,
			"basePricePerNight": 120.0,
		})
		req := httptest.NewRequest(http.MethodPost, "/properties", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()

		mux.ServeHTTP(res, req)

		if res.Code != http.StatusBadRequest {
			t.Fatalf("esperava status 400, obteve %d", res.Code)
		}

		var response map[string]string
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("erro ao decodificar response: %v", err)
		}

		if response["message"] != "O nome da propriedade é obrigatório." {
			t.Errorf("esperava mensagem de erro, obteve %s", response["message"])
		}
	})

	t.Run("deve retornar erro 400 quando maxGuests for zero", func(t *testing.T) {
		body, _ := json.Marshal(map[string]interface{}{
			"name":              "Casa Legal",
			"description":       "Uma casa muito legal.",
			"maxGuests":         0,
			"basePricePerNight": 120.0,
		})
		req := httptest.NewRequest(http.MethodPost, "/properties", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()

		mux.ServeHTTP(res, req)

		if res.Code != http.StatusBadRequest {
			t.Fatalf("esperava status 400, obteve %d", res.Code)
		}

		var response map[string]string
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("erro ao decodificar response: %v", err)
		}

		if response["message"] != "A capacidade máxima deve ser maior que zero." {
			t.Errorf("esperava mensagem de erro, obteve %s", response["message"])
		}
	})

	t.Run("deve retornar erro 400 quando basePricePerNight for zero", func(t *testing.T) {
		body, _ := json.Marshal(map[string]interface{}{
			"name":              "Casa Legal",
			"description":       "Uma casa muito legal.",
			"maxGuests":         4,
			"basePricePerNight": 0.0,
		})
		req := httptest.NewRequest(http.MethodPost, "/properties", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()

		mux.ServeHTTP(res, req)

		if res.Code != http.StatusBadRequest {
			t.Fatalf("esperava status 400, obteve %d", res.Code)
		}

		var response map[string]string
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("erro ao decodificar response: %v", err)
		}

		if response["message"] != "O preço base por noite é obrigatório." {
			t.Errorf("esperava mensagem de erro, obteve %s", response["message"])
		}
	})
}
