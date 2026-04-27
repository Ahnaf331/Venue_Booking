package service

import (
	"log"

	"github.com/ahnaf/venue-booking/internal/domain"
)

// ─── Observer Pattern ────────────────────────────────────────────────────────
//
// BookingService only knows about the NotificationObserver interface.
// Adding a new channel (push notification, webhook, etc.) means writing a new
// struct that implements Notify — BookingService stays untouched.

// BookingEvent carries the data broadcast to all observers.
type BookingEvent struct {
	Type      string
	Booking   *domain.Booking
	UserEmail string
}

// NotificationObserver is the observer interface.
type NotificationObserver interface {
	Notify(event BookingEvent)
}

// ── Concrete observers ───────────────────────────────────────────────────────

// EmailNotifier simulates sending an email (stub — wire in an SMTP client for production).
type EmailNotifier struct{}

func (n *EmailNotifier) Notify(e BookingEvent) {
	log.Printf("[EMAIL] to=%s | event=%s | booking=%s | total=%s / %s",
		e.UserEmail, e.Type, e.Booking.ID(), e.Booking.TotalBDT(), e.Booking.TotalUSD())
}

// SMSNotifier simulates sending an SMS.
type SMSNotifier struct{}

func (n *SMSNotifier) Notify(e BookingEvent) {
	log.Printf("[SMS] booking=%s status=%s", e.Booking.ID(), e.Booking.Status())
}

// AuditLogger writes an immutable audit record for every state change.
type AuditLogger struct{}

func (n *AuditLogger) Notify(e BookingEvent) {
	log.Printf("[AUDIT] event=%s booking_id=%s user=%s status=%s",
		e.Type, e.Booking.ID(), e.UserEmail, e.Booking.Status())
}

// ── NotificationService ──────────────────────────────────────────────────────

// NotificationService is the event publisher.  It holds a slice of observers
// and broadcasts every booking event to all of them.
type NotificationService struct {
	observers []NotificationObserver
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		observers: []NotificationObserver{
			&EmailNotifier{},
			&SMSNotifier{},
			&AuditLogger{},
		},
	}
}

// Subscribe adds a new observer at runtime (open for extension, closed for modification).
func (s *NotificationService) Subscribe(o NotificationObserver) {
	s.observers = append(s.observers, o)
}

func (s *NotificationService) broadcast(e BookingEvent) {
	for _, o := range s.observers {
		o.Notify(e)
	}
}

func (s *NotificationService) BookingCreated(b *domain.Booking, email string) {
	s.broadcast(BookingEvent{Type: "booking_created", Booking: b, UserEmail: email})
}

func (s *NotificationService) BookingConfirmed(b *domain.Booking, email string) {
	s.broadcast(BookingEvent{Type: "booking_confirmed", Booking: b, UserEmail: email})
}

func (s *NotificationService) BookingCancelled(b *domain.Booking, email string) {
	s.broadcast(BookingEvent{Type: "booking_cancelled", Booking: b, UserEmail: email})
}
