package itm

import (
	"testing"
)

func TestPointToPointFreeSpace(t *testing.T) {
	// Simple flat terrain
	// pfl[0] = num points - 1 = 2
	// pfl[1] = step = 5000m
	// pfl[2,3,4] = elevations = 0, 0, 0
	pfl := []float64{2, 5000, 0, 0, 0}

	thtM := 10.0
	rhtM := 10.0
	eps := 15.0
	sgm := 0.005
	eno := 301.0
	frqMHz := 300.0
	radioClimate := 5 // Continental Temperate
	pol := 1          // Vertical
	conf := 0.5
	rel := 0.5

	loss, err := PointToPoint(pfl, thtM, rhtM, eps, sgm, eno, frqMHz, radioClimate, pol, conf, rel)

	t.Logf("Loss: %v dB, Err: %v", loss, err)

	// Expected free space loss is ~102 dB.
	// Real loss will be higher due to ground reflection if antennas are low,
	// but at 10km and 300MHz, it should be in that ballpark.
	if loss < 80 || loss > 150 {
		t.Errorf("Loss %v dB out of expected range for 10km/300MHz", loss)
	}
}

func TestAreaMode(t *testing.T) {
	deltaH := 50.0 // Moderate terrain irregularity
	thtM := 30.0
	rhtM := 10.0
	distKM := 20.0
	tSite := 1 // careful
	rSite := 0 // random
	eps := 15.0
	sgm := 0.005
	eno := 301.0
	frqMHz := 450.0
	climate := 5
	pol := 1
	pTime := 0.5
	pLoc := 0.5
	pConf := 0.5

	loss, err := Area(0, deltaH, thtM, rhtM, distKM, tSite, rSite, eps, sgm, eno, frqMHz, climate, pol, pTime, pLoc, pConf)

	t.Logf("Area Loss: %v dB, Err: %v", loss, err)

	if loss < 100 || loss > 200 {
		t.Errorf("Area Loss %v dB out of expected range", loss)
	}
}
