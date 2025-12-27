package itm

import (
	"math"
)

// Hzns determines the horizon distances and elevation angles from a terrain profile.
// pfl is the profile array where:
// pfl[0] = number of points - 1
// pfl[1] = distance between points (m)
// pfl[2], pfl[3], ... = elevations (m)
func Hzns(pfl []float64, prop *Prop) {
	var wq bool
	np := int(pfl[0])
	xi := pfl[1]
	za := pfl[2] + prop.HG[0]
	zb := pfl[np+2] + prop.HG[1]
	qc := 0.5 * prop.Gme
	q := qc * prop.Dist
	prop.The[1] = (zb - za) / prop.Dist
	prop.The[0] = prop.The[1] - q
	prop.The[1] = -prop.The[1] - q
	prop.Dl[0] = prop.Dist
	prop.Dl[1] = prop.Dist

	if np >= 2 {
		sa := 0.0
		sb := prop.Dist
		wq = true
		for i := 1; i < np; i++ {
			sa += xi
			sb -= xi
			q = pfl[i+2] - (qc*sa+prop.The[0])*sa - za
			if q > 0.0 {
				prop.The[0] += q / sa
				prop.Dl[0] = sa
				wq = false
			}
			if !wq {
				q = pfl[i+2] - (qc*sb+prop.The[1])*sb - zb
				if q > 0.0 {
					prop.The[1] += q / sb
					prop.Dl[1] = sb
				}
			}
		}
	}
}

// Z1Sq1 performs a least squares linear fit on a portion of the profile.
func Z1Sq1(z []float64, x1, x2 float64, z0, zn *float64) {
	xn := z[0]
	xa := float64(int(FortranDim(x1/z[1], 0.0)))
	xb := xn - float64(int(FortranDim(xn, x2/z[1])))
	if xb <= xa {
		xa = FortranDim(xa, 1.0)
		xb = xn - FortranDim(xn, xb+1.0)
	}
	ja := int(xa)
	jb := int(xb)
	n := jb - ja
	xa = xb - xa
	x := -0.5 * xa
	xb += x
	a := 0.5 * (z[ja+2] + z[jb+2])
	b := 0.5 * (z[ja+2] - z[jb+2]) * x
	for i := 2; i <= n; i++ {
		ja++
		x += 1.0
		a += z[ja+2]
		b += z[ja+2] * x
	}
	a /= xa
	b = b * 12.0 / ((xa*xa + 2.0) * xa)
	*z0 = a - b*xb
	*zn = a + b*(xn-xb)
}

// D1Thx calculates the terrain irregularity parameter Delta H.
func D1Thx(pfl []float64, x1, x2 float64) float64 {
	np := int(pfl[0])
	xa := x1 / pfl[1]
	xb := x2 / pfl[1]
	d1thxv := 0.0
	if xb-xa < 2.0 {
		return d1thxv
	}
	ka := int(0.1 * (xb - xa + 8.0))
	ka = MinInt(MaxInt(4, ka), 25)
	n := 10*ka - 5
	kb := n - ka + 1
	sn := float64(n - 1)
	s := make([]float64, n+2)
	s[0] = sn
	s[1] = 1.0
	xb = (xb - xa) / sn
	k := int(xa + 1.0)
	xa -= float64(k)
	for j := 0; j < n; j++ {
		for xa > 0.0 && k < np {
			xa -= 1.0
			k++
		}
		s[j+2] = pfl[k+2] + (pfl[k+2]-pfl[k+1])*xa
		xa = xa + xb
	}
	var z0, zn float64
	Z1Sq1(s, 0.0, sn, &z0, &zn)
	xb = (zn - z0) / sn
	xa = z0
	for j := 0; j < n; j++ {
		s[j+2] -= xa
		xa = xa + xb
	}
	d1thxv = QTile(n-1, s[2:], ka-1) - QTile(n-1, s[2:], kb-1)
	d1thxv /= 1.0 - 0.8*math.Exp(-(x2-x1)/50.0e3)
	return d1thxv
}
