package rides

import (
	"math"
	"testing"
)

func TestHaversineKnownDistance(t *testing.T) {
	// Times Square -> Statue of Liberty ≈ 8.9 km straight line.
	km := haversineKm(40.7580, -73.9855, 40.6892, -74.0445)
	if km < 8.5 || km > 9.3 {
		t.Errorf("haversine = %.2f km, want ~8.9", km)
	}
}

func TestHaversineSamePoint(t *testing.T) {
	if d := haversineKm(40.7, -73.9, 40.7, -73.9); d != 0 {
		t.Errorf("distance to self = %f, want 0", d)
	}
}

func TestHaversineAntipodal(t *testing.T) {
	// Half the Earth's circumference ≈ 20015 km.
	d := haversineKm(0, 0, 0, 180)
	if d < 20000 || d > 20030 {
		t.Errorf("antipodal distance = %.1f km, want ~20015", d)
	}
}

func TestEstimateFareDeterministicAndSane(t *testing.T) {
	// 4.4 km straight line ~ 5.7 km road. Expected fare between $5 min and ~$25.
	e := EstimateFare(40.7580, -73.9855, 40.7870, -74.0210)
	if e.DistanceM < 5300 || e.DistanceM > 6100 {
		t.Errorf("distance = %d m, want ~5700", e.DistanceM)
	}
	if e.FareCents < minFareCents || e.FareCents > 2500 {
		t.Errorf("fare = %d cents, want between %d and 2500", e.FareCents, minFareCents)
	}
	// same call twice -> identical result
	e2 := EstimateFare(40.7580, -73.9855, 40.7870, -74.0210)
	if e != e2 {
		t.Errorf("estimate not deterministic: %+v vs %+v", e, e2)
	}
}

func TestEstimateFareMinimum(t *testing.T) {
	// 10 metres apart must still cost the minimum.
	e := EstimateFare(40.7, -73.9, 40.7001, -73.9001)
	if e.FareCents < minFareCents {
		t.Errorf("tiny trip fare = %d, want >= %d", e.FareCents, minFareCents)
	}
}

func TestEstimateFareZeroDistance(t *testing.T) {
	e := EstimateFare(40.7, -73.9, 40.7, -73.9)
	if e.DistanceM != 0 || e.DurationS != 0 {
		t.Errorf("zero distance trip: %+v", e)
	}
	if e.FareCents < minFareCents {
		t.Errorf("zero distance fare should be minimum, got %d", e.FareCents)
	}
}

func TestCanTransitionHappyPath(t *testing.T) {
	happy := []struct{ from, to string }{
		{StatusRequested, StatusAccepted},
		{StatusAccepted, StatusArrived},
		{StatusArrived, StatusOngoing},
		{StatusOngoing, StatusCompleted},
	}
	for _, tr := range happy {
		if !CanTransition(tr.from, tr.to) {
			t.Errorf("%s -> %s should be allowed", tr.from, tr.to)
		}
	}
}

func TestCanTransitionCancel(t *testing.T) {
	// cancel is allowed until completion
	cancellable := []string{StatusRequested, StatusAccepted, StatusArrived, StatusOngoing}
	for _, s := range cancellable {
		if !CanTransition(s, StatusCancelled) {
			t.Errorf("%s -> cancelled should be allowed", s)
		}
	}
}

func TestCanTransitionIllegal(t *testing.T) {
	illegal := []struct{ from, to string }{
		{StatusRequested, StatusOngoing},   // skip accepted+arrived
		{StatusCompleted, StatusRequested}, // terminal
		{StatusCancelled, StatusAccepted},  // terminal
		{StatusAccepted, StatusCompleted},  // skip
		{StatusArrived, StatusRequested},   // backwards
		{"bogus", StatusRequested},         // unknown status
		{StatusCompleted, "bogus"},         // to unknown
	}
	for _, tr := range illegal {
		if CanTransition(tr.from, tr.to) {
			t.Errorf("%s -> %s should NOT be allowed", tr.from, tr.to)
		}
	}
}

func TestDriverEarnings(t *testing.T) {
	// $10.00 fare -> driver gets $10 / 1.10 ≈ $9.09 = 909 cents
	got := DriverEarningsCents(1000)
	want := int(math.Round(1000 / 1.10))
	if got != want {
		t.Errorf("earnings = %d, want %d", got, want)
	}
}
