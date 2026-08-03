package repository

import (
	"context"
	"sync"

	"github.com/cristiantebaldi/tdd-booking-go/domain"
)

type FakeUserRepository struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

func NewFakeUserRepository() *FakeUserRepository {
	repo := &FakeUserRepository{
		users: make(map[string]*domain.User),
	}
	u1, _ := domain.NewUser("1", "John Doe")
	u2, _ := domain.NewUser("2", "Jane Smith")
	repo.users["1"] = u1
	repo.users["2"] = u2
	return repo
}

func (r *FakeUserRepository) Save(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID()] = user
	return nil
}

func (r *FakeUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, exists := r.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}
