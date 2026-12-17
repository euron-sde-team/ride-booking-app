// Package auth implements JWT issuance, verification and the signup /
// login handlers for riders and drivers.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/euron-sde-team/ride-booking-app/backend/internal/config"
	"github.com/euron-sde-team/ride-booking-app/backend/internal/httpx"
)

// Service holds what the auth handlers need.
type Service struct {
	cfg *config.Config
	db  *pgxpool.Pool
}

// NewService builds an auth Service.
func NewService(cfg *config.Config, db *pgxpool.Pool) *Service {
	return &Service{cfg: cfg, db: db}
}

// ---- token handling -------------------------------------------------------

// Claims carried inside every JWT.
type Claims struct {
	UserID string `json:"uid"`
	Role   string `json:"role"` // rider | driver
	jwt.RegisteredClaims
}

// IssueToken signs a JWT for a user.
func (s *Service) IssueToken(userID, role string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.JTTLifetime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "goroute",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
}

// VerifyToken parses and validates a token string.
func (s *Service) VerifyToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// ---- handlers -------------------------------------------------------------

type signupRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	Name         string `json:"name"`
	Role         string `json:"role"` // rider | driver
	Phone        string `json:"phone"`
	VehicleModel string `json:"vehicle_model"` // driver only
	VehicleColor string `json:"vehicle_color"` // driver only
	LicensePlate string `json:"license_plate"` // driver only
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Phone string `json:"phone,omitempty"`
}

type authResponse struct {
	Token string       `json:"token"`
	User  userResponse `json:"user"`
}

// validEmail checks a rough email shape; full validation is unnecessary here.
func validEmail(email string) bool {
	at := strings.IndexByte(email, '@')
	dot := strings.LastIndexByte(email, '.')
	return at > 0 && dot > at+1 && dot < len(email)-1 && len(email) <= 254
}

// HandleSignup registers a new rider or driver.
func (s *Service) HandleSignup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	if !validEmail(req.Email) {
		httpx.WriteError(w, http.StatusBadRequest, "email is not valid")
		return
	}
	if len(req.Password) < 8 {
		httpx.WriteError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	if req.Name == "" || len(req.Name) > 100 {
		httpx.WriteError(w, http.StatusBadRequest, "name must be 1-100 characters")
		return
	}
	switch req.Role {
	case "rider", "driver":
	default:
		httpx.WriteError(w, http.StatusBadRequest, "role must be 'rider' or 'driver'")
		return
	}
	if req.Role == "driver" && (req.VehicleModel == "" || req.VehicleColor == "" || req.LicensePlate == "") {
		httpx.WriteError(w, http.StatusBadRequest, "drivers must provide vehicle_model, vehicle_color and license_plate")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	tx, err := s.db.Begin(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer tx.Rollback(r.Context())

	var userID string
	err = tx.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash, name, role, phone)
		 VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		 RETURNING id`,
		req.Email, string(hash), req.Name, req.Role, req.Phone,
	).Scan(&userID)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			httpx.WriteError(w, http.StatusConflict, "email already registered")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	if req.Role == "driver" {
		_, err = tx.Exec(r.Context(),
			`INSERT INTO drivers (user_id, vehicle_model, vehicle_color, license_plate)
			 VALUES ($1, $2, $3, $4)`,
			userID, strings.TrimSpace(req.VehicleModel), strings.TrimSpace(req.VehicleColor), strings.ToUpper(strings.TrimSpace(req.LicensePlate)),
		)
		if err != nil {
			httpx.WriteError(w, http.StatusConflict, "license plate already registered")
			return
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}

	token, err := s.IssueToken(userID, req.Role)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, authResponse{
		Token: token,
		User:  userResponse{ID: userID, Email: req.Email, Name: req.Name, Role: req.Role, Phone: req.Phone},
	})
}

// HandleLogin verifies credentials and returns a JWT.
func (s *Service) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	var (
		userID, hash, name, role, phone string
	)
	err := s.db.QueryRow(r.Context(),
		`SELECT id, password_hash, name, role, COALESCE(phone, '') FROM users WHERE email = $1`,
		req.Email,
	).Scan(&userID, &hash, &name, &role, &phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := s.IssueToken(userID, role)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, authResponse{
		Token: token,
		User:  userResponse{ID: userID, Email: req.Email, Name: name, Role: role, Phone: phone},
	})
}

// HandleMe returns the authenticated user's profile.
func (s *Service) HandleMe(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromContext(r.Context())
	if claims == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var (
		resp  userResponse
		found bool
	)
	err := s.db.QueryRow(r.Context(),
		`SELECT id, email, name, role, COALESCE(phone, '') FROM users WHERE id = $1`,
		claims.UserID,
	).Scan(&resp.ID, &resp.Email, &resp.Name, &resp.Role, &resp.Phone)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "user not found")
		return
	}
	found = true
	if !found {
		httpx.WriteError(w, http.StatusUnauthorized, "user not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// ---- middleware -----------------------------------------------------------

type ctxKey string

const claimsKey ctxKey = "auth-claims"

// Middleware validates the Authorization: Bearer <token> header and puts
// the Claims into the request context.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			httpx.WriteError(w, http.StatusUnauthorized, "missing or malformed Authorization header")
			return
		}
		claims, err := s.VerifyToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole wraps a handler so only one of the given roles may call it.
// It must run after Middleware (which puts the claims into the context).
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := ClaimsFromContext(r.Context())
			if claims == nil || !allowed[claims.Role] {
				httpx.WriteError(w, http.StatusForbidden, "insufficient role")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClaimsFromContext extracts the auth claims, or nil when absent.
func ClaimsFromContext(ctx context.Context) *Claims {
	claims, _ := ctx.Value(claimsKey).(*Claims)
	return claims
}
