package terrain

// ElevationProvider defines the interface for retrieving terrain elevation data.
// Implementations of this interface decouple the propagation model from specific
// geographic data formats (e.g., SRTM, GeoTIFF) or remote API services.
type ElevationProvider interface {
	// GetElevation returns the ground elevation in meters above mean sea level
	// at the specified latitude and longitude coordinates.
	GetElevation(lat, lon float64) (float64, error)
}
