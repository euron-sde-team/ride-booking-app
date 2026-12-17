// Package httpapi contains the HTTP transport layer: the router,
// middleware and handlers. JSON helpers live in internal/httpx.
package httpapi

import (
	"net/http"

	"github.com/euron-sde-team/ride-booking-app/backend/internal/auth"
	"github.com/euron-sde-team/ride-booking-app/backend/internal/config"
	"github.com/euron-sde-team/ride-booking-app/backend/internal/httpx"
	"github.com/euron-sde-team/ride-booking-app/backend/internal/rides"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRouter builds the full HTTP handler.
func NewRouter(cfg *config.Config, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	authSvc := auth.NewService(cfg, pool)
	rideStore := rides.NewStore(pool)
	authenticated := authSvc.Middleware

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// ---- auth ----
	mux.HandleFunc("POST /api/auth/signup", authSvc.HandleSignup)
	mux.HandleFunc("POST /api/auth/login", authSvc.HandleLogin)
	mux.Handle("GET /api/auth/me", authenticated(http.HandlerFunc(authSvc.HandleMe)))

	// ---- rides (riders) ----
	riderOnly := auth.RequireRole("rider")
	mux.Handle("POST /api/rides/estimate", authenticated(riderOnly(http.HandlerFunc(rideStore.HandleEstimate))))
	mux.Handle("POST /api/rides", authenticated(riderOnly(http.HandlerFunc(rideStore.HandleCreateRide))))
	mux.Handle("GET /api/rides", authenticated(http.HandlerFunc(rideStore.HandleRideList)))
	mux.Handle("GET /api/driver/rides", authenticated(auth.RequireRole("driver")(http.HandlerFunc(rideStore.HandleRideList))))
	mux.Handle("GET /api/rides/{id}", authenticated(http.HandlerFunc(rideStore.HandleRideDetail)))
	mux.Handle("GET /api/rides/{id}/events", authenticated(http.HandlerFunc(rideStore.HandleRideEvents)))
	mux.Handle("PATCH /api/rides/{id}/status", authenticated(http.HandlerFunc(rideStore.HandleUpdateStatus)))
	mux.Handle("POST /api/rides/{id}/rate", authenticated(http.HandlerFunc(rideStore.HandleRateRide)))

	// ---- driver ----
	driverOnly := auth.RequireRole("driver")
	mux.Handle("GET /api/driver/incoming", authenticated(driverOnly(http.HandlerFunc(rideStore.HandleIncomingRequests))))
	mux.Handle("GET /api/driver/active", authenticated(driverOnly(http.HandlerFunc(rideStore.HandleActiveRide))))
	mux.Handle("POST /api/driver/location", authenticated(driverOnly(http.HandlerFunc(rideStore.HandleUpdateLocation))))
	mux.Handle("POST /api/driver/online", authenticated(driverOnly(http.HandlerFunc(rideStore.HandleSetOnline))))
	mux.Handle("GET /api/driver/earnings", authenticated(driverOnly(http.HandlerFunc(rideStore.HandleEarnings))))

	var handler http.Handler = mux
	handler = recoverMiddleware(handler)
	handler = loggingMiddleware(handler)
	handler = AllowAllCORS(handler)
	return handler
}
