// Package service contains the application's business logic.
package service

import (
	"time"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/pkg/currency"
)

// ─── Strategy Pattern ────────────────────────────────────────────────────────
//
// PricingStrategy is the strategy interface.  Every concrete strategy
// implements the same Calculate method, so the engine can swap them at
// runtime without changing a single line in BookingService.

// PricingStrategy calculates the total price in BDT for a given stay.
type PricingStrategy interface {
	Name() string
	Calculate(basePriceBDT float64, checkIn, checkOut time.Time) float64
}

// ── Concrete strategies ──────────────────────────────────────────────────────

// BasePricing multiplies the nightly rate by the number of nights.
type BasePricing struct{}

func (p *BasePricing) Name() string { return "base" }
func (p *BasePricing) Calculate(basePriceBDT float64, checkIn, checkOut time.Time) float64 {
	nights := checkOut.Sub(checkIn).Hours() / 24
	return basePriceBDT * nights
}

// WeekendPricing adds a 20 % surcharge per Friday/Saturday night.
// It wraps another strategy so it can be composed with others.
type WeekendPricing struct {
	wrapped PricingStrategy
}

func NewWeekendPricing(base PricingStrategy) *WeekendPricing {
	return &WeekendPricing{wrapped: base}
}
func (p *WeekendPricing) Name() string { return "weekend_surcharge" }
func (p *WeekendPricing) Calculate(basePriceBDT float64, checkIn, checkOut time.Time) float64 {
	total := 0.0
	for d := checkIn; d.Before(checkOut); d = d.AddDate(0, 0, 1) {
		rate := basePriceBDT
		if d.Weekday() == time.Friday || d.Weekday() == time.Saturday {
			rate *= 1.20
		}
		total += rate
	}
	return total
}

// SeasonalPricing adds a 50 % surcharge during peak months (Jun–Aug, Dec–Jan).
// It delegates base calculation to a wrapped strategy (Decorator approach).
type SeasonalPricing struct {
	wrapped PricingStrategy
}

func NewSeasonalPricing(base PricingStrategy) *SeasonalPricing {
	return &SeasonalPricing{wrapped: base}
}
func (p *SeasonalPricing) Name() string { return "seasonal" }
func (p *SeasonalPricing) Calculate(basePriceBDT float64, checkIn, checkOut time.Time) float64 {
	base := p.wrapped.Calculate(basePriceBDT, checkIn, checkOut)
	if isPeakSeason(checkIn) {
		return base * 1.50
	}
	return base
}

func isPeakSeason(t time.Time) bool {
	m := t.Month()
	return m == time.June || m == time.July || m == time.August ||
		m == time.December || m == time.January
}

// LongStayDiscount gives 10 % off for 7+ nights, 20 % off for 14+ nights.
type LongStayDiscount struct {
	wrapped PricingStrategy
}

func NewLongStayDiscount(base PricingStrategy) *LongStayDiscount {
	return &LongStayDiscount{wrapped: base}
}
func (p *LongStayDiscount) Name() string { return "long_stay_discount" }
func (p *LongStayDiscount) Calculate(basePriceBDT float64, checkIn, checkOut time.Time) float64 {
	base := p.wrapped.Calculate(basePriceBDT, checkIn, checkOut)
	nights := int(checkOut.Sub(checkIn).Hours() / 24)
	switch {
	case nights >= 14:
		return base * 0.80
	case nights >= 7:
		return base * 0.90
	default:
		return base
	}
}

// ── PricingEngine ────────────────────────────────────────────────────────────

// PriceQuote is the result of a pricing calculation in both currencies.
type PriceQuote struct {
	Strategy    string
	Nights      int
	TotalBDT    currency.Money
	TotalUSD    currency.Money
	PerNightBDT currency.Money
	PerNightUSD currency.Money
}

// PricingEngine applies a PricingStrategy and converts the result to both
// BDT and USD using the injected Converter.
type PricingEngine struct {
	converter *currency.Converter
}

func NewPricingEngine(c *currency.Converter) *PricingEngine {
	return &PricingEngine{converter: c}
}

func (e *PricingEngine) Quote(venue *domain.Venue, strategy PricingStrategy, checkIn, checkOut time.Time) PriceQuote {
	total := strategy.Calculate(venue.BasePriceBDT(), checkIn, checkOut)
	nights := int(checkOut.Sub(checkIn).Hours() / 24)

	totalBDT := currency.NewMoney(total, currency.BDT)
	totalUSD := e.converter.ToUSD(totalBDT)
	perNightBDT := currency.NewMoney(total/float64(nights), currency.BDT)
	perNightUSD := e.converter.ToUSD(perNightBDT)

	return PriceQuote{
		Strategy:    strategy.Name(),
		Nights:      nights,
		TotalBDT:    totalBDT,
		TotalUSD:    totalUSD,
		PerNightBDT: perNightBDT,
		PerNightUSD: perNightUSD,
	}
}

// BuildStrategy selects the right strategy composition at runtime.
// Hotel rooms get seasonal + weekend pricing; long stays always get the
// long-stay discount layered on top.
func BuildStrategy(venueType domain.VenueType, nights int) PricingStrategy {
	var base PricingStrategy
	if venueType == domain.VenueTypeHotelRoom {
		base = NewSeasonalPricing(NewWeekendPricing(&BasePricing{}))
	} else {
		base = &BasePricing{}
	}
	if nights >= 7 {
		return NewLongStayDiscount(base)
	}
	return base
}
