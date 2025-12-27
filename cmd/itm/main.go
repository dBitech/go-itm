package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/VA7DBI/go-itm/pkg/itm"
)

func main() {
	frqMHz := flag.Float64("freq", 300.0, "Frequency in MHz")
	distKM := flag.Float64("dist", 10.0, "Distance in KM")
	thtM := flag.Float64("tx-height", 10.0, "Transmitter height in meters")
	rhtM := flag.Float64("rx-height", 10.0, "Receiver height in meters")
	radioClimate := flag.Int("climate", 5, "Radio climate (1-7)")
	pol := flag.Int("pol", 1, "Polarization (0-Horizontal, 1-Vertical)")
	conf := flag.Float64("conf", 0.5, "Confidence level (0.01-0.99)")
	rel := flag.Float64("rel", 0.5, "Reliability level (0.01-0.99)")

	flag.Parse()

	// Simple flat terrain profile for demo
	pfl := []float64{2, (*distKM * 1000.0) / 2.0, 0, 0, 0}

	loss, errNum := itm.PointToPoint(pfl, *thtM, *rhtM, 15.0, 0.005, 301.0, *frqMHz, *radioClimate, *pol, *conf, *rel)

	fmt.Printf("ITM Path Loss Results:\n")
	fmt.Printf("---------------------\n")
	fmt.Printf("Frequency:    %.2f MHz\n", *frqMHz)
	fmt.Printf("Distance:     %.2f km\n", *distKM)
	fmt.Printf("Transmitter:  %.2f m\n", *thtM)
	fmt.Printf("Receiver:     %.2f m\n", *rhtM)
	fmt.Printf("Path Loss:    %.2f dB\n", loss)
	fmt.Printf("Error Code:   %d\n", errNum)

	if errNum != 0 {
		os.Exit(1)
	}
}
