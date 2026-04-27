package service

import (
	"context"
	"time"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/repository"
	"github.com/ahnaf/venue-booking/pkg/currency"
	"github.com/google/uuid"
)

// BookingService orchestrates the full booking lifecycle.
// It composes the Strategy Pattern (pricing), State Pattern (booking transitions),
// and Observer Pattern (notifications) without any of those components knowing
// about each other.
type BookingService struct {
	bookingRepo  repository.BookingRepository
	venueRepo    repository.VenueRepository
	userRepo     repository.UserRepository
	pricing      *PricingEngine
	notification *NotificationService
}

func NewBookingService(
	bookingRepo repository.BookingRepository,
	venueRepo repository.VenueRepository,
	userRepo repository.UserRepository,
	pricing *PricingEngine,
	notification *NotificationService,
) *BookingService {
	return &BookingService{
		bookingRepo:  bookingRepo,
		venueRepo:    venueRepo,
		userRepo:     userRepo,
		pricing:      pricing,
		notification: notification,
	}
}

type CreateBookingInput struct {
	VenueID  string
	UserID   string
	CheckIn  time.Time
	CheckOut time.Time
	Guests   int
	Notes    string
	Currency currency.Code
}

func (s *BookingService) Create(ctx context.Context, in CreateBookingInput) (*domain.Booking, error) {
	venue, err := s.venueRepo.FindByID(ctx, in.VenueID)
	if err != nil {
		return nil, err
	}
	if !venue.IsAvailable() {
		return nil, domain.ErrVenueUnavailable
	}

	user, err := s.userRepo.FindByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}

	conflicts, err := s.bookingRepo.FindByVenueAndDates(ctx, in.VenueID, in.CheckIn, in.CheckOut)
	if err != nil {
		return nil, err
	}
	if len(conflicts) > 0 {
		return nil, domain.ErrVenueUnavailable
	}

	booking, err := domain.NewBooking(uuid.New().String(), in.VenueID, in.UserID, in.CheckIn, in.CheckOut, in.Guests)
	if err != nil {
		return nil, err
	}
	booking.SetNotes(in.Notes)

	strategy := BuildStrategy(venue.Type(), booking.Nights())
	quote := s.pricing.Quote(venue, strategy, in.CheckIn, in.CheckOut)
	booking.SetPricing(quote.TotalBDT, quote.TotalUSD)

	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		return nil, err
	}

	s.notification.BookingCreated(booking, user.Email())
	return booking, nil
}

func (s *BookingService) Confirm(ctx context.Context, bookingID, adminUserID string) (*domain.Booking, error) {
	admin, err := s.userRepo.FindByID(ctx, adminUserID)
	if err != nil {
		return nil, err
	}
	if !admin.IsAdmin() {
		return nil, domain.ErrUnauthorized
	}

	booking, err := s.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if err := booking.Confirm(); err != nil {
		return nil, err
	}
	if err := s.bookingRepo.Update(ctx, booking); err != nil {
		return nil, err
	}

	if user, err := s.userRepo.FindByID(ctx, booking.UserID()); err == nil {
		s.notification.BookingConfirmed(booking, user.Email())
	}
	return booking, nil
}

func (s *BookingService) CheckIn(ctx context.Context, bookingID string) (*domain.Booking, error) {
	booking, err := s.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if err := booking.CheckIn(); err != nil {
		return nil, err
	}
	return booking, s.bookingRepo.Update(ctx, booking)
}

func (s *BookingService) CheckOut(ctx context.Context, bookingID string) (*domain.Booking, error) {
	booking, err := s.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if err := booking.CheckOut(); err != nil {
		return nil, err
	}
	return booking, s.bookingRepo.Update(ctx, booking)
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, userID string) (*domain.Booking, error) {
	booking, err := s.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking.UserID() != userID {
		admin, err := s.userRepo.FindByID(ctx, userID)
		if err != nil || !admin.IsAdmin() {
			return nil, domain.ErrUnauthorized
		}
	}
	if err := booking.Cancel(); err != nil {
		return nil, err
	}
	if err := s.bookingRepo.Update(ctx, booking); err != nil {
		return nil, err
	}
	if user, err := s.userRepo.FindByID(ctx, booking.UserID()); err == nil {
		s.notification.BookingCancelled(booking, user.Email())
	}
	return booking, nil
}

func (s *BookingService) GetByID(ctx context.Context, id string) (*domain.Booking, error) {
	return s.bookingRepo.FindByID(ctx, id)
}

func (s *BookingService) GetByUserID(ctx context.Context, userID string) ([]*domain.Booking, error) {
	return s.bookingRepo.FindByUserID(ctx, userID)
}

func (s *BookingService) GetPriceQuote(ctx context.Context, venueID string, checkIn, checkOut time.Time) (*PriceQuote, error) {
	venue, err := s.venueRepo.FindByID(ctx, venueID)
	if err != nil {
		return nil, err
	}
	nights := int(checkOut.Sub(checkIn).Hours() / 24)
	strategy := BuildStrategy(venue.Type(), nights)
	quote := s.pricing.Quote(venue, strategy, checkIn, checkOut)
	return &quote, nil
}
