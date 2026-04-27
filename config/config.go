package config

import (
	"os"
	"sync"
)

// Config holds all application settings.
type Config struct {
	Port         string
	USDtoBDTRate float64
	AppName      string
}

var (
	instance *Config
	once     sync.Once
)

// GetConfig returns the singleton Config — first call initialises it from env.
// Singleton Pattern: guarantees exactly one Config exists for the lifetime of
// the process, so callers always share the same settings.
func GetConfig() *Config {
	once.Do(func() {
		instance = &Config{
			Port:         getEnv("PORT", "8080"),
			USDtoBDTRate: 110.0, // 1 USD ≈ 110 BDT
			AppName:      getEnv("APP_NAME", "VenueBook"),
		}
	})
	return instance
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
