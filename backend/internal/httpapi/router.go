// Package httpapi contains the HTTP transport layer: the router,
// middleware and handlers. JSON helpers live in internal/httpx.
package httpapi

import (
	"net/http"

	"github.com/euron-sde-team/uber-clone/backend/internal/auth"
	"github.com/euron-sde-team/uber-clone/backend/internal/config"
	"github.com/euron-sde-team/uber-clone/backend/internal/httpx"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRouter builds the full HTTP handler.
func NewRouter(cfg *config.Config, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	authSvc := auth.NewService(cfg, pool)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// ---- auth (public) ----
	mux.HandleFunc("POST /api/auth/signup", authSvc.HandleSignup)
	mux.HandleFunc("POST /api/auth/login", authSvc.HandleLogin)

	// ---- auth (protected) ----
	mux.Handle("GET /api/auth/me", authSvc.Middleware(http.HandlerFunc(authSvc.HandleMe)))

	var handler http.Handler = mux
	handler = recoverMiddleware(handler)
	handler = loggingMiddleware(handler)
	handler = AllowAllCORS(handler)
	return handler
}
