package itm

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/VA7DBI/go-itm/pkg/terrain"
)

// PointToPoint predicts the radio path loss between two specific coordinates using a detailed elevation profile.
//
// The elev parameter is a slice for the terrain profile, where:
//   - elev[0]: Number of sample points minus one (integer)
//   - elev[1]: Distance between sample points in meters
//   - elev[2...N]: Elevation at each sample point in meters
//
// Parameters thtM and rhtM specify the transmitter and receiver antenna heights in meters above ground level.
// Radio parameters include frqMHz (frequency in MHz), eps (relative permittivity), sgm (conductivity),
// eno (surface refractivity), and pol (polarization: 0 for horizontal, 1 for vertical).
//
// The function returns the calculated path loss in decibels (dB) and an internal error code (errNum)
// where 0 indicates success and higher values indicate warning conditions defined by the ITM model.
// This function is safe for concurrent use.
func PointToPoint(elev []float64, thtM, rhtM float64, eps, sgm, eno, frqMHz float64, radioClimate, pol int, conf, rel float64) (dbLoss float64, errNum int) {
	var prop Prop
	var propv PropV
	var propa Propa

	prop.HG[0] = thtM
	prop.HG[1] = rhtM
	propv.Klim = radioClimate
	prop.Kwx = 0
	propv.LVar = 5
	prop.Mdp = -1

	zc := Qerfi(conf)
	zr := Qerfi(rel)

	// Note: zsys calculation from C++ logic
	var zsys float64
	np := int(elev[0])
	ja := int(3.0 + 0.1*elev[0])
	jb := np - ja + 6
	for i := ja - 1; i < jb; i++ {
		zsys += elev[i]
	}
	zsys /= float64(jb - ja + 1)

	propv.MdVar = 12
	Qlrps(frqMHz, zsys, eno, pol, eps, sgm, &prop)
	Qlrpfl(elev, propv.Klim, propv.MdVar, &prop, &propa, &propv)

	fs := 32.45 + 20.0*math.Log10(frqMHz) + 20.0*math.Log10(prop.Dist/1000.0)
	dbLoss = Avar(zr, 0.0, zc, &prop, &propv) + fs
	errNum = prop.Kwx
	return
}

// PointToPointGeo is a convenience wrapper that predicts path loss between two geographic coordinates.
//
// It handles the geographic sampling of the path using the provided ElevationProvider and
// internally calls PointToPoint with a 100-meter sampling interval.
//
// This function is the primary entry point for developers working with real-world Latitude/Longitude coordinates.
func PointToPointGeo(start, end terrain.Point, thtM, rhtM float64, eps, sgm, eno, frqMHz float64, radioClimate, pol int, conf, rel float64, provider terrain.ElevationProvider) (dbLoss float64, errNum int, err error) {
	// Sample at 100m intervals for a balance of speed and accuracy.
	// ITM is generally fine with 100-500m steps.
	elev, err := terrain.GenerateProfile(start, end, 100.0, provider)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to generate elevation profile: %w", err)
	}

	dbLoss, errNum = PointToPoint(elev, thtM, rhtM, eps, sgm, eno, frqMHz, radioClimate, pol, conf, rel)
	return dbLoss, errNum, nil
}

// Area predicts the radio path loss for a generalized area where detailed terrain profiles are unavailable.
//
// It characterizes the terrain using a single parameter, deltaH (terrain roughness), which
// represents the interquartile range of terrain heights in meters.
//
// This mode is typically used for early-stage network planning or coverage studies covering
// broad geographic regions. Like PointToPoint, this function is safe for concurrent use.
func Area(modVar int, deltaH, thtM, rhtM, distKM float64, tSiteCriteria, rSiteCriteria int, eps, sgm, eno, frqMHz float64, radioClimate, pol int, pctTime, pctLoc, pctConf float64) (dbLoss float64, errNum int) {
	var prop Prop
	var propv PropV
	var propa Propa

	kst := [2]int{tSiteCriteria, rSiteCriteria}
	zt := Qerfi(pctTime)
	zl := Qerfi(pctLoc)
	zc := Qerfi(pctConf)

	prop.DH = deltaH
	prop.HG[0] = thtM
	prop.HG[1] = rhtM
	propv.Klim = radioClimate
	prop.Ens = eno
	prop.Kwx = 0

	Qlrps(frqMHz, 0.0, eno, pol, eps, sgm, &prop)
	Qlra(kst, propv.Klim, modVar, &prop, &propv)

	if propv.LVar < 1 {
		propv.LVar = 1
	}

	LrProp(distKM*1000.0, &prop, &propa)
	fs := 32.45 + 20.0*math.Log10(frqMHz) + 20.0*math.Log10(prop.Dist/1000.0)
	dbLoss = fs + Avar(zt, zl, zc, &prop, &propv)
	errNum = prop.Kwx
	return
}

// Qlrps initializes the propagation parameters based on site and atmosphere.
func Qlrps(fmhz, zsys, en0 float64, ipol int, eps, sgm float64, prop *Prop) {
	gma := 157e-9
	prop.WN = fmhz / 47.7
	prop.Ens = en0
	if zsys != 0.0 {
		prop.Ens *= math.Exp(-zsys / 9460.0)
	}
	prop.Gme = gma * (1.0 - 0.04665*math.Exp(prop.Ens/179.3))

	zq := complex(eps, 376.62*sgm/prop.WN)
	propZGnd := cmplx.Sqrt(zq - 1.0)
	if ipol != 0 {
		propZGnd = propZGnd / zq
	}
	prop.ZGnd.Real = real(propZGnd)
	prop.ZGnd.Imag = imag(propZGnd)
}

// Qlra initializes area parameters.
func Qlra(kst [2]int, klimx, mdvarx int, prop *Prop, propv *PropV) {
	for j := 0; j < 2; j++ {
		if kst[j] <= 0 {
			prop.He[j] = prop.HG[j]
		} else {
			q := 4.0
			if kst[j] != 1 {
				q = 9.0
			}
			if prop.HG[j] < 5.0 {
				q *= math.Sin(0.3141593 * prop.HG[j])
			}
			prop.He[j] = prop.HG[j] + (1.0+q)*math.Exp(-MinFloat(20.0, 2.0*prop.HG[j]/MaxFloat(1e-3, prop.DH)))
		}
		q := math.Sqrt(2.0 * prop.He[j] / prop.Gme)
		prop.Dl[j] = q * math.Exp(-0.07*math.Sqrt(prop.DH/MaxFloat(prop.He[j], 5.0)))
		prop.The[j] = (0.65*prop.DH*(q/prop.Dl[j]-1.0) - 2.0*prop.He[j]) / q
	}
	prop.Mdp = 1
	propv.LVar = MaxInt(propv.LVar, 3)
	if mdvarx >= 0 {
		propv.MdVar = mdvarx
		propv.LVar = MaxInt(propv.LVar, 4)
	}
	if klimx > 0 {
		propv.Klim = klimx
		propv.LVar = 5
	}
}

// Qlrpfl initializes parameters from a profile.
func Qlrpfl(pfl []float64, klimx, mdvarx int, prop *Prop, propa *Propa, propv *PropV) {
	xl := [2]float64{}
	prop.Dist = pfl[0] * pfl[1]
	np := int(pfl[0])
	Hzns(pfl, prop)
	for j := 0; j < 2; j++ {
		xl[j] = MinFloat(15.0*prop.HG[j], 0.1*prop.Dl[j])
	}
	xl[1] = prop.Dist - xl[1]
	prop.DH = D1Thx(pfl, xl[0], xl[1])

	if prop.Dl[0]+prop.Dl[1] > 1.5*prop.Dist {
		var za, zb float64
		Z1Sq1(pfl, xl[0], xl[1], &za, &zb)
		prop.He[0] = prop.HG[0] + FortranDim(pfl[2], za)
		prop.He[1] = prop.HG[1] + FortranDim(pfl[np+2], zb)
		for j := 0; j < 2; j++ {
			prop.Dl[j] = math.Sqrt(2.0*prop.He[j]/prop.Gme) * math.Exp(-0.07*math.Sqrt(prop.DH/MaxFloat(prop.He[j], 5.0)))
		}
		q := prop.Dl[0] + prop.Dl[1]
		if q <= prop.Dist {
			q = math.Pow(prop.Dist/q, 2.0)
			for j := 0; j < 2; j++ {
				prop.He[j] *= q
				prop.Dl[j] = math.Sqrt(2.0*prop.He[j]/prop.Gme) * math.Exp(-0.07*math.Sqrt(prop.DH/MaxFloat(prop.He[j], 5.0)))
			}
		}
		for j := 0; j < 2; j++ {
			q := math.Sqrt(2.0 * prop.He[j] / prop.Gme)
			prop.The[j] = (0.65*prop.DH*(q/prop.Dl[j]-1.0) - 2.0*prop.He[j]) / q
		}
	} else {
		var za, zb, q float64
		Z1Sq1(pfl, xl[0], 0.9*prop.Dl[0], &za, &q)
		Z1Sq1(pfl, prop.Dist-0.9*prop.Dl[1], xl[1], &q, &zb)
		prop.He[0] = prop.HG[0] + FortranDim(pfl[2], za)
		prop.He[1] = prop.HG[1] + FortranDim(pfl[np+2], zb)
	}

	prop.Mdp = -1
	propv.LVar = MaxInt(propv.LVar, 3)
	if mdvarx >= 0 {
		propv.MdVar = mdvarx
		propv.LVar = MaxInt(propv.LVar, 4)
	}
	if klimx > 0 {
		propv.Klim = klimx
		propv.LVar = 5
	}
	LrProp(0.0, prop, propa)
}
