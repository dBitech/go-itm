package itm_test

import (
	"fmt"

	"github.com/VA7DBI/go-itm/pkg/itm"
)

func ExamplePointToPoint() {
	// Define a simple elevation profile: 2 points, 1000m apart, both 100m ASL.
	// elev[0] = numPoints - 1
	// elev[1] = stepSize (m)
	// elev[2...] = heights (m)
	elev := []float64{1, 1000.0, 100.0, 100.0}

	thtM := 30.0 // Transmitter height: 30m
	rhtM := 2.0  // Receiver height: 2m
	eps := 15.0  // Dielectric constant
	sgm := 0.005 // Conductivity (S/m)
	eno := 301.0 // Surface refractivity
	frq := 450.0 // Frequency: 450 MHz
	climate := 5 // Continental Temperate
	pol := 1     // Vertical polarization
	conf := 0.5  // 50% Confidence
	rel := 0.5   // 50% Reliability

	loss, errNum := itm.PointToPoint(elev, thtM, rhtM, eps, sgm, eno, frq, climate, pol, conf, rel)

	fmt.Printf("Path Loss: %.2f dB\n", loss)
	fmt.Printf("Error Code: %d\n", errNum)

	// Output:
	// Path Loss: 85.78 dB
	// Error Code: 0
}

func ExampleArea() {
	modVar := 12   // Broadcast mode
	deltaH := 50.0 // Moderate terrain roughness (m)
	thtM := 30.0
	rhtM := 2.0
	distKM := 10.0
	tSite := 1 // Careful site selection
	rSite := 1 // Careful site selection
	eps := 15.0
	sgm := 0.005
	eno := 301.0
	frq := 450.0
	climate := 5
	pol := 1
	pctTime := 0.5
	pctLoc := 0.5
	pctConf := 0.5

	loss, errNum := itm.Area(modVar, deltaH, thtM, rhtM, distKM, tSite, rSite, eps, sgm, eno, frq, climate, pol, pctTime, pctLoc, pctConf)

	fmt.Printf("Area Path Loss: %.2f dB\n", loss)
	fmt.Printf("Error Code: %d\n", errNum)

	// Output:
	// Area Path Loss: 118.11 dB
	// Error Code: 0
}
