package repository

import (
	"context"
	"sync"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
)

type FakePropertyRepository struct {
	mu         sync.RWMutex
	properties map[string]*domain.Property
}

func NewFakePropertyRepository() *FakePropertyRepository {
	repo := &FakePropertyRepository{
		properties: make(map[string]*domain.Property),
	}
	p1, _ := domain.NewProperty("1", "Apartamento", "Apartamento moderno", 4, 100)
	p2, _ := domain.NewProperty("2", "Casa da Praia", "Casa com vista para o mar", 6, 200)
	repo.properties["1"] = p1
	repo.properties["2"] = p2
	return repo
}

func (r *FakePropertyRepository) Save(ctx context.Context, property *domain.Property) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.properties[property.ID()] = property
	return nil
}

func (r *FakePropertyRepository) FindByID(ctx context.Context, id string) (*domain.Property, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	property, exists := r.properties[id]
	if !exists {
		return nil, nil
	}
	return property, nil
}
