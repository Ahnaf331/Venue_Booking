package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/repository"
	"github.com/ahnaf/venue-booking/internal/service"
)

// VenueHandler exposes venue management over HTTP.
type VenueHandler struct {
	svc *service.VenueService
}

func NewVenueHandler(svc *service.VenueService) *VenueHandler {
	return &VenueHandler{svc: svc}
}

type createVenueRequest struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`     // hotel_room | conference_hall | banquet_hall | event_space
	Capacity     int      `json:"capacity"`
	BasePriceBDT float64  `json:"base_price_bdt"`
	Location     string   `json:"location"`
	Description  string   `json:"description"`
	Amenities    []string `json:"amenities"` // wifi | parking | projector | ac | breakfast | pool
}

type venueResponse struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Capacity     int      `json:"capacity"`
	BasePriceBDT float64  `json:"base_price_bdt"`
	Location     string   `json:"location"`
	Description  string   `json:"description"`
	Amenities    []string `json:"amenities"`
	IsAvailable  bool     `json:"is_available"`
}

func toVenueResponse(v *domain.Venue) venueResponse {
	amenities := make([]string, 0, len(v.Amenities()))
	for _, a := range v.Amenities() {
		amenities = append(amenities, string(a))
	}
	return venueResponse{
		ID:           v.ID(),
		Name:         v.Name(),
		Type:         string(v.Type()),
		Capacity:     v.Capacity(),
		BasePriceBDT: v.BasePriceBDT(),
		Location:     v.Location(),
		Description:  v.Description(),
		Amenities:    amenities,
		IsAvailable:  v.IsAvailable(),
	}
}

// Create adds a new venue (admin operation).
// POST /api/v1/venues
func (h *VenueHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createVenueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid request body"))
		return
	}
	amenities := make([]domain.Amenity, 0, len(req.Amenities))
	for _, a := range req.Amenities {
		amenities = append(amenities, domain.Amenity(a))
	}
	venue, err := h.svc.Create(r.Context(), service.CreateVenueInput{
		Name:         req.Name,
		Type:         domain.VenueType(req.Type),
		Capacity:     req.Capacity,
		BasePriceBDT: req.BasePriceBDT,
		Location:     req.Location,
		Description:  req.Description,
		Amenities:    amenities,
	})
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, toVenueResponse(venue))
}

// GetByID fetches a single venue.
// GET /api/v1/venues/{id}
func (h *VenueHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	venue, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, statusFromErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, toVenueResponse(venue))
}

// List returns all venues, optionally filtered by type, capacity, and price.
// GET /api/v1/venues?type=hotel_room&capacity=2&min_price=5000&max_price=15000
func (h *VenueHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := repository.VenueFilter{
		Type: domain.VenueType(q.Get("type")),
	}
	if cap, err := strconv.Atoi(q.Get("capacity")); err == nil {
		filter.Capacity = cap
	}
	if minP, err := strconv.ParseFloat(q.Get("min_price"), 64); err == nil {
		filter.MinPrice = minP
	}
	if maxP, err := strconv.ParseFloat(q.Get("max_price"), 64); err == nil {
		filter.MaxPrice = maxP
	}

	venues, err := h.svc.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	resp := make([]venueResponse, 0, len(venues))
	for _, v := range venues {
		resp = append(resp, toVenueResponse(v))
	}
	writeJSON(w, http.StatusOK, resp)
}
