package web

import (
	"encoding/json"
	"net/http"

	"github.com/cristiantebaldi/tdd-booking-go/application"
)

type CreatePropertyRequest struct {
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	MaxGuests         int     `json:"maxGuests"`
	BasePricePerNight float64 `json:"basePricePerNight"`
}

type PropertyResponse struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	MaxGuests         int     `json:"maxGuests"`
	BasePricePerNight float64 `json:"basePricePerNight"`
}

type CreatePropertyResponse struct {
	Message  string           `json:"message"`
	Property PropertyResponse `json:"property"`
}

type PropertyController struct {
	propertyService *application.PropertyService
}

func NewPropertyController(propertyService *application.PropertyService) *PropertyController {
	return &PropertyController{propertyService: propertyService}
}

func (c *PropertyController) CreateProperty(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CreatePropertyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "JSON inválido"})
		return
	}

	property, err := c.propertyService.CreateProperty(r.Context(), req.Name, req.Description, req.MaxGuests, req.BasePricePerNight)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(CreatePropertyResponse{
		Message: "Propriedade criada com sucesso.",
		Property: PropertyResponse{
			ID:                property.ID(),
			Name:              property.Name(),
			Description:       property.Description(),
			MaxGuests:         property.MaxGuests(),
			BasePricePerNight: property.BasePricePerNight(),
		},
	})
}
