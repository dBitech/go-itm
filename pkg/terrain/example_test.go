package terrain_test

import (
	"fmt"

	"github.com/VA7DBI/go-itm/pkg/terrain"
)

func ExampleDistance() {
	p1 := terrain.Point{Lat: 45.523062, Lon: -122.676482} // Portland, OR
	p2 := terrain.Point{Lat: 47.606209, Lon: -122.332071} // Seattle, WA

	dist := terrain.Distance(p1, p2)
	fmt.Printf("Distance: %.2f km\n", dist/1000.0)

	// Output:
	// Distance: 233.13 km
}

func ExampleBearing() {
	p1 := terrain.Point{Lat: 45.523062, Lon: -122.676482} // Portland, OR
	p2 := terrain.Point{Lat: 47.606209, Lon: -122.332071} // Seattle, WA

	brng := terrain.Bearing(p1, p2)
	fmt.Printf("Bearing: %.2f degrees\n", brng)

	// Output:
	// Bearing: 6.36 degrees
}

// mockProvider is a simple ElevationProvider for demonstration.
type mockProvider struct{}

func (m *mockProvider) GetElevation(lat, lon float64) (float64, error) {
	return 150.0, nil
}

func ExampleGenerateProfile() {
	start := terrain.Point{Lat: 45.0, Lon: -123.0}
	end := terrain.Point{Lat: 45.1, Lon: -123.0}
	provider := &mockProvider{}

	// Generate profile with 1km steps
	profile, _ := terrain.GenerateProfile(start, end, 1000.0, provider)

	fmt.Printf("Num Steps: %.0f\n", profile[0])
	fmt.Printf("Step Size: %.0f m\n", profile[1])
	fmt.Printf("First Sample: %.0f m\n", profile[2])

	// Output:
	// Num Steps: 12
	// Step Size: 1000 m
	// First Sample: 150 m
}
