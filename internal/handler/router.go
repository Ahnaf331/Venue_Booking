package handler

import (
	"net/http"

	"github.com/ahnaf/venue-booking/internal/service"
)

// Router wires URL patterns to handler methods.
// Using net/http's built-in pattern matching (Go 1.22+) keeps the binary small
// and removes the need for a third-party router dependency.
type Router struct {
	userHandler    *UserHandler
	venueHandler   *VenueHandler
	bookingHandler *BookingHandler
}

func NewRouter(userSvc *service.UserService, venueSvc *service.VenueService, bookingSvc *service.BookingService) *Router {
	return &Router{
		userHandler:    NewUserHandler(userSvc),
		venueHandler:   NewVenueHandler(venueSvc),
		bookingHandler: NewBookingHandler(bookingSvc),
	}
}

func (ro *Router) Register(mux *http.ServeMux) {
	// Health
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Users
	mux.HandleFunc("POST /api/v1/users", ro.userHandler.Create)
	mux.HandleFunc("GET /api/v1/users/{id}", ro.userHandler.GetByID)

	// Venues
	mux.HandleFunc("GET /api/v1/venues", ro.venueHandler.List)
	mux.HandleFunc("POST /api/v1/venues", ro.venueHandler.Create)
	mux.HandleFunc("GET /api/v1/venues/{id}", ro.venueHandler.GetByID)

	// Pricing quote (before /bookings to avoid route shadowing)
	mux.HandleFunc("POST /api/v1/pricing/quote", ro.bookingHandler.PriceQuote)

	// Bookings
	mux.HandleFunc("POST /api/v1/bookings", ro.bookingHandler.Create)
	mux.HandleFunc("GET /api/v1/bookings/{id}", ro.bookingHandler.GetByID)
	mux.HandleFunc("GET /api/v1/bookings/user/{userId}", ro.bookingHandler.GetByUserID)
	mux.HandleFunc("PUT /api/v1/bookings/{id}/confirm", ro.bookingHandler.Confirm)
	mux.HandleFunc("PUT /api/v1/bookings/{id}/cancel", ro.bookingHandler.Cancel)
	mux.HandleFunc("PUT /api/v1/bookings/{id}/checkin", ro.bookingHandler.CheckIn)
	mux.HandleFunc("PUT /api/v1/bookings/{id}/checkout", ro.bookingHandler.CheckOut)
}
