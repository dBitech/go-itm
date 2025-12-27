package terrain

import (
	"math"
)

const (
	// EarthRadius is the mean radius of the Earth in meters.
	EarthRadius = 6371000.0
)

// Point represents a geographic coordinate in decimal degrees.
// It uses the standard WGS84 ellipsoid model for geographic calculations.
type Point struct {
	// Lat is the latitude in decimal degrees (-90 to 90).
	Lat float64
	// Lon is the longitude in decimal degrees (-180 to 180).
	Lon float64
}

// Distance calculates the Haversine distance between two geographic points in meters.
// This provides a high-efficiency approximation of the distance over the Earth's surface,
// suited for radiowave propagation paths where millimeter precision is not required.
func Distance(p1, p2 Point) float64 {
	lat1 := p1.Lat * math.Pi / 180.0
	lon1 := p1.Lon * math.Pi / 180.0
	lat2 := p2.Lat * math.Pi / 180.0
	lon2 := p2.Lon * math.Pi / 180.0

	dLat := lat2 - lat1
	dLon := lon2 - lon1

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadius * c
}

// Bearing calculates the initial bearing (forward azimuth) from p1 to p2 in decimal degrees.
// The result is in the range [0, 360), where 0 is North.
func Bearing(p1, p2 Point) float64 {
	lat1 := p1.Lat * math.Pi / 180.0
	lon1 := p1.Lon * math.Pi / 180.0
	lat2 := p2.Lat * math.Pi / 180.0
	lon2 := p2.Lon * math.Pi / 180.0

	dLon := lon2 - lon1

	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) -
		math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	brng := math.Atan2(y, x)

	return math.Mod(brng*180.0/math.Pi+360.0, 360.0)
}

// IntermediatePoint calculates a geographic point at a specific fraction f between p1 and p2.
// The fraction f must be between 0.0 (p1) and 1.0 (p2). This is used to sample
// the terrain profile at regular intervals along a path.
func IntermediatePoint(p1, p2 Point, f float64) Point {
	if f <= 0 {
		return p1
	}
	if f >= 1 {
		return p2
	}

	lat1 := p1.Lat * math.Pi / 180.0
	lon1 := p1.Lon * math.Pi / 180.0
	lat2 := p2.Lat * math.Pi / 180.0
	lon2 := p2.Lon * math.Pi / 180.0

	d := Distance(p1, p2) / EarthRadius
	a := math.Sin((1-f)*d) / math.Sin(d)
	b := math.Sin(f*d) / math.Sin(d)

	x := a*math.Cos(lat1)*math.Cos(lon1) + b*math.Cos(lat2)*math.Cos(lon2)
	y := a*math.Cos(lat1)*math.Sin(lon1) + b*math.Cos(lat2)*math.Sin(lon2)
	z := a*math.Sin(lat1) + b*math.Sin(lat2)

	lat3 := math.Atan2(z, math.Sqrt(x*x+y*y))
	lon3 := math.Atan2(y, x)

	return Point{
		Lat: lat3 * 180.0 / math.Pi,
		Lon: lon3 * 180.0 / math.Pi,
	}
}
