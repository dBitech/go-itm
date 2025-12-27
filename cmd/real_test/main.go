package main

import (
	"fmt"

	"github.com/VA7DBI/go-itm/pkg/itm"
	"github.com/VA7DBI/go-itm/pkg/terrain"
)

func main() {
	p1 := terrain.Point{Lat: 47.6062, Lon: -122.3321}
	p2 := terrain.Point{Lat: 47.6101, Lon: -122.2015}

	dist := terrain.Distance(p1, p2)
	elevData := []float64{59.0, 102.0, 97.0, 98.0, 3.0, 3.0, 3.0, 3.0, 3.0, 3.0, 27.0}

	numSteps := len(elevData) - 1
	stepSize := dist / float64(numSteps)

	elev := make([]float64, len(elevData)+2)
	elev[0] = float64(numSteps)
	elev[1] = stepSize
	copy(elev[2:], elevData)

	// ITM Parameters
	thtM := 30.0
	rhtM := 2.0
	eps := 15.0
	sgm := 0.005
	eno := 301.0
	frq := 450.0
	climate := 5
	pol := 1
	conf := 0.5
	rel := 0.5

	loss, errNum := itm.PointToPoint(elev, thtM, rhtM, eps, sgm, eno, frq, climate, pol, conf, rel)

	fmt.Printf("Real World Test (Seattle -> Bellevue)\n")
	fmt.Printf("Distance: %.2f m\n", dist)
	fmt.Printf("Step Size: %.2f m\n", stepSize)
	fmt.Printf("Go Loss: %.10f dB\n", loss)
	fmt.Printf("Error Code: %d\n", errNum)

	// Also print out a CSV line for the C++ runner if we want to run it that way
	fmt.Printf("\nCSV line for comparison:\n")
	fmt.Printf("real-1,%.2f,%.2f,%.2f,%.2f,%.2f,%.2f,%.2f,%d,%.2f,%.2f", thtM, rhtM, eps, sgm, frq, eno, dist, pol, conf, rel)
	for _, h := range elevData {
		fmt.Printf(",%.2f", h)
	}
	fmt.Println()
}
