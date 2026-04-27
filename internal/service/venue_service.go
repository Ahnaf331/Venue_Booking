package service

import (
	"context"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/repository"
	"github.com/google/uuid"
)

// VenueService handles venue creation and discovery.
type VenueService struct {
	repo repository.VenueRepository
}

func NewVenueService(repo repository.VenueRepository) *VenueService {
	return &VenueService{repo: repo}
}

type CreateVenueInput struct {
	Name         string
	Type         domain.VenueType
	Capacity     int
	BasePriceBDT float64
	Location     string
	Description  string
	Amenities    []domain.Amenity
}

func (s *VenueService) Create(ctx context.Context, in CreateVenueInput) (*domain.Venue, error) {
	if in.Name == "" || in.Location == "" || in.BasePriceBDT <= 0 {
		return nil, domain.ErrInvalidInput
	}
	v := domain.NewVenue(uuid.New().String(), in.Name, in.Type, in.Capacity, in.BasePriceBDT, in.Location)
	v.SetDescription(in.Description)
	for _, a := range in.Amenities {
		v.AddAmenity(a)
	}
	if err := s.repo.Create(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *VenueService) GetByID(ctx context.Context, id string) (*domain.Venue, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *VenueService) List(ctx context.Context, filter repository.VenueFilter) ([]*domain.Venue, error) {
	return s.repo.List(ctx, filter)
}
