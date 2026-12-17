package auth

import (
	"time"

	"github.com/euron-sde-team/ride-booking-app/backend/internal/config"
)

// testConfig builds a Config for unit tests (no env loading).
func testConfig(secret string) *config.Config {
	return &config.Config{
		Port:        "0",
		Env:         "test",
		JWTSecret:   secret,
		JTTLifetime: time.Hour,
	}
}
