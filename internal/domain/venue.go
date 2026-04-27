package domain

// VenueType classifies what kind of space is being booked.
type VenueType string

const (
	VenueTypeHotelRoom      VenueType = "hotel_room"
	VenueTypeConferenceHall VenueType = "conference_hall"
	VenueTypeBanquetHall    VenueType = "banquet_hall"
	VenueTypeEventSpace     VenueType = "event_space"
)

// Amenity represents a feature a venue can offer.
type Amenity string

const (
	AmenityWiFi      Amenity = "wifi"
	AmenityParking   Amenity = "parking"
	AmenityProjector Amenity = "projector"
	AmenityAC        Amenity = "ac"
	AmenityBreakfast Amenity = "breakfast"
	AmenityPool      Amenity = "pool"
)

// Venue is a bookable space — hotel room, conference hall, banquet hall, or
// open event space.  Fields are unexported for encapsulation; mutations go
// through methods so the object is always consistent.
type Venue struct {
	id           string
	name         string
	venueType    VenueType
	capacity     int
	basePriceBDT float64 // price per night/day in BDT
	amenities    []Amenity
	description  string
	location     string
	isAvailable  bool
}

func NewVenue(id, name string, vType VenueType, capacity int, basePriceBDT float64, location string) *Venue {
	return &Venue{
		id:           id,
		name:         name,
		venueType:    vType,
		capacity:     capacity,
		basePriceBDT: basePriceBDT,
		location:     location,
		isAvailable:  true,
		amenities:    []Amenity{},
	}
}

func (v *Venue) ID() string            { return v.id }
func (v *Venue) Name() string          { return v.name }
func (v *Venue) Type() VenueType       { return v.venueType }
func (v *Venue) Capacity() int         { return v.capacity }
func (v *Venue) BasePriceBDT() float64 { return v.basePriceBDT }
func (v *Venue) Location() string      { return v.location }
func (v *Venue) IsAvailable() bool     { return v.isAvailable }
func (v *Venue) Amenities() []Amenity  { return v.amenities }
func (v *Venue) Description() string   { return v.description }

func (v *Venue) AddAmenity(a Amenity)       { v.amenities = append(v.amenities, a) }
func (v *Venue) SetAvailability(ok bool)    { v.isAvailable = ok }
func (v *Venue) SetDescription(desc string) { v.description = desc }
