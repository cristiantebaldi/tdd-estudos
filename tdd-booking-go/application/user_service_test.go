package application

import (
	"context"
	"testing"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/repository"
)

func TestUserService(t *testing.T) {
	ctx := context.Background()

	t.Run("deve retornar nil quando um ID inválido for passado", func(t *testing.T) {
		fakeRepo := repository.NewFakeUserRepository()
		service := NewUserService(fakeRepo)

		user, err := service.FindUserByID(ctx, "999")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if user != nil {
			t.Errorf("esperava nil, obteve %v", user)
		}
	})

	t.Run("deve retornar um usuário quando um ID válido for fornecido", func(t *testing.T) {
		fakeRepo := repository.NewFakeUserRepository()
		service := NewUserService(fakeRepo)

		user, err := service.FindUserByID(ctx, "1")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if user == nil {
			t.Fatal("esperava usuário, obteve nil")
		}
		if user.ID() != "1" {
			t.Errorf("esperava ID '1', obteve %s", user.ID())
		}
		if user.Name() != "John Doe" {
			t.Errorf("esperava Name 'John Doe', obteve %s", user.Name())
		}
	})

	t.Run("deve salvar um novo usuário com sucesso usando repositório fake e buscando novamente", func(t *testing.T) {
		fakeRepo := repository.NewFakeUserRepository()
		service := NewUserService(fakeRepo)

		newUser, err := domain.NewUser("3", "Test User")
		if err != nil {
			t.Fatalf("erro inesperado ao criar usuário: %v", err)
		}

		err = fakeRepo.Save(ctx, newUser)
		if err != nil {
			t.Fatalf("erro inesperado ao salvar usuário: %v", err)
		}

		user, err := service.FindUserByID(ctx, "3")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if user == nil {
			t.Fatal("esperava usuário, obteve nil")
		}
		if user.ID() != "3" {
			t.Errorf("esperava ID '3', obteve %s", user.ID())
		}
		if user.Name() != "Test User" {
			t.Errorf("esperava Name 'Test User', obteve %s", user.Name())
		}
	})
}
