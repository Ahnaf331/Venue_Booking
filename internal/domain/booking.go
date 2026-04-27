package domain

import (
	"errors"
	"time"

	"github.com/ahnaf/venue-booking/pkg/currency"
)

// BookingStatus drives the State Machine.
// Valid transitions:
//
//	pending → confirmed → checked_in → completed
//	pending | confirmed | checked_in → cancelled
type BookingStatus string

const (
	StatusPending   BookingStatus = "pending"
	StatusConfirmed BookingStatus = "confirmed"
	StatusCheckedIn BookingStatus = "checked_in"
	StatusCompleted BookingStatus = "completed"
	StatusCancelled BookingStatus = "cancelled"
)

// Booking is the core transactional entity of the system.
type Booking struct {
	id        string
	venueID   string
	userID    string
	checkIn   time.Time
	checkOut  time.Time
	guests    int
	status    BookingStatus
	totalBDT  currency.Money
	totalUSD  currency.Money
	notes     string
	createdAt time.Time
	updatedAt time.Time
}

func NewBooking(id, venueID, userID string, checkIn, checkOut time.Time, guests int) (*Booking, error) {
	if !checkOut.After(checkIn) {
		return nil, errors.New("check-out must be after check-in")
	}
	if guests < 1 {
		return nil, errors.New("at least one guest is required")
	}
	now := time.Now()
	return &Booking{
		id:        id,
		venueID:   venueID,
		userID:    userID,
		checkIn:   checkIn,
		checkOut:  checkOut,
		guests:    guests,
		status:    StatusPending,
		createdAt: now,
		updatedAt: now,
	}, nil
}

// Nights returns the number of nights/days covered by the booking.
func (b *Booking) Nights() int {
	return int(b.checkOut.Sub(b.checkIn).Hours() / 24)
}

// --- State transitions (State Pattern) ---

func (b *Booking) Confirm() error {
	if b.status != StatusPending {
		return errors.New("only pending bookings can be confirmed")
	}
	b.status = StatusConfirmed
	b.updatedAt = time.Now()
	return nil
}

func (b *Booking) CheckIn() error {
	if b.status != StatusConfirmed {
		return errors.New("only confirmed bookings can be checked in")
	}
	b.status = StatusCheckedIn
	b.updatedAt = time.Now()
	return nil
}

func (b *Booking) CheckOut() error {
	if b.status != StatusCheckedIn {
		return errors.New("only checked-in bookings can be completed")
	}
	b.status = StatusCompleted
	b.updatedAt = time.Now()
	return nil
}

func (b *Booking) Cancel() error {
	if b.status == StatusCompleted || b.status == StatusCancelled {
		return errors.New("completed or cancelled bookings cannot be cancelled")
	}
	b.status = StatusCancelled
	b.updatedAt = time.Now()
	return nil
}

// --- Getters ---

func (b *Booking) ID() string               { return b.id }
func (b *Booking) VenueID() string          { return b.venueID }
func (b *Booking) UserID() string           { return b.userID }
func (b *Booking) CheckInDate() time.Time   { return b.checkIn }
func (b *Booking) CheckOutDate() time.Time  { return b.checkOut }
func (b *Booking) Guests() int              { return b.guests }
func (b *Booking) Status() BookingStatus    { return b.status }
func (b *Booking) TotalBDT() currency.Money { return b.totalBDT }
func (b *Booking) TotalUSD() currency.Money { return b.totalUSD }
func (b *Booking) Notes() string            { return b.notes }
func (b *Booking) CreatedAt() time.Time     { return b.createdAt }

func (b *Booking) SetPricing(bdt, usd currency.Money) {
	b.totalBDT = bdt
	b.totalUSD = usd
	b.updatedAt = time.Now()
}

func (b *Booking) SetNotes(notes string) { b.notes = notes }
