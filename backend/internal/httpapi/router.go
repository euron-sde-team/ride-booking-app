// Package httpapi: the server router.
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/euron-sde-team/uber-clone/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRouter builds the full HTTP handler. Handlers from later phases
// (auth, rides, drivers) are attached as they are implemented.
func NewRouter(cfg *config.Config, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		dbStatus := "connected"
		if err := pool.Ping(ctx); err != nil {
			dbStatus = "disconnected"
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status":   "ok",
			"database": dbStatus,
		})
	})

	var handler http.Handler = mux
	handler = recoverMiddleware(handler)
	handler = loggingMiddleware(handler)
	handler = AllowAllCORS(handler)
	return handler
}