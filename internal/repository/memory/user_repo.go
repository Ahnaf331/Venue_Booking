// Package memory provides in-memory implementations of the repository interfaces.
// They are safe for concurrent use via sync.RWMutex and suitable for local
// development and testing.  Replace with a database-backed implementation for
// production by satisfying the same interface.
package memory

import (
	"context"
	"sync"

	"github.com/ahnaf/venue-booking/internal/domain"
)

type UserRepository struct {
	mu    sync.RWMutex
	store map[string]*domain.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{store: make(map[string]*domain.User)}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.store[user.ID()]; exists {
		return domain.ErrAlreadyExists
	}
	r.store[user.ID()] = user
	return nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.store[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.store {
		if u.Email() == email {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *UserRepository) List(ctx context.Context) ([]*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	users := make([]*domain.User, 0, len(r.store))
	for _, u := range r.store {
		users = append(users, u)
	}
	return users, nil
}
