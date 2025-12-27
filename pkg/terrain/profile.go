package terrain

import (
	"fmt"
	"math"
)

// GenerateProfile generates a sampled elevation profile between two geographic points.
//
// The profile is sampled every stepSizeM meters. The resulting slice is formatted
// specifically for the itm.PointToPoint function:
//   - index 0: Number of steps (integer-valued float)
//   - index 1: Step size in meters
//   - index 2...N: Elevation samples in meters
//
// If the distance between points is less than the step size, it defaults to a 2-point profile.
func GenerateProfile(start, end Point, stepSizeM float64, provider ElevationProvider) ([]float64, error) {
	dist := Distance(start, end)
	if dist <= 0 {
		return nil, fmt.Errorf("distance between points is zero")
	}

	numSteps := int(math.Ceil(dist / stepSizeM))
	if numSteps < 2 {
		numSteps = 2
		stepSizeM = dist
	}

	// Adjust step size to fit exactly if needed, or keep it constant.
	// ITM typically expects a constant step size.
	// Let's keep numSteps and stepSizeM constant.

	profile := make([]float64, numSteps+3) // [0]=numPoints-1, [1]=stepSizeM, [2...]=heights
	profile[0] = float64(numSteps)
	profile[1] = stepSizeM

	for i := 0; i <= numSteps; i++ {
		f := float64(i) / float64(numSteps)
		p := IntermediatePoint(start, end, f)
		elev, err := provider.GetElevation(p.Lat, p.Lon)
		if err != nil {
			// If we can't get elevation, maybe fallback to 0 or error?
			// For now, let's return error but in production we might interpolate.
			return nil, fmt.Errorf("failed to get elevation at step %d: %w", i, err)
		}
		profile[i+2] = elev
	}

	return profile, nil
}
