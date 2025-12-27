package itm

import (
	"math"
)

// FortranDim implements the FORTRAN DIM(x, y) intrinsic function.
// It returns x-y if x > y, and 0.0 otherwise. This is used extensively in
// the original model logic to handle thresholds.
func FortranDim(x, y float64) float64 {
	if x > y {
		return x - y
	}
	return 0.0
}

// MinInt returns the smaller of two integers.
func MinInt(i, j int) int {
	if i < j {
		return i
	}
	return j
}

// MaxInt returns the larger of two integers.
func MaxInt(i, j int) int {
	if i > j {
		return i
	}
	return j
}

// MinFloat returns the smaller of two floats.
func MinFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// MaxFloat returns the larger of two floats.
func MaxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Aknfe calculates the knife-edge diffraction loss (in dB) for a given Fresnel-Kirchhoff parameter.
// It uses the standard piecewise approximation for diffraction loss.
func Aknfe(v2 float64) float64 {
	if v2 < 5.76 {
		return 6.02 + 9.11*math.Sqrt(v2) - 1.27*v2
	}
	return 12.953 + 4.343*math.Log(v2)
}

// Fht calculates the antenna height gain function used in diffraction sub-models.
// It accounts for the terminal's height relative to the terrain.
func Fht(x, pk float64) float64 {
	if x < 200.0 {
		w := -math.Log(pk)
		if pk < 1e-5 || x*math.Pow(w, 3.0) > 5495.0 {
			fhtv := -117.0
			if x > 1.0 {
				fhtv = 17.372*math.Log(x) + fhtv
			}
			return fhtv
		}
		return 2.5e-5*x*x/pk - 8.686*w - 15.0
	}

	fhtv := 0.05751*x - 4.343*math.Log(x)
	if x < 2000.0 {
		w := 0.0134 * x * math.Exp(-0.005*x)
		fhtv = (1.0-w)*fhtv + w*(17.372*math.Log(x)-117.0)
	}
	return fhtv
}

// H0f computes the tropospheric scatter frequency gain function.
// It is part of the troposcatter sub-model (ascat).
func H0f(r, et float64) float64 {
	a := []float64{25.0, 80.0, 177.0, 395.0, 705.0}
	b := []float64{24.0, 45.0, 68.0, 80.0, 105.0}
	it := int(et)
	var q float64
	if it <= 0 {
		it = 1
		q = 0.0
	} else if it >= 5 {
		it = 5
		q = 0.0
	} else {
		q = et - float64(it)
	}
	x := math.Pow(1.0/r, 2.0)
	h0fv := 4.343 * math.Log((a[it-1]*x+b[it-1])*x+1.0)
	if q != 0.0 {
		h0fv = (1.0-q)*h0fv + q*4.343*math.Log((a[it]*x+b[it])*x+1.0)
	}
	return h0fv
}

// Ahd calculates the tropospheric scatter distance-dependent attenuation.
// It uses piecewise approximations based on the path distance td.
func Ahd(td float64) float64 {
	a := []float64{133.4, 104.6, 71.8}
	b := []float64{0.332e-3, 0.212e-3, 0.157e-3}
	c := []float64{-4.343, -1.086, 2.171}
	var i int
	if td <= 10e3 {
		i = 0
	} else if td <= 70e3 {
		i = 1
	} else {
		i = 2
	}
	return a[i] + b[i]*td + c[i]*math.Log(td)
}

// Qerfi computes the inverse error function (probit function) for a given quantile q.
// This is used to map confidence and reliability levels to standard normal deviates.
func Qerfi(q float64) float64 {
	c0 := 2.515516698
	c1 := 0.802853
	c2 := 0.010328
	d1 := 1.432788
	d2 := 0.189269
	d3 := 0.001308

	x := 0.5 - q
	t := MaxFloat(0.5-math.Abs(x), 0.000001)
	t = math.Sqrt(-2.0 * math.Log(t))
	v := t - ((c2*t+c1)*t+c0)/(((d3*t+d2)*t+d1)*t+1.0)
	if x < 0.0 {
		v = -v
	}
	return v
}

// Qerf computes the error function value for a given normal deviate z.
// It is used to calculate the probability of exceeding a specific attenuation level.
func Qerf(z float64) float64 {
	b1 := 0.319381530
	b2 := -0.356563782
	b3 := 1.781477937
	b4 := -1.821255987
	b5 := 1.330274429
	rp := 4.317008
	rrt2pi := 0.398942280

	x := z
	t := math.Abs(x)
	var qerfv float64
	if t >= 10.0 {
		qerfv = 0.0
	} else {
		t = rp / (t + rp)
		qerfv = math.Exp(-0.5*x*x) * rrt2pi * ((((b5*t+b4)*t+b3)*t+b2)*t + b1) * t
	}
	if x < 0.0 {
		qerfv = 1.0 - qerfv
	}
	return qerfv
}

// QTile identifies the ir-th smallest element in slice a.
//
// CAUTION: This function performs an in-place partial quicksort and will
// modify the input slice. It is used to find terrain roughness (DeltaH)
// from a set of elevation samples.
func QTile(nn int, a []float64, ir int) float64 {
	var q, r float64
	var i, j, j1, i0, k int
	done := false
	goto10 := true

	m := 0
	n := nn
	k = MinInt(MaxInt(0, ir), n)

	for !done {
		if goto10 {
			q = a[k]
			i0 = m
			j1 = n
		}
		i = i0
		for i <= n && a[i] >= q {
			i++
		}
		if i > n {
			i = n
		}
		j = j1
		for j >= m && a[j] <= q {
			j--
		}
		if j < m {
			j = m
		}
		if i < j {
			r = a[i]
			a[i] = a[j]
			a[j] = r
			i0 = i + 1
			j1 = j - 1
			goto10 = false
		} else if i < k {
			a[k] = a[i]
			a[i] = q
			m = i + 1
			goto10 = true
		} else if j > k {
			a[k] = a[j]
			a[j] = q
			n = j - 1
			goto10 = true
		} else {
			done = true
		}
	}
	return q
}
