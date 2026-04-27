package handler

import (
	"encoding/json"
	"net/http"

	"github.com/ahnaf/venue-booking/internal/domain"
)

// Response is the standard JSON envelope for every API response.
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{Success: true, Data: data})
}

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{Success: false, Error: err.Error()})
}

// statusFromErr maps domain errors to HTTP status codes, keeping HTTP concerns
// out of the domain and service layers.
func statusFromErr(err error) int {
	switch err {
	case domain.ErrNotFound:
		return http.StatusNotFound
	case domain.ErrAlreadyExists:
		return http.StatusConflict
	case domain.ErrUnauthorized:
		return http.StatusForbidden
	case domain.ErrInvalidInput:
		return http.StatusBadRequest
	case domain.ErrVenueUnavailable:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
