package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/service"
	"github.com/ahnaf/venue-booking/pkg/currency"
)

// BookingHandler exposes the full booking lifecycle over HTTP.
type BookingHandler struct {
	svc *service.BookingService
}

func NewBookingHandler(svc *service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

const dateLayout = "2006-01-02"

// ── DTOs ─────────────────────────────────────────────────────────────────────

type createBookingRequest struct {
	VenueID  string `json:"venue_id"`
	UserID   string `json:"user_id"`
	CheckIn  string `json:"check_in"`  // "YYYY-MM-DD"
	CheckOut string `json:"check_out"` // "YYYY-MM-DD"
	Guests   int    `json:"guests"`
	Notes    string `json:"notes"`
	Currency string `json:"currency"` // "BDT" or "USD"
}

type pricingInfo struct {
	TotalBDT  string  `json:"total_bdt"`
	TotalUSD  string  `json:"total_usd"`
	AmountBDT float64 `json:"amount_bdt"`
	AmountUSD float64 `json:"amount_usd"`
}

type bookingResponse struct {
	ID        string      `json:"id"`
	VenueID   string      `json:"venue_id"`
	UserID    string      `json:"user_id"`
	CheckIn   string      `json:"check_in"`
	CheckOut  string      `json:"check_out"`
	Nights    int         `json:"nights"`
	Guests    int         `json:"guests"`
	Status    string      `json:"status"`
	Notes     string      `json:"notes"`
	Pricing   pricingInfo `json:"pricing"`
	CreatedAt string      `json:"created_at"`
}

type priceQuoteRequest struct {
	VenueID  string `json:"venue_id"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
}

type priceQuoteResponse struct {
	Strategy    string  `json:"strategy"`
	Nights      int     `json:"nights"`
	TotalBDT    string  `json:"total_bdt"`
	TotalUSD    string  `json:"total_usd"`
	AmountBDT   float64 `json:"amount_bdt"`
	AmountUSD   float64 `json:"amount_usd"`
	PerNightBDT string  `json:"per_night_bdt"`
	PerNightUSD string  `json:"per_night_usd"`
}

func toBookingResponse(b *domain.Booking) bookingResponse {
	return bookingResponse{
		ID:       b.ID(),
		VenueID:  b.VenueID(),
		UserID:   b.UserID(),
		CheckIn:  b.CheckInDate().Format(dateLayout),
		CheckOut: b.CheckOutDate().Format(dateLayout),
		Nights:   b.Nights(),
		Guests:   b.Guests(),
		Status:   string(b.Status()),
		Notes:    b.Notes(),
		Pricing: pricingInfo{
			TotalBDT:  b.TotalBDT().String(),
			TotalUSD:  b.TotalUSD().String(),
			AmountBDT: b.TotalBDT().Amount,
			AmountUSD: b.TotalUSD().Amount,
		},
		CreatedAt: b.CreatedAt().Format("2006-01-02T15:04:05Z"),
	}
}

// ── Handlers ─────────────────────────────────────────────────────────────────

// Create creates a new booking with automatic price calculation.
// POST /api/v1/bookings
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid request body"))
		return
	}
	checkIn, err := time.Parse(dateLayout, req.CheckIn)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid check_in — use YYYY-MM-DD"))
		return
	}
	checkOut, err := time.Parse(dateLayout, req.CheckOut)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid check_out — use YYYY-MM-DD"))
		return
	}
	curr := currency.BDT
	if req.Currency == string(currency.USD) {
		curr = currency.USD
	}
	booking, err := h.svc.Create(r.Context(), service.CreateBookingInput{
		VenueID:  req.VenueID,
		UserID:   req.UserID,
		CheckIn:  checkIn,
		CheckOut: checkOut,
		Guests:   req.Guests,
		Notes:    req.Notes,
		Currency: curr,
	})
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, toBookingResponse(booking))
}

// GetByID fetches a booking by ID.
// GET /api/v1/bookings/{id}
func (h *BookingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	booking, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

// GetByUserID lists all bookings for a user.
// GET /api/v1/bookings/user/{userId}
func (h *BookingHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	bookings, err := h.svc.GetByUserID(r.Context(), userID)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	resp := make([]bookingResponse, 0, len(bookings))
	for _, b := range bookings {
		resp = append(resp, toBookingResponse(b))
	}
	writeJSON(w, http.StatusOK, resp)
}

// Confirm moves a booking from pending → confirmed (admin only).
// PUT /api/v1/bookings/{id}/confirm  — requires X-User-ID header (admin ID)
func (h *BookingHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	bookingID := r.PathValue("id")
	adminID := r.Header.Get("X-User-ID")
	if adminID == "" {
		writeError(w, http.StatusBadRequest, errors.New("X-User-ID header required"))
		return
	}
	booking, err := h.svc.Confirm(r.Context(), bookingID, adminID)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

// Cancel moves a booking to cancelled (owner or admin).
// PUT /api/v1/bookings/{id}/cancel  — requires X-User-ID header
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	bookingID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeError(w, http.StatusBadRequest, errors.New("X-User-ID header required"))
		return
	}
	booking, err := h.svc.Cancel(r.Context(), bookingID, userID)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

// CheckIn moves a booking from confirmed → checked_in.
// PUT /api/v1/bookings/{id}/checkin
func (h *BookingHandler) CheckIn(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	booking, err := h.svc.CheckIn(r.Context(), id)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

// CheckOut moves a booking from checked_in → completed.
// PUT /api/v1/bookings/{id}/checkout
func (h *BookingHandler) CheckOut(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	booking, err := h.svc.CheckOut(r.Context(), id)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

// PriceQuote returns a detailed price estimate in both BDT and USD without
// creating a booking.
// POST /api/v1/pricing/quote
func (h *BookingHandler) PriceQuote(w http.ResponseWriter, r *http.Request) {
	var req priceQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid request body"))
		return
	}
	checkIn, err := time.Parse(dateLayout, req.CheckIn)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid check_in — use YYYY-MM-DD"))
		return
	}
	checkOut, err := time.Parse(dateLayout, req.CheckOut)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid check_out — use YYYY-MM-DD"))
		return
	}
	quote, err := h.svc.GetPriceQuote(r.Context(), req.VenueID, checkIn, checkOut)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, priceQuoteResponse{
		Strategy:    quote.Strategy,
		Nights:      quote.Nights,
		TotalBDT:    quote.TotalBDT.String(),
		TotalUSD:    quote.TotalUSD.String(),
		AmountBDT:   quote.TotalBDT.Amount,
		AmountUSD:   quote.TotalUSD.Amount,
		PerNightBDT: quote.PerNightBDT.String(),
		PerNightUSD: quote.PerNightUSD.String(),
	})
}
