// Package factory provides factory functions for creating pre-configured domain objects.
// Factory Pattern: callers describe *what* they want (type + options), not *how*
// to wire it up.  The factory encapsulates all default amenities and descriptions,
// so adding a new venue type only requires a new method here.
package factory

import "github.com/ahnaf/venue-booking/internal/domain"

// VenueFactory creates fully-configured Venue instances for each venue type.
type VenueFactory struct{}

func New() *VenueFactory { return &VenueFactory{} }

// VenueOptions carries the caller-supplied values; the factory fills in the rest.
type VenueOptions struct {
	ID       string
	Name     string
	Location string
	Capacity int
	PriceBDT float64
}

func (f *VenueFactory) CreateHotelRoom(opts VenueOptions) *domain.Venue {
	v := domain.NewVenue(opts.ID, opts.Name, domain.VenueTypeHotelRoom, opts.Capacity, opts.PriceBDT, opts.Location)
	v.AddAmenity(domain.AmenityAC)
	v.AddAmenity(domain.AmenityWiFi)
	v.AddAmenity(domain.AmenityBreakfast)
	v.SetDescription("Comfortable hotel room with modern amenities and daily breakfast.")
	return v
}

func (f *VenueFactory) CreateConferenceHall(opts VenueOptions) *domain.Venue {
	v := domain.NewVenue(opts.ID, opts.Name, domain.VenueTypeConferenceHall, opts.Capacity, opts.PriceBDT, opts.Location)
	v.AddAmenity(domain.AmenityWiFi)
	v.AddAmenity(domain.AmenityProjector)
	v.AddAmenity(domain.AmenityAC)
	v.AddAmenity(domain.AmenityParking)
	v.SetDescription("Professional conference hall with HD projector, high-speed Wi-Fi, and dedicated parking.")
	return v
}

func (f *VenueFactory) CreateBanquetHall(opts VenueOptions) *domain.Venue {
	v := domain.NewVenue(opts.ID, opts.Name, domain.VenueTypeBanquetHall, opts.Capacity, opts.PriceBDT, opts.Location)
	v.AddAmenity(domain.AmenityAC)
	v.AddAmenity(domain.AmenityParking)
	v.AddAmenity(domain.AmenityPool)
	v.SetDescription("Elegant banquet hall for weddings, receptions, and large celebrations.")
	return v
}

func (f *VenueFactory) CreateEventSpace(opts VenueOptions) *domain.Venue {
	v := domain.NewVenue(opts.ID, opts.Name, domain.VenueTypeEventSpace, opts.Capacity, opts.PriceBDT, opts.Location)
	v.AddAmenity(domain.AmenityWiFi)
	v.AddAmenity(domain.AmenityParking)
	v.SetDescription("Versatile open event space for exhibitions, concerts, and outdoor events.")
	return v
}
