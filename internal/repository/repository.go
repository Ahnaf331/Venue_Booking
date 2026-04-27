// Package repository defines data-access contracts as Go interfaces.
// Services depend only on these interfaces, not on any concrete storage
// implementation — this is the Repository Pattern.  Swapping from the
// in-memory store to PostgreSQL, MongoDB, or any other backend requires
// only a new struct that satisfies the same interface; no service code changes.
package repository

import (
	"context"
	"time"

	"github.com/ahnaf/venue-booking/internal/domain"
)

// UserRepository is the read/write contract for user persistence.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context) ([]*domain.User, error)
}

// VenueRepository is the read/write contract for venue persistence.
type VenueRepository interface {
	Create(ctx context.Context, venue *domain.Venue) error
	FindByID(ctx context.Context, id string) (*domain.Venue, error)
	List(ctx context.Context, filter VenueFilter) ([]*domain.Venue, error)
	Update(ctx context.Context, venue *domain.Venue) error
}

// BookingRepository is the read/write contract for booking persistence.
type BookingRepository interface {
	Create(ctx context.Context, booking *domain.Booking) error
	FindByID(ctx context.Context, id string) (*domain.Booking, error)
	FindByUserID(ctx context.Context, userID string) ([]*domain.Booking, error)
	FindByVenueAndDates(ctx context.Context, venueID string, checkIn, checkOut time.Time) ([]*domain.Booking, error)
	Update(ctx context.Context, booking *domain.Booking) error
	List(ctx context.Context) ([]*domain.Booking, error)
}

// VenueFilter holds optional criteria for listing venues.
type VenueFilter struct {
	Type     domain.VenueType
	Capacity int
	MinPrice float64
	MaxPrice float64
}
