// Package rides implements the ride lifecycle: requests, matching,
// status transitions, completion with fare, and fare estimation.
package rides

import "math"

// ---- fare / distance engine ----------------------------------------------

const (
	// Fare components in cents. Uber-like but simplified for local dev.
	baseFareCents     = 250  // $2.50 booking fee
	perMinuteCents    = 35   // $0.35 per minute
	perKmCents        = 175  // $1.75 per km
	averageSpeedKmph  = 24.0 // assumed city average speed
	minFareCents      = 500  // $5.00 minimum
	congestionFactor  = 1.0  // fixed for local dev (no traffic API)
	serviceFeeFactor = 1.10  // 10% service fee, like Uber's take rate
)

// haversineKm returns the great-circle distance between two points in km.
func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return r * c
}

// Estimate holds the computed trip estimate for a pickup/dropoff pair.
type Estimate struct {
	DistanceM  int `json:"distance_m"`  // metres
	DurationS  int `json:"duration_s"`  // seconds
	FareCents  int `json:"fare_cents"`  // total fare including fees, in cents
	DistanceKm float64
}

// EstimateFare computes distance, duration and fare for a trip.
// Deterministic: no external API, fixed average speed.
func EstimateFare(pickupLat, pickupLon, dropLat, dropLon float64) Estimate {
	km := haversineKm(pickupLat, pickupLon, dropLat, dropLon) * 1.3 // road factor over straight line
	minutes := km / averageSpeedKmph * 60

	fare := float64(baseFareCents) + km*perKmCents + minutes*perMinuteCents
	fare = math.Max(fare*congestionFactor, float64(minFareCents))
	fare = fare * serviceFeeFactor

	return Estimate{
		DistanceM:  int(math.Round(km * 1000)),
		DurationS:  int(math.Round(minutes * 60)),
		FareCents:  int(math.Round(fare)),
		DistanceKm: km,
	}
}

// ---- ride status ----------------------------------------------------------

// Status values, in lifecycle order.
const (
	StatusRequested = "requested"
	StatusAccepted  = "accepted"
	StatusArrived   = "arrived"
	StatusOngoing   = "ongoing"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

// validTransitions maps each status to the statuses it may move to.
var validTransitions = map[string][]string{
	StatusRequested: {StatusAccepted, StatusCancelled},
	StatusAccepted:  {StatusArrived, StatusCancelled},
	StatusArrived:   {StatusOngoing, StatusCancelled},
	StatusOngoing:   {StatusCompleted, StatusCancelled},
	StatusCompleted: {},
	StatusCancelled: {},
}

// CanTransition reports whether moving from -> to is allowed.
func CanTransition(from, to string) bool {
	for _, t := range validTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// DriverEarningsCents returns what the driver earns from a completed fare
// (after the platform service fee).
func DriverEarningsCents(totalFareCents int) int {
	return int(math.Round(float64(totalFareCents) / serviceFeeFactor))
}