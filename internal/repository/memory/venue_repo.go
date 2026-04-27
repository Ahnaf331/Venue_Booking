package memory

import (
	"context"
	"sync"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/repository"
)

type VenueRepository struct {
	mu    sync.RWMutex
	store map[string]*domain.Venue
}

func NewVenueRepository() *VenueRepository {
	return &VenueRepository{store: make(map[string]*domain.Venue)}
}

func (r *VenueRepository) Create(ctx context.Context, venue *domain.Venue) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.store[venue.ID()]; exists {
		return domain.ErrAlreadyExists
	}
	r.store[venue.ID()] = venue
	return nil
}

func (r *VenueRepository) FindByID(ctx context.Context, id string) (*domain.Venue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.store[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return v, nil
}

func (r *VenueRepository) List(ctx context.Context, filter repository.VenueFilter) ([]*domain.Venue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	venues := make([]*domain.Venue, 0)
	for _, v := range r.store {
		if filter.Type != "" && v.Type() != filter.Type {
			continue
		}
		if filter.Capacity > 0 && v.Capacity() < filter.Capacity {
			continue
		}
		if filter.MinPrice > 0 && v.BasePriceBDT() < filter.MinPrice {
			continue
		}
		if filter.MaxPrice > 0 && v.BasePriceBDT() > filter.MaxPrice {
			continue
		}
		venues = append(venues, v)
	}
	return venues, nil
}

func (r *VenueRepository) Update(ctx context.Context, venue *domain.Venue) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.store[venue.ID()]; !exists {
		return domain.ErrNotFound
	}
	r.store[venue.ID()] = venue
	return nil
}
