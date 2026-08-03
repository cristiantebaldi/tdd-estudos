package application

import (
	"context"
	"testing"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/repository"
)

func TestPropertyService(t *testing.T) {
	ctx := context.Background()

	t.Run("deve retornar nil quando um ID inválido for passado", func(t *testing.T) {
		fakeRepo := repository.NewFakePropertyRepository()
		service := NewPropertyService(fakeRepo)

		property, err := service.FindPropertyByID(ctx, "999")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if property != nil {
			t.Errorf("esperava nil, obteve %v", property)
		}
	})

	t.Run("deve retornar uma propriedade quando um ID válido for fornecido", func(t *testing.T) {
		fakeRepo := repository.NewFakePropertyRepository()
		service := NewPropertyService(fakeRepo)

		property, err := service.FindPropertyByID(ctx, "1")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if property == nil {
			t.Fatal("esperava propriedade, obteve nil")
		}
		if property.ID() != "1" {
			t.Errorf("esperava ID '1', obteve %s", property.ID())
		}
		if property.Name() != "Apartamento" {
			t.Errorf("esperava Name 'Apartamento', obteve %s", property.Name())
		}
	})

	t.Run("deve salvar uma nova propriedade com sucesso usando repositório fake e buscando novamente", func(t *testing.T) {
		fakeRepo := repository.NewFakePropertyRepository()
		service := NewPropertyService(fakeRepo)

		newProperty, err := domain.NewProperty("3", "Test Property", "Test Description", 8, 300)
		if err != nil {
			t.Fatalf("erro inesperado ao criar propriedade: %v", err)
		}

		err = fakeRepo.Save(ctx, newProperty)
		if err != nil {
			t.Fatalf("erro inesperado ao salvar propriedade: %v", err)
		}

		property, err := service.FindPropertyByID(ctx, "3")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if property == nil {
			t.Fatal("esperava propriedade, obteve nil")
		}
		if property.ID() != "3" {
			t.Errorf("esperava ID '3', obteve %s", property.ID())
		}
		if property.Name() != "Test Property" {
			t.Errorf("esperava Name 'Test Property', obteve %s", property.Name())
		}
	})
}
