package repository

import (
	"context"
	"testing"
	"time"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/persistence"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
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

	return db
}

func TestGORMUserRepository(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGORMUserRepository(db)
	ctx := context.Background()

	t.Run("deve salvar um usuário com sucesso", func(t *testing.T) {
		user, err := domain.NewUser("1", "John Doe")
		if err != nil {
			t.Fatalf("erro ao criar usuario: %v", err)
		}

		err = repo.Save(ctx, user)
		if err != nil {
			t.Fatalf("erro ao salvar usuario: %v", err)
		}

		var entity persistence.UserEntity
		err = db.First(&entity, "id = ?", "1").Error
		if err != nil {
			t.Fatalf("usuario nao encontrado no banco: %v", err)
		}
		if entity.Name != "John Doe" {
			t.Errorf("nome incorreto: esperado John Doe, obteve %s", entity.Name)
		}
	})

	t.Run("deve retornar um usuário quando um ID válido for fornecido", func(t *testing.T) {
		user, err := repo.FindByID(ctx, "1")
		if err != nil {
			t.Fatalf("erro ao buscar usuario: %v", err)
		}
		if user == nil {
			t.Fatal("esperava usuario, obteve nil")
		}
		if user.ID() != "1" || user.Name() != "John Doe" {
			t.Errorf("dados incorretos: %v", user)
		}
	})

	t.Run("deve retornar nil ao buscar um usuário inexistente", func(t *testing.T) {
		user, err := repo.FindByID(ctx, "999")
		if err != nil {
			t.Fatalf("erro ao buscar usuario: %v", err)
		}
		if user != nil {
			t.Errorf("esperava nil, obteve %v", user)
		}
	})
}

func TestGORMPropertyRepository(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGORMPropertyRepository(db)
	ctx := context.Background()

	t.Run("deve salvar e carregar uma propriedade com sucesso", func(t *testing.T) {
		property, err := domain.NewProperty("1", "Beach House", "Beautiful beachfront house", 6, 250.0)
		if err != nil {
			t.Fatalf("erro ao criar propriedade: %v", err)
		}

		err = repo.Save(ctx, property)
		if err != nil {
			t.Fatalf("erro ao salvar propriedade: %v", err)
		}

		loaded, err := repo.FindByID(ctx, "1")
		if err != nil {
			t.Fatalf("erro ao carregar propriedade: %v", err)
		}
		if loaded == nil {
			t.Fatal("esperava propriedade, obteve nil")
		}
		if loaded.ID() != "1" || loaded.Name() != "Beach House" || loaded.MaxGuests() != 6 {
			t.Errorf("propriedade carregada incorreta: %+v", loaded)
		}
	})
}

func TestGORMBookingRepository(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewGORMUserRepository(db)
	propRepo := NewGORMPropertyRepository(db)
	bookingRepo := NewGORMBookingRepository(db)
	ctx := context.Background()

	t.Run("deve salvar e buscar uma reserva com sucesso", func(t *testing.T) {
		user, _ := domain.NewUser("user-1", "Alice")
		_ = userRepo.Save(ctx, user)

		property, _ := domain.NewProperty("prop-1", "Cabin", "Cozy cabin", 4, 100.0)
		_ = propRepo.Save(ctx, property)

		dateRange, _ := domain.NewDateRange(
			time.Date(2024, 12, 20, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 12, 25, 0, 0, 0, 0, time.UTC),
		)

		booking, err := domain.NewBooking("booking-1", property, user, dateRange, 2)
		if err != nil {
			t.Fatalf("erro ao criar booking: %v", err)
		}

		err = bookingRepo.Save(ctx, booking)
		if err != nil {
			t.Fatalf("erro ao salvar booking: %v", err)
		}

		loaded, err := bookingRepo.FindByID(ctx, "booking-1")
		if err != nil {
			t.Fatalf("erro ao buscar booking: %v", err)
		}
		if loaded == nil {
			t.Fatal("esperava booking, obteve nil")
		}
		if loaded.ID() != "booking-1" {
			t.Errorf("ID incorreto: esperado booking-1, obteve %s", loaded.ID())
		}
		if loaded.Property().ID() != "prop-1" {
			t.Errorf("Property ID incorreto: esperado prop-1, obteve %s", loaded.Property().ID())
		}
		if loaded.Guest().ID() != "user-1" {
			t.Errorf("Guest ID incorreto: esperado user-1, obteve %s", loaded.Guest().ID())
		}
	})
}
