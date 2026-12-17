// Package httpapi: the server router.
package httpapi

import (
	"net/http"

	"github.com/euron-sde-team/uber-clone/backend/internal/config"
)

// NewRouter builds the full HTTP handler. Handlers from later phases
// (auth, rides, drivers) are attached as they are implemented.
func NewRouter(cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	var handler http.Handler = mux
	handler = recoverMiddleware(handler)
	handler = loggingMiddleware(handler)
	handler = AllowAllCORS(handler)
	return handler
}