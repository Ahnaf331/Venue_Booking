package memory

import (
	"context"
	"sync"
	"time"

	"github.com/ahnaf/venue-booking/internal/domain"
)

type BookingRepository struct {
	mu    sync.RWMutex
	store map[string]*domain.Booking
}

func NewBookingRepository() *BookingRepository {
	return &BookingRepository{store: make(map[string]*domain.Booking)}
}

func (r *BookingRepository) Create(ctx context.Context, b *domain.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.store[b.ID()]; exists {
		return domain.ErrAlreadyExists
	}
	r.store[b.ID()] = b
	return nil
}

func (r *BookingRepository) FindByID(ctx context.Context, id string) (*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.store[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return b, nil
}

func (r *BookingRepository) FindByUserID(ctx context.Context, userID string) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	bookings := make([]*domain.Booking, 0)
	for _, b := range r.store {
		if b.UserID() == userID {
			bookings = append(bookings, b)
		}
	}
	return bookings, nil
}

// FindByVenueAndDates returns all non-cancelled bookings that overlap the
// requested window.  Two intervals overlap when:
//
//	existing.checkIn < requested.checkOut  AND  existing.checkOut > requested.checkIn
func (r *BookingRepository) FindByVenueAndDates(ctx context.Context, venueID string, checkIn, checkOut time.Time) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	bookings := make([]*domain.Booking, 0)
	for _, b := range r.store {
		if b.VenueID() != venueID || b.Status() == domain.StatusCancelled {
			continue
		}
		if b.CheckInDate().Before(checkOut) && b.CheckOutDate().After(checkIn) {
			bookings = append(bookings, b)
		}
	}
	return bookings, nil
}

func (r *BookingRepository) Update(ctx context.Context, b *domain.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.store[b.ID()]; !exists {
		return domain.ErrNotFound
	}
	r.store[b.ID()] = b
	return nil
}

func (r *BookingRepository) List(ctx context.Context) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	bookings := make([]*domain.Booking, 0, len(r.store))
	for _, b := range r.store {
		bookings = append(bookings, b)
	}
	return bookings, nil
}
