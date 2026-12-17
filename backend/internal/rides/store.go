// Package rides: the database-backed ride store and HTTP handlers.
package rides

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/euron-sde-team/ride-booking-app/backend/internal/auth"
	"github.com/euron-sde-team/ride-booking-app/backend/internal/httpx"
)

// Store talks to Postgres for rides, matching and ratings.
type Store struct {
	db *pgxpool.Pool
}

// NewStore builds a rides Store.
func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// ---- response shapes ------------------------------------------------------

// Ride is the API view of a ride row.
type Ride struct {
	ID             string  `json:"id"`
	RiderID        string  `json:"rider_id"`
	DriverID       *string `json:"driver_id,omitempty"`
	PickupLat      float64 `json:"pickup_lat"`
	PickupLon      float64 `json:"pickup_lon"`
	PickupAddress  string  `json:"pickup_address"`
	DropoffLat     float64 `json:"dropoff_lat"`
	DropoffLon     float64 `json:"dropoff_lon"`
	DropoffAddress string  `json:"dropoff_address"`
	Status         string  `json:"status"`
	FareCents      int     `json:"fare_cents"`
	DistanceM      *int    `json:"distance_m,omitempty"`
	DurationS      *int    `json:"duration_s,omitempty"`
	CreatedAt      string  `json:"created_at"`
	Rider          *Party  `json:"rider,omitempty"`
	Driver         *Party  `json:"driver,omitempty"`
}

// Party is the embedded rider/driver summary.
type Party struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	PhotoURL     *string `json:"photo_url,omitempty"`
	VehicleModel string  `json:"vehicle_model,omitempty"`
	VehicleColor string  `json:"vehicle_color,omitempty"`
	LicensePlate string  `json:"license_plate,omitempty"`
	Rating       float64 `json:"rating,omitempty"`
	Lat          float64 `json:"lat,omitempty"`
	Lon          float64 `json:"lon,omitempty"`
}

// ---- ride request / estimate ---------------------------------------------

type createRideRequest struct {
	PickupLat      float64 `json:"pickup_lat"`
	PickupLon      float64 `json:"pickup_lon"`
	PickupAddress  string  `json:"pickup_address"`
	DropoffLat     float64 `json:"dropoff_lat"`
	DropoffLon     float64 `json:"dropoff_lon"`
	DropoffAddress string  `json:"dropoff_address"`
}

type estimateResponse struct {
	DistanceM int `json:"distance_m"`
	DurationS int `json:"duration_s"`
	FareCents int `json:"fare_cents"`
}

// HandleEstimate returns a fare estimate (no ride is created).
func (st *Store) HandleEstimate(w http.ResponseWriter, r *http.Request) {
	var req createRideRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateCoords(req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	e := EstimateFare(req.PickupLat, req.PickupLon, req.DropoffLat, req.DropoffLon)
	httpx.WriteJSON(w, http.StatusOK, estimateResponse{DistanceM: e.DistanceM, DurationS: e.DurationS, FareCents: e.FareCents})
}

// HandleCreateRide creates a ride request and auto-assigns the nearest
// online driver within 10 km, if any.
func (st *Store) HandleCreateRide(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var req createRideRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateCoords(req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.PickupAddress = strings.TrimSpace(req.PickupAddress)
	req.DropoffAddress = strings.TrimSpace(req.DropoffAddress)
	if req.PickupAddress == "" || req.DropoffAddress == "" {
		httpx.WriteError(w, http.StatusBadRequest, "pickup_address and dropoff_address are required")
		return
	}
	est := EstimateFare(req.PickupLat, req.PickupLon, req.DropoffLat, req.DropoffLon)

	// Refuse if the rider already has an open ride.
	var openCount int
	err := st.db.QueryRow(r.Context(),
		`SELECT count(*) FROM rides WHERE rider_id = $1 AND status IN ('requested','accepted','arrived','ongoing')`,
		claims.UserID,
	).Scan(&openCount)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	if openCount > 0 {
		httpx.WriteError(w, http.StatusConflict, "you already have an active ride")
		return
	}

	tx, err := st.db.Begin(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer tx.Rollback(r.Context())

	var rideID string
	err = tx.QueryRow(r.Context(),
		`INSERT INTO rides (rider_id, pickup_lat, pickup_lon, pickup_address, dropoff_lat, dropoff_lon, dropoff_address, status, fare_cents, distance_m, duration_s)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id`,
		claims.UserID, req.PickupLat, req.PickupLon, req.PickupAddress,
		req.DropoffLat, req.DropoffLon, req.DropoffAddress,
		StatusRequested, est.FareCents, est.DistanceM, est.DurationS,
	).Scan(&rideID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not create ride")
		return
	}
	st.logEventTx(r.Context(), tx, rideID, "requested", &req.PickupLat, &req.PickupLon)

	// Nearest online driver within 10 km who has no open ride.
	var driverID string
	var dist float64
	err = tx.QueryRow(r.Context(), `
		SELECT d.user_id,
		       6371 * acos(least(1.0, cos(radians($1)) * cos(radians(d.current_lat)) *
	           cos(radians(d.current_lon) - radians($2)) + sin(radians($1)) * sin(radians(d.current_lat)))) AS dist_km
		FROM drivers d
		JOIN users u ON u.id = d.user_id
		WHERE d.is_online AND d.current_lat IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM rides r WHERE r.driver_id = d.user_id AND r.status IN ('requested','accepted','arrived','ongoing'))
		ORDER BY dist_km ASC
		LIMIT 1`,
		req.PickupLat, req.PickupLon,
	).Scan(&driverID, &dist)
	assigned := err == nil && dist <= 10.0
	if err == nil && assigned {
		_, err = tx.Exec(r.Context(),
			`UPDATE rides SET driver_id = $1, status = $2, updated_at = now() WHERE id = $3`,
			driverID, StatusAccepted, rideID)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "could not assign driver")
			return
		}
		st.logEventTx(r.Context(), tx, rideID, "accepted", nil, nil)
	}

	if err := tx.Commit(r.Context()); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}

	ride, err := st.GetRide(r.Context(), rideID)
	if err != nil || ride == nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not load ride")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, ride)
}

// ---- transitions ----------------------------------------------------------

type statusRequest struct {
	Status string `json:"status"`
}

// HandleUpdateStatus moves a ride through its lifecycle. Riders may only
// cancel their own rides; drivers drive the rest of the flow.
func (st *Store) HandleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rideID := r.PathValue("id")
	var req statusRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !knownStatus(req.Status) {
		httpx.WriteError(w, http.StatusBadRequest, "unknown status")
		return
	}

	tx, err := st.db.Begin(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer tx.Rollback(r.Context())

	var (
		riderID       string
		driverID      *string
		currentStatus string
		fareCents     int
	)
	err = tx.QueryRow(r.Context(),
		`SELECT rider_id, driver_id, status, fare_cents FROM rides WHERE id = $1 FOR UPDATE`,
		rideID,
	).Scan(&riderID, &driverID, &currentStatus, &fareCents)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, "ride not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}

	if !CanTransition(currentStatus, req.Status) {
		httpx.WriteError(w, http.StatusUnprocessableEntity,
			"cannot move ride from "+currentStatus+" to "+req.Status)
		return
	}

	// Permission: who may do this transition?
	isRider := claims.UserID == riderID
	isDriver := driverID != nil && *driverID == claims.UserID
	switch req.Status {
	case StatusCancelled:
		if !isRider && !isDriver {
			httpx.WriteError(w, http.StatusForbidden, "only the rider or assigned driver may cancel")
			return
		}
	default:
		// accepted / arrived / ongoing / completed are driver actions.
		// (accepted is also set automatically on creation.)
		if !isDriver {
			httpx.WriteError(w, http.StatusForbidden, "only the assigned driver may perform this action")
			return
		}
	}
	if req.Status == StatusAccepted && !isRider && !isDriver {
		httpx.WriteError(w, http.StatusForbidden, "only the assigned driver may accept")
		return
	}

	if _, err := tx.Exec(r.Context(),
		`UPDATE rides SET status = $1, updated_at = now() WHERE id = $2`,
		req.Status, rideID,
	); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not update ride")
		return
	}
	st.logEventTx(r.Context(), tx, rideID, req.Status, nil, nil)

	// On completion: recalculate actual fare from actual distance is not
	// modelled (no GPS track); driver earnings view is computed from fare.
	// Release the driver for new requests automatically (no flag change).

	if err := tx.Commit(r.Context()); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}

	ride, err := st.GetRide(r.Context(), rideID)
	if err != nil || ride == nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not load ride")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ride)
}

// HandleRideDetail returns one ride the caller may see. Drivers always see
// their assigned rides; riders only see rides they requested.
func (st *Store) HandleRideDetail(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	rideID := r.PathValue("id")
	ride, err := st.GetRide(r.Context(), rideID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	if ride == nil {
		httpx.WriteError(w, http.StatusNotFound, "ride not found")
		return
	}
	if claims.Role == "driver" {
		if ride.DriverID == nil || *ride.DriverID != claims.UserID {
			httpx.WriteError(w, http.StatusForbidden, "this ride is not assigned to you")
			return
		}
	} else if ride.RiderID != claims.UserID {
		httpx.WriteError(w, http.StatusForbidden, "this ride belongs to someone else")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ride)
}

// HandleRideList returns the caller's rides: riders see their history,
// drivers see the rides they are or were assigned.
func (st *Store) HandleRideList(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var col string
	if claims.Role == "driver" {
		col = "driver_id"
	} else {
		col = "rider_id"
	}
	// col is one of two fixed literals; never user input.
	rows, err := st.db.Query(r.Context(),
		`SELECT id FROM rides WHERE `+col+` = $1 ORDER BY created_at DESC LIMIT 50`,
		claims.UserID,
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "database error")
			return
		}
		ids = append(ids, id)
	}
	rides := make([]*Ride, 0, len(ids))
	for _, id := range ids {
		ride, err := st.GetRide(r.Context(), id)
		if err != nil || ride == nil {
			continue
		}
		rides = append(rides, ride)
	}
	httpx.WriteJSON(w, http.StatusOK, rides)
}

// ---- driver helpers --------------------------------------------------------

type incomingRequest struct {
	Ride     *Ride `json:"ride"`
	Distance int   `json:"distance_m"`
	Earnings int   `json:"earnings_cents"`
}

// Earnings is the driver's completed-ride income summary.
type Earnings struct {
	RidesCompleted int `json:"rides_completed"`
	TotalCents     int `json:"total_cents"`
}

// HandleEarnings returns the driver's completed-ride earnings.
func (st *Store) HandleEarnings(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var e Earnings
	err := st.db.QueryRow(r.Context(),
		`SELECT count(*), COALESCE(sum(r.fare_cents), 0)::bigint
		 FROM rides r WHERE r.driver_id = $1 AND r.status = 'completed'`,
		claims.UserID,
	).Scan(&e.RidesCompleted, &e.TotalCents)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	e.TotalCents = DriverEarningsCents(e.TotalCents) // driver's cut after service fee
	httpx.WriteJSON(w, http.StatusOK, e)
}

// HandleRideEvents returns the event log of a ride (visibility-checked).
func (st *Store) HandleRideEvents(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	rideID := r.PathValue("id")
	ride, err := st.GetRide(r.Context(), rideID)
	if err != nil || ride == nil {
		httpx.WriteError(w, http.StatusNotFound, "ride not found")
		return
	}
	if claims.Role == "driver" {
		if ride.DriverID == nil || *ride.DriverID != claims.UserID {
			httpx.WriteError(w, http.StatusForbidden, "this ride is not assigned to you")
			return
		}
	} else if ride.RiderID != claims.UserID {
		httpx.WriteError(w, http.StatusForbidden, "this ride belongs to someone else")
		return
	}
	rows, err := st.db.Query(r.Context(),
		`SELECT event, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"') FROM ride_events WHERE ride_id = $1 ORDER BY created_at`,
		rideID,
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()
	type evt struct {
		Event string `json:"event"`
		At    string `json:"at"`
	}
	events := []evt{}
	for rows.Next() {
		var e evt
		if err := rows.Scan(&e.Event, &e.At); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "database error")
			return
		}
		events = append(events, e)
	}
	httpx.WriteJSON(w, http.StatusOK, events)
}

// HandleIncomingRequests lists requested rides near an online driver,
// ordered by distance with estimated earnings.
func (st *Store) HandleIncomingRequests(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	rows, err := st.db.Query(r.Context(), `
		SELECT r.id,
		       (6371 * acos(least(1.0, cos(radians(d.current_lat)) * cos(radians(r.pickup_lat)) *
	           cos(radians(r.pickup_lon) - radians(d.current_lon)) + sin(radians(d.current_lat)) * sin(radians(r.pickup_lat))))) * 1000 AS dist_m
		FROM rides r
		JOIN drivers d ON d.user_id = $1
		WHERE r.status = 'requested'
		  AND NOT EXISTS (
		      SELECT 1 FROM rides x WHERE x.id = r.id
		      AND x.driver_id IS NOT NULL AND x.id != r.id
		      AND x.status IN ('requested','accepted','arrived','ongoing'))
		ORDER BY dist_m ASC
		LIMIT 10`,
		claims.UserID,
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	type pair struct {
		id    string
		distM int
	}
	var pairs []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.id, &p.distM); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "database error")
			return
		}
		pairs = append(pairs, p)
	}
	rows.Close()

	out := make([]incomingRequest, 0, len(pairs))
	for _, p := range pairs {
		ride, err := st.GetRide(r.Context(), p.id)
		if err != nil || ride == nil || ride.Status != StatusRequested {
			continue
		}
		out = append(out, incomingRequest{
			Ride:     ride,
			Distance: int(math.Round(float64(p.distM))),
			Earnings: DriverEarningsCents(ride.FareCents),
		})
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// HandleActiveRide returns the driver's current open ride, if any.
func (st *Store) HandleActiveRide(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	ride, err := st.GetRideByStatuses(r.Context(), claims.UserID,
		[]string{StatusAccepted, StatusArrived, StatusOngoing})
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ride) // may be null
}

type locationRequest struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// HandleUpdateLocation records an online driver's position.
func (st *Store) HandleUpdateLocation(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var req locationRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Lat < -90 || req.Lat > 90 || req.Lon < -180 || req.Lon > 180 {
		httpx.WriteError(w, http.StatusBadRequest, "lat/lon out of range")
		return
	}
	tag, err := st.db.Exec(r.Context(),
		`UPDATE drivers SET current_lat = $1, current_lon = $2, location_updated = now() WHERE user_id = $3`,
		req.Lat, req.Lon, claims.UserID,
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(w, http.StatusNotFound, "driver profile not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

type onlineRequest struct {
	Online bool `json:"online"`
}

// HandleSetOnline toggles the driver's availability.
func (st *Store) HandleSetOnline(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var req onlineRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	tag, err := st.db.Exec(r.Context(),
		`UPDATE drivers SET is_online = $1 WHERE user_id = $2`,
		req.Online, claims.UserID,
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(w, http.StatusNotFound, "driver profile not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"online": req.Online})
}

// ---- ratings ---------------------------------------------------------------

type ratingRequest struct {
	Score   int    `json:"score"`
	Comment string `json:"comment"`
}

// HandleRateRide stores a 1-5 rating for the other party and updates the
// average rating on the drivers table.
func (st *Store) HandleRateRide(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var req ratingRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Score < 1 || req.Score > 5 {
		httpx.WriteError(w, http.StatusBadRequest, "score must be 1-5")
		return
	}
	if len(req.Comment) > 500 {
		httpx.WriteError(w, http.StatusBadRequest, "comment too long (max 500)")
		return
	}
	rideID := r.PathValue("id")

	tx, err := st.db.Begin(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer tx.Rollback(r.Context())

	var (
		riderID  string
		driverID *string
		status   string
	)
	err = tx.QueryRow(r.Context(),
		`SELECT rider_id, driver_id, status FROM rides WHERE id = $1`,
		rideID,
	).Scan(&riderID, &driverID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, "ride not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	if status != StatusCompleted {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "ride is not completed yet")
		return
	}

	var rateeID string
	isRider := claims.UserID == riderID
	if isRider {
		if driverID == nil {
			httpx.WriteError(w, http.StatusUnprocessableEntity, "ride had no driver")
			return
		}
		rateeID = *driverID
	} else if driverID != nil && *driverID == claims.UserID {
		rateeID = riderID
	} else {
		httpx.WriteError(w, http.StatusForbidden, "you are not part of this ride")
		return
	}

	_, err = tx.Exec(r.Context(),
		`INSERT INTO ratings (ride_id, rater_id, ratee_id, score, comment)
		 VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		 ON CONFLICT (ride_id, rater_id, ratee_id) DO UPDATE SET score = EXCLUDED.score, comment = EXCLUDED.comment`,
		rideID, claims.UserID, rateeID, req.Score, strings.TrimSpace(req.Comment),
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not save rating")
		return
	}

	// refresh driver average rating
	_, err = tx.Exec(r.Context(),
		`UPDATE drivers SET rating = COALESCE(
		     (SELECT round(avg(score)::numeric, 1) FROM ratings WHERE ratee_id = $1),
		     rating)
		 WHERE user_id = $1`,
		rateeID,
	)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not update rating average")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"status": "rated"})
}

// ---- shared query helpers ---------------------------------------------------

// GetRide loads a ride with rider (and driver, when assigned) details.
func (st *Store) GetRide(ctx context.Context, rideID string) (*Ride, error) {
	row := st.db.QueryRow(ctx, rideSelectSQL+` WHERE r.id = $1`, rideID)
	ride, err := scanRide(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return ride, nil
}

// GetRideByStatuses loads a driver's most recent ride with one of the
// given open statuses.
func (st *Store) GetRideByStatuses(ctx context.Context, driverID string, statuses []string) (*Ride, error) {
	row := st.db.QueryRow(ctx,
		rideSelectSQL+` WHERE r.driver_id = $1 AND r.status = ANY($2) ORDER BY r.updated_at DESC LIMIT 1`,
		driverID, statuses)
	return scanRide(row)
}

const rideSelectSQL = `
	SELECT r.id, r.rider_id, r.driver_id, r.pickup_lat, r.pickup_lon, r.pickup_address,
	       r.dropoff_lat, r.dropoff_lon, r.dropoff_address, r.status, r.fare_cents,
	       r.distance_m, r.duration_s, to_char(r.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
	       ru.name, ru.photo_url,
	       du.name, du.photo_url,
	       d.vehicle_model, d.vehicle_color, d.license_plate, COALESCE(d.rating, 0),
	       d.current_lat, d.current_lon
	FROM rides r
	JOIN users ru ON ru.id = r.rider_id
	LEFT JOIN users du ON du.id = r.driver_id
	LEFT JOIN drivers d ON d.user_id = r.driver_id`

func scanRide(row pgx.Row) (*Ride, error) {
	var (
		ride                                Ride
		riderName                           string
		riderPhoto, driverName, driverPhoto *string
		vehicleModel, vehicleColor, plate   *string
		driverRating                        *float64
		driverLat, driverLon                *float64
		distanceM, durationS                *int
	)
	err := row.Scan(
		&ride.ID, &ride.RiderID, &ride.DriverID, &ride.PickupLat, &ride.PickupLon, &ride.PickupAddress,
		&ride.DropoffLat, &ride.DropoffLon, &ride.DropoffAddress, &ride.Status, &ride.FareCents,
		&distanceM, &durationS, &ride.CreatedAt,
		&riderName, &riderPhoto,
		&driverName, &driverPhoto,
		&vehicleModel, &vehicleColor, &plate, &driverRating,
		&driverLat, &driverLon,
	)
	if err != nil {
		return nil, err
	}
	ride.DistanceM, ride.DurationS = distanceM, durationS
	ride.Rider = &Party{ID: ride.RiderID, Name: riderName, PhotoURL: riderPhoto}
	if ride.DriverID != nil {
		model, color, lp := "", "", ""
		if vehicleModel != nil {
			model = *vehicleModel
		}
		if vehicleColor != nil {
			color = *vehicleColor
		}
		if plate != nil {
			lp = *plate
		}
		party := Party{
			ID: *ride.DriverID, Name: "", PhotoURL: driverPhoto,
			VehicleModel: model, VehicleColor: color, LicensePlate: lp,
		}
		if driverName != nil {
			party.Name = *driverName
		}
		if driverRating != nil {
			party.Rating = *driverRating
		}
		if driverLat != nil && driverLon != nil {
			party.Lat, party.Lon = *driverLat, *driverLon
		}
		ride.Driver = &party
	}
	return &ride, nil
}

func (st *Store) logEventTx(ctx context.Context, tx pgx.Tx, rideID, event string, lat, lon *float64) {
	_, _ = tx.Exec(ctx,
		`INSERT INTO ride_events (ride_id, event, lat, lon) VALUES ($1, $2, $3, $4)`,
		rideID, event, lat, lon)
}

func knownStatus(s string) bool {
	switch s {
	case StatusRequested, StatusAccepted, StatusArrived, StatusOngoing, StatusCompleted, StatusCancelled:
		return true
	}
	return false
}

func validateCoords(req createRideRequest) error {
	if req.PickupLat < -90 || req.PickupLat > 90 || req.DropoffLat < -90 || req.DropoffLat > 90 {
		return errors.New("latitude must be between -90 and 90")
	}
	if req.PickupLon < -180 || req.PickupLon > 180 || req.DropoffLon < -180 || req.DropoffLon > 180 {
		return errors.New("longitude must be between -180 and 180")
	}
	if req.PickupLat == req.DropoffLat && req.PickupLon == req.DropoffLon {
		return errors.New("pickup and dropoff cannot be the same point")
	}
	return nil
}
