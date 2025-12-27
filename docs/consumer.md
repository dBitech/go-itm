# Using the go-itm Library: Consumer Guide

## Installation
```bash
go get github.com/VA7DBI/go-itm
```

## Basic Usage: Point-to-Point
To calculate the path loss between two specific antennas over a known terrain profile:

```go
import "github.com/VA7DBI/go-itm/pkg/itm"

// Define a terrain profile
// pfl[0] = number of points - 1
// pfl[1] = distance between points in meters
// pfl[2:] = elevations in meters
pfl := []float64{2, 1000.0, 100, 150, 200}

loss, err := itm.PointToPoint(
    pfl,
    30.0,    // Tx height (m)
    10.0,    // Rx height (m)
    15.0,    // Surface permittivity
    0.005,   // Surface conductivity
    301.0,   // Surface refractivity
    450.0,   // Frequency (MHz)
    5,       // Climate (Continental Temperate)
    1,       // Polarization (Vertical)
    0.5,     // Confidence (0.50)
    0.5,     // Reliability (0.50)
)

if err == 0 {
    fmt.Printf("Path Loss: %.2f dB\n", loss)
}
```

## Parameter Details

### Radio Climates
1. Equatorial
2. Continental Subtropical
3. Maritime Tropical
4. Desert
5. Continental Temperate (Default)
6. Maritime Temperate (Land)
7. Maritime Temperate (Sea)

### Error Codes
- `0`: No error.
- `1`: Warning - some parameters nearly out of range.
- `2`: Note - default parameters substituted for impossible ones.
- `3`: Warning - combination of parameters out of range.
- `4`: Warning - some parameters are definitely out of range.
