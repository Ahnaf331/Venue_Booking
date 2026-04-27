package main

import (
	"context"
	"log"
	"net/http"

	"github.com/ahnaf/venue-booking/config"
	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/factory"
	"github.com/ahnaf/venue-booking/internal/handler"
	"github.com/ahnaf/venue-booking/internal/middleware"
	memrepo "github.com/ahnaf/venue-booking/internal/repository/memory"
	"github.com/ahnaf/venue-booking/internal/service"
	"github.com/ahnaf/venue-booking/pkg/currency"
	"github.com/google/uuid"
)

func main() {
	cfg := config.GetConfig() // Singleton Pattern

	// ── Repositories (in-memory; swap for a DB-backed impl without touching services) ──
	userRepo    := memrepo.NewUserRepository()
	venueRepo   := memrepo.NewVenueRepository()
	bookingRepo := memrepo.NewBookingRepository()

	// ── Infrastructure ────────────────────────────────────────────────────────
	converter       := currency.NewConverter(cfg.USDtoBDTRate)
	pricingEngine   := service.NewPricingEngine(converter)
	notificationSvc := service.NewNotificationService()

	// ── Services (Dependency Injection via interfaces) ────────────────────────
	userSvc    := service.NewUserService(userRepo)
	venueSvc   := service.NewVenueService(venueRepo)
	bookingSvc := service.NewBookingService(bookingRepo, venueRepo, userRepo, pricingEngine, notificationSvc)

	// ── Seed demo data ────────────────────────────────────────────────────────
	adminID := seedData(context.Background(), userRepo, venueRepo)
	log.Printf("--------------------------------------------------------------")
	log.Printf("Admin user ID : %s", adminID)
	log.Printf("Pass this as the X-User-ID header to confirm or cancel bookings")
	log.Printf("--------------------------------------------------------------")

	// ── HTTP server ───────────────────────────────────────────────────────────
	mux := http.NewServeMux()
	handler.NewRouter(userSvc, venueSvc, bookingSvc).Register(mux)

	log.Printf("%s listening on :%s", cfg.AppName, cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, middleware.Logger(mux)); err != nil {
		log.Fatal(err)
	}
}

// seedData populates the in-memory stores with an admin user and sample venues.
// It uses the Factory Pattern to create correctly configured venue objects.
func seedData(ctx context.Context, userRepo *memrepo.UserRepository, venueRepo *memrepo.VenueRepository) string {
	f := factory.New()

	// Admin user (used to confirm bookings via X-User-ID header)
	admin := domain.NewUser(uuid.New().String(), "Admin User", "admin@venuebook.com", "+8801700000000", domain.RoleAdmin)
	if err := userRepo.Create(ctx, admin); err != nil {
		log.Printf("seed: admin user: %v", err)
	}

	venues := []*domain.Venue{
		// Hotel rooms — seasonal + weekend pricing applies
		f.CreateHotelRoom(factory.VenueOptions{
			ID: uuid.New().String(), Name: "Deluxe Room – Hotel Sonargaon",
			Location: "Karwan Bazar, Dhaka", Capacity: 2, PriceBDT: 8_500,
		}),
		f.CreateHotelRoom(factory.VenueOptions{
			ID: uuid.New().String(), Name: "Suite – Pan Pacific Dhaka",
			Location: "Gulshan 1, Dhaka", Capacity: 4, PriceBDT: 22_000,
		}),
		// Conference halls — base pricing
		f.CreateConferenceHall(factory.VenueOptions{
			ID: uuid.New().String(), Name: "Executive Conference Hall",
			Location: "Gulshan 2, Dhaka", Capacity: 50, PriceBDT: 25_000,
		}),
		// Banquet halls — base pricing
		f.CreateBanquetHall(factory.VenueOptions{
			ID: uuid.New().String(), Name: "Royal Banquet Hall",
			Location: "Uttara, Dhaka", Capacity: 500, PriceBDT: 120_000,
		}),
		// Open event spaces — base pricing
		f.CreateEventSpace(factory.VenueOptions{
			ID: uuid.New().String(), Name: "Open Air Event Ground",
			Location: "Bashundhara, Dhaka", Capacity: 2_000, PriceBDT: 200_000,
		}),
	}

	for _, v := range venues {
		if err := venueRepo.Create(ctx, v); err != nil {
			log.Printf("seed: venue %q: %v", v.Name(), err)
		}
	}
	log.Printf("Seeded %d venues", len(venues))
	return admin.ID()
}
