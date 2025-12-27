package terrain

import (
	"math"
	"testing"
)

func TestDistance(t *testing.T) {
	p1 := Point{Lat: 45.0, Lon: -123.0}
	p2 := Point{Lat: 45.0, Lon: -122.0}

	dist := Distance(p1, p2)
	// At 45 deg lat, 1 degree lon is roughly 78.7 km
	expected := 78715.0 // Approximate
	if math.Abs(dist-expected) > 500.0 {
		t.Errorf("Distance() = %v, want ~%v", dist, expected)
	}
}

func TestBearing(t *testing.T) {
	p1 := Point{Lat: 0, Lon: 0}
	p2 := Point{Lat: 1, Lon: 0}

	brng := Bearing(p1, p2)
	if math.Abs(brng-0.0) > 0.1 {
		t.Errorf("Bearing() = %v, want 0.0", brng)
	}

	p3 := Point{Lat: 0, Lon: 1}
	brng = Bearing(p1, p3)
	if math.Abs(brng-90.0) > 0.1 {
		t.Errorf("Bearing() = %v, want 90.0", brng)
	}
}

func TestIntermediatePoint(t *testing.T) {
	p1 := Point{Lat: 0, Lon: 0}
	p2 := Point{Lat: 0, Lon: 10}

	mid := IntermediatePoint(p1, p2, 0.5)
	if math.Abs(mid.Lat-0.0) > 0.1 || math.Abs(mid.Lon-5.0) > 0.1 {
		t.Errorf("IntermediatePoint() = %v, want lat 0, lon 5", mid)
	}
}

type mockProvider struct {
	elev float64
}

func (m *mockProvider) GetElevation(lat, lon float64) (float64, error) {
	return m.elev, nil
}

func TestGenerateProfile(t *testing.T) {
	p1 := Point{Lat: 45, Lon: -123}
	p2 := Point{Lat: 45, Lon: -122}
	provider := &mockProvider{elev: 100.0}

	profile, err := GenerateProfile(p1, p2, 1000.0, provider)
	if err != nil {
		t.Fatal(err)
	}

	if profile[0] < 70 { // Should be around 78 steps for ~78km
		t.Errorf("Profile numSteps = %v, expected ~78", profile[0])
	}
	if profile[1] != 1000.0 {
		t.Errorf("Profile stepSize = %v, want 1000", profile[1])
	}
	for i := 2; i < len(profile); i++ {
		if profile[i] != 100.0 {
			t.Errorf("Profile height at %d = %v, want 100", i, profile[i])
		}
	}
}
