package itm

import (
	"math"
	"math/cmplx"
)

// AbqAlos returns the squared magnitude of a complex number.
func AbqAlos(r complex128) float64 {
	return real(r)*real(r) + imag(r)*imag(r)
}

// Adiff calculates the diffraction attenuation.
func Adiff(d float64, prop *Prop, propa *Propa) float64 {
	propZGnd := complex(prop.ZGnd.Real, prop.ZGnd.Imag)
	var a, q, pk, ds, th, wa, ar, wd, adiffv float64

	if d == 0 {
		q = prop.HG[0] * prop.HG[1]
		propa.qk = prop.He[0]*prop.He[1] - q
		if prop.Mdp < 0 {
			q += 10.0
		}
		propa.wd1 = math.Sqrt(1.0 + propa.qk/q)
		propa.xd1 = propa.Dla + propa.Tha/prop.Gme
		q = (1.0 - 0.8*math.Exp(-propa.Dlsa/50e3)) * prop.DH
		q *= 0.78 * math.Exp(-math.Pow(q/16.0, 0.25))
		propa.afo = MinFloat(15.0, 2.171*math.Log(1.0+4.77e-4*prop.HG[0]*prop.HG[1]*prop.WN*q))
		propa.qk = 1.0 / cmplx.Abs(propZGnd)
		propa.aht = 20.0
		propa.xht = 0.0
		for j := 0; j < 2; j++ {
			a = 0.5 * math.Pow(prop.Dl[j], 2.0) / prop.He[j]
			wa = math.Pow(a*prop.WN, 1.0/3.0)
			pk = propa.qk / wa
			q = (1.607 - pk) * 151.0 * wa * prop.Dl[j] / a
			propa.xht += q
			propa.aht += Fht(q, pk)
		}
		adiffv = 0.0
	} else {
		th = propa.Tha + d*prop.Gme
		ds = d - propa.Dla
		q = 0.0795775 * prop.WN * ds * math.Pow(th, 2.0)
		adiffv = Aknfe(q*prop.Dl[0]/(ds+prop.Dl[0])) + Aknfe(q*prop.Dl[1]/(ds+prop.Dl[1]))
		a = ds / th
		wa = math.Pow(a*prop.WN, 1.0/3.0)
		pk = propa.qk / wa
		q = (1.607-pk)*151.0*wa*th + propa.xht
		ar = 0.05751*q - 4.343*math.Log(q) - propa.aht
		q = (propa.wd1 + propa.xd1/d) * MinFloat(((1.0-0.8*math.Exp(-d/50e3))*prop.DH*prop.WN), 6283.2)
		wd = 25.1 / (25.1 + math.Sqrt(q))
		adiffv = ar*wd + (1.0-wd)*adiffv + propa.afo
	}
	return adiffv
}

// Ascat calculates the tropospheric scatter attenuation.
func Ascat(d float64, prop *Prop, propa *Propa) float64 {
	var h0, r1, r2, z0, ss, et, ett, th, q float64
	var ascatv float64

	if d == 0.0 {
		propa.ad = prop.Dl[0] - prop.Dl[1]
		propa.rr = prop.He[1] / prop.He[0]
		if propa.ad < 0.0 {
			propa.ad = -propa.ad
			propa.rr = 1.0 / propa.rr
		}
		propa.etq = (5.67e-6*prop.Ens-2.32e-3)*prop.Ens + 0.031
		propa.h0s = -15.0
		ascatv = 0.0
	} else {
		if propa.h0s > 15.0 {
			h0 = propa.h0s
		} else {
			th = prop.The[0] + prop.The[1] + d*prop.Gme
			r2 = 2.0 * prop.WN * th
			r1 = r2 * prop.He[0]
			r2 *= prop.He[1]
			if r1 < 0.2 && r2 < 0.2 {
				return 1001.0 // early return
			}
			ss = (d - propa.ad) / (d + propa.ad)
			q = propa.rr / ss
			ss = MaxFloat(0.1, ss)
			q = MinFloat(MaxFloat(0.1, q), 10.0)
			z0 = (d - propa.ad) * (d + propa.ad) * th * 0.25 / d
			et = (propa.etq*math.Exp(-math.Pow(MinFloat(1.7, z0/8.0e3), 6.0)) + 1.0) * z0 / 1.7556e3
			ett = MaxFloat(et, 1.0)
			h0 = (H0f(r1, ett) + H0f(r2, ett)) * 0.5
			h0 += MinFloat(h0, (1.38-math.Log(ett))*math.Log(ss)*math.Log(q)*0.49)
			h0 = FortranDim(h0, 0.0)
			if et < 1.0 {
				h0 = et*h0 + (1.0-et)*4.343*math.Log(math.Pow((1.0+1.4142/r1)*(1.0+1.4142/r2), 2.0)*(r1+r2)/(r1+r2+2.8284))
			}
			if h0 > 15.0 && propa.h0s >= 0.0 {
				h0 = propa.h0s
			}
		}
		propa.h0s = h0
		th = propa.Tha + d*prop.Gme
		ascatv = Ahd(th*d) + 4.343*math.Log(47.7*prop.WN*math.Pow(th, 4.0)) - 0.1*(prop.Ens-301.0)*math.Exp(-th*d/40e3) + h0
	}
	return ascatv
}

// Alos calculates the line-of-sight attenuation.
func Alos(d float64, prop *Prop, propa *Propa) float64 {
	propZGnd := complex(prop.ZGnd.Real, prop.ZGnd.Imag)
	var r complex128
	var s, sps, q float64
	var alosv float64

	if d == 0.0 {
		propa.wls = 0.021 / (0.021 + prop.WN*prop.DH/MaxFloat(10e3, propa.Dlsa))
		alosv = 0.0
	} else {
		q = (1.0 - 0.8*math.Exp(-d/50e3)) * prop.DH
		s = 0.78 * q * math.Exp(-math.Pow(q/16.0, 0.25))
		q = prop.He[0] + prop.He[1]
		sps = q / math.Sqrt(d*d+q*q)
		r = (complex(sps, 0) - propZGnd) / (complex(sps, 0) + propZGnd) * complex(math.Exp(-MinFloat(10.0, prop.WN*s*sps)), 0)
		q = AbqAlos(r)
		if q < 0.25 || q < sps {
			r = r * complex(math.Sqrt(sps/q), 0)
		}
		alosv = propa.Emd*d + propa.Aed
		q = prop.WN * prop.He[0] * prop.He[1] * 2.0 / d
		if q > 1.57 {
			q = 3.14 - 2.4649/q
		}
		alosv = (-4.343*math.Log(AbqAlos(complex(math.Cos(q), -math.Sin(q))+r))-alosv)*propa.wls + alosv
	}
	return alosv
}

// LrProp is the main propagation model driver.
func LrProp(d float64, prop *Prop, propa *Propa) {
	var a0, a1, a2, a3, a4, a5, a6 float64
	var d0, d1, d2, d3, d4, d5, d6 float64
	var wq bool
	var q float64

	if prop.Mdp != 0 {
		for j := 0; j < 2; j++ {
			propa.Dls[j] = math.Sqrt(2.0 * prop.He[j] / prop.Gme)
		}
		propa.Dlsa = propa.Dls[0] + propa.Dls[1]
		propa.Dla = prop.Dl[0] + prop.Dl[1]
		propa.Tha = MaxFloat(prop.The[0]+prop.The[1], -propa.Dla*prop.Gme)
		propa.wlos = false
		propa.wscat = false
		if prop.WN < 0.838 || prop.WN > 210.0 {
			prop.Kwx = MaxInt(prop.Kwx, 1)
		}
		for j := 0; j < 2; j++ {
			if prop.HG[j] < 1.0 || prop.HG[j] > 1000.0 {
				prop.Kwx = MaxInt(prop.Kwx, 1)
			}
		}
		for j := 0; j < 2; j++ {
			if math.Abs(prop.The[j]) > 200e-3 || prop.Dl[j] < 0.1*propa.Dls[j] || prop.Dl[j] > 3.0*propa.Dls[j] {
				prop.Kwx = MaxInt(prop.Kwx, 3)
			}
		}
		propZGnd := complex(prop.ZGnd.Real, prop.ZGnd.Imag)
		if prop.Ens < 250.0 || prop.Ens > 400.0 ||
			prop.Gme < 75e-9 || prop.Gme > 250e-9 ||
			real(propZGnd) <= math.Abs(imag(propZGnd)) ||
			prop.WN < 0.419 || prop.WN > 420.0 {
			prop.Kwx = 4
		}
		for j := 0; j < 2; j++ {
			if prop.HG[j] < 0.5 || prop.HG[j] > 3000.0 {
				prop.Kwx = 4
			}
		}
		propa.dmin = math.Abs(prop.He[0]-prop.He[1]) / 200e-3
		Adiff(0.0, prop, propa)
		propa.xae = math.Pow(prop.WN*math.Pow(prop.Gme, 2), -1.0/3.0)
		d3 = MaxFloat(propa.Dlsa, 1.3787*propa.xae+propa.Dla)
		d4 = d3 + 2.7574*propa.xae
		a3 = Adiff(d3, prop, propa)
		a4 = Adiff(d4, prop, propa)
		propa.Emd = (a4 - a3) / (d4 - d3)
		propa.Aed = a3 - propa.Emd*d3
	}

	if prop.Mdp >= 0 {
		prop.Mdp = 0
		prop.Dist = d
	}

	if prop.Dist > 0.0 {
		if prop.Dist > 1000e3 {
			prop.Kwx = MaxInt(prop.Kwx, 1)
		}
		if prop.Dist < propa.dmin {
			prop.Kwx = MaxInt(prop.Kwx, 3)
		}
		if prop.Dist < 1e3 || prop.Dist > 2000e3 {
			prop.Kwx = 4
		}
	}

	if prop.Dist < propa.Dlsa {
		if !propa.wlos {
			Alos(0.0, prop, propa)
			d2 = propa.Dlsa
			a2 = propa.Aed + d2*propa.Emd
			d0 = 1.908 * prop.WN * prop.He[0] * prop.He[1]
			if propa.Aed >= 0.0 {
				d0 = MinFloat(d0, 0.5*propa.Dla)
				d1 = d0 + 0.25*(propa.Dla-d0)
			} else {
				d1 = MaxFloat(-propa.Aed/propa.Emd, 0.25*propa.Dla)
			}
			a1 = Alos(d1, prop, propa)
			wq = false
			if d0 < d1 {
				a0 = Alos(d0, prop, propa)
				q = math.Log(d2 / d0)
				propa.Ak2 = MaxFloat(0.0, ((d2-d0)*(a1-a0)-(d1-d0)*(a2-a0))/((d2-d0)*math.Log(d1/d0)-(d1-d0)*q))
				wq = propa.Aed >= 0.0 || propa.Ak2 > 0.0
				if wq {
					propa.Ak1 = (a2 - a0 - propa.Ak2*q) / (d2 - d0)
					if propa.Ak1 < 0.0 {
						propa.Ak1 = 0.0
						propa.Ak2 = FortranDim(a2, a0) / q
						if propa.Ak2 == 0.0 {
							propa.Ak1 = propa.Emd
						}
					}
				}
			}
			if !wq {
				propa.Ak1 = FortranDim(a2, a1) / (d2 - d1)
				propa.Ak2 = 0.0
				if propa.Ak1 == 0.0 {
					propa.Ak1 = propa.Emd
				}
			}
			propa.Ael = a2 - propa.Ak1*d2 - propa.Ak2*math.Log(d2)
			propa.wlos = true
		}
		if prop.Dist > 0.0 {
			prop.ARef = propa.Ael + propa.Ak1*prop.Dist + propa.Ak2*math.Log(prop.Dist)
		}
	}

	if prop.Dist <= 0.0 || prop.Dist >= propa.Dlsa {
		if !propa.wscat {
			Ascat(0.0, prop, propa)
			d5 = propa.Dla + 200e3
			d6 = d5 + 200e3
			a6 = Ascat(d6, prop, propa)
			a5 = Ascat(d5, prop, propa)
			if a5 < 1000.0 {
				propa.Ems = (a6 - a5) / 200e3
				propa.Dx = MaxFloat(propa.Dlsa, MaxFloat(propa.Dla+0.3*propa.xae*math.Log(47.7*prop.WN), (a5-propa.Aed-propa.Ems*d5)/(propa.Emd-propa.Ems)))
				propa.Aes = (propa.Emd-propa.Ems)*propa.Dx + propa.Aed
			} else {
				propa.Ems = propa.Emd
				propa.Aes = propa.Aed
				propa.Dx = 10.e6
			}
			propa.wscat = true
		}
		if prop.Dist > propa.Dx {
			prop.ARef = propa.Aes + propa.Ems*prop.Dist
		} else {
			prop.ARef = propa.Aed + propa.Emd*prop.Dist
		}
	}
	prop.ARef = MaxFloat(prop.ARef, 0.0)
}

// Curve is a helper for variability calculations.
func Curve(c1, c2, x1, x2, x3, de float64) float64 {
	return (c1 + c2/(1.0+math.Pow((de-x2)/x3, 2.0))) * math.Pow(de/x1, 2.0) / (1.0 + math.Pow(de/x1, 2.0))
}

// Avar calculates the attenuation variability.
func Avar(zzt, zzl, zzc float64, prop *Prop, propv *PropV) float64 {
	bv1 := []float64{-9.67, -0.62, 1.26, -9.21, -0.62, -0.39, 3.15}
	bv2 := []float64{12.7, 9.19, 15.5, 9.05, 9.19, 2.86, 857.9}
	xv1 := []float64{144.9e3, 228.9e3, 262.6e3, 84.1e3, 228.9e3, 141.7e3, 2222.e3}
	xv2 := []float64{190.3e3, 205.2e3, 185.2e3, 101.1e3, 205.2e3, 315.9e3, 164.8e3}
	xv3 := []float64{133.8e3, 143.6e3, 99.8e3, 98.6e3, 143.6e3, 167.4e3, 116.3e3}
	bsm1 := []float64{2.13, 2.66, 6.11, 1.98, 2.68, 6.86, 8.51}
	bsm2 := []float64{159.5, 7.67, 6.65, 13.11, 7.16, 10.38, 169.8}
	xsm1 := []float64{762.2e3, 100.4e3, 138.2e3, 139.1e3, 93.7e3, 187.8e3, 609.8e3}
	xsm2 := []float64{123.6e3, 172.5e3, 242.2e3, 132.7e3, 186.8e3, 169.6e3, 119.9e3}
	xsm3 := []float64{94.5e3, 136.4e3, 178.6e3, 193.5e3, 133.5e3, 108.9e3, 106.6e3}
	bsp1 := []float64{2.11, 6.87, 10.08, 3.68, 4.75, 8.58, 8.43}
	bsp2 := []float64{102.3, 15.53, 9.60, 159.3, 8.12, 13.97, 8.19}
	xsp1 := []float64{636.9e3, 138.7e3, 165.3e3, 464.4e3, 93.2e3, 216.0e3, 136.2e3}
	xsp2 := []float64{134.8e3, 143.7e3, 225.7e3, 93.1e3, 135.9e3, 152.0e3, 188.5e3}
	xsp3 := []float64{95.6e3, 98.6e3, 129.7e3, 94.2e3, 113.4e3, 122.7e3, 122.9e3}
	bsd1 := []float64{1.224, 0.801, 1.380, 1.000, 1.224, 1.518, 1.518}
	bzd1 := []float64{1.282, 2.161, 1.282, 20.0, 1.282, 1.282, 1.282}
	bfm1 := []float64{1.0, 1.0, 1.0, 1.0, 0.92, 1.0, 1.0}
	bfm2 := []float64{0.0, 0.0, 0.0, 0.0, 0.25, 0.0, 0.0}
	bfm3 := []float64{0.0, 0.0, 0.0, 0.0, 1.77, 0.0, 0.0}
	bfp1 := []float64{1.0, 0.93, 1.0, 0.93, 0.93, 1.0, 1.0}
	bfp2 := []float64{0.0, 0.31, 0.0, 0.19, 0.31, 0.0, 0.0}
	bfp3 := []float64{0.0, 2.00, 0.0, 1.79, 2.00, 0.0, 0.0}

	rt := 7.8
	rl := 24.0
	var vs, zt, zl, zc float64
	var sgt, yr float64
	tempKlim := propv.Klim - 1

	if propv.LVar > 0 {
		if propv.Klim <= 0 || propv.Klim > 7 {
			propv.Klim = 5
			tempKlim = 4
			prop.Kwx = MaxInt(prop.Kwx, 2)
		}
		propv.cv1 = bv1[tempKlim]
		propv.cv2 = bv2[tempKlim]
		propv.yv1 = xv1[tempKlim]
		propv.yv2 = xv2[tempKlim]
		propv.yv3 = xv3[tempKlim]
		propv.csm1 = bsm1[tempKlim]
		propv.csm2 = bsm2[tempKlim]
		propv.ysm1 = xsm1[tempKlim]
		propv.ysm2 = xsm2[tempKlim]
		propv.ysm3 = xsm3[tempKlim]
		propv.csp1 = bsp1[tempKlim]
		propv.csp2 = bsp2[tempKlim]
		propv.ysp1 = xsp1[tempKlim]
		propv.ysp2 = xsp2[tempKlim]
		propv.ysp3 = xsp3[tempKlim]
		propv.csd1 = bsd1[tempKlim]
		propv.zd = bzd1[tempKlim]
		propv.cfm1 = bfm1[tempKlim]
		propv.cfm2 = bfm2[tempKlim]
		propv.cfm3 = bfm3[tempKlim]
		propv.cfp1 = bfp1[tempKlim]
		propv.cfp2 = bfp2[tempKlim]
		propv.cfp3 = bfp3[tempKlim]

		switch propv.LVar {
		case 5:
			fallthrough
		case 4:
			propv.kdv = propv.MdVar
			propv.ws = propv.kdv >= 20
			if propv.ws {
				propv.kdv -= 20
			}
			propv.w1 = propv.kdv >= 10
			if propv.w1 {
				propv.kdv -= 10
			}
			if propv.kdv < 0 || propv.kdv > 3 {
				propv.kdv = 0
				prop.Kwx = MaxInt(prop.Kwx, 2)
			}
			fallthrough
		case 3:
			q := math.Log(0.133 * prop.WN)
			propv.gm = propv.cfm1 + propv.cfm2/(math.Pow(propv.cfm3*q, 2.0)+1.0)
			propv.gp = propv.cfp1 + propv.cfp2/(math.Pow(propv.cfp3*q, 2.0)+1.0)
			fallthrough
		case 2:
			propv.dexa = math.Sqrt(18e6*prop.He[0]) + math.Sqrt(18e6*prop.He[1]) + math.Pow(575.7e12/prop.WN, 1.0/3.0)
			fallthrough
		case 1:
			if prop.Dist < propv.dexa {
				propv.de = 130e3 * prop.Dist / propv.dexa
			} else {
				propv.de = 130e3 + prop.Dist - propv.dexa
			}
		}

		// Re-initialize for lower LVar cases as well (C++ logic uses switch with fallthrough case labels but labels are NOT at beginning of function)
		// Actually, in C++, it's:
		// switch(propv.lvar) {
		//   default: ...
		//   case 4: ...
		//   case 3: ...
		//   case 2: ...
		//   case 1: ...
		// }
		// This means IF lvar is 5, it executes EVERYTHING. If it is 4, it excludes default but executes 4,3,2,1.
		// Wait, the C++ code has:
		/*
			  switch(propv.lvar)
			     { default:
				     if(propv.klim<=0 || propv.klim>7) ...
				     cv1 = bv1[temp_klim]; ...
			       case 4:
			         kdv=propv.mdvar; ...
			       case 3:
			         q=log(0.133*prop.wn); ...
			       case 2:
			         dexa=sqrt(18e6*prop.he[0])+sqrt(18e6*prop.he[1]) + ...
			       case 1:
			         if(prop.dist<dexa) ...
			    }
		*/
		// My Go switch above handles this logic.

		propv.vmd = Curve(propv.cv1, propv.cv2, propv.yv1, propv.yv2, propv.yv3, propv.de)
		propv.sgtm = Curve(propv.csm1, propv.csm2, propv.ysm1, propv.ysm2, propv.ysm3, propv.de) * propv.gm
		propv.sgtp = Curve(propv.csp1, propv.csp2, propv.ysp1, propv.ysp2, propv.ysp3, propv.de) * propv.gp
		propv.sgtd = propv.sgtp * propv.csd1
		propv.tgtd = (propv.sgtp - propv.sgtd) * propv.zd
		if propv.w1 {
			propv.sgl = 0.0
		} else {
			q := (1.0 - 0.8*math.Exp(-prop.Dist/50e3)) * prop.DH * prop.WN
			propv.sgl = 10.0 * q / (q + 13.0)
		}
		if propv.ws {
			propv.vs0 = 0.0
		} else {
			propv.vs0 = math.Pow(5.0+3.0*math.Exp(-propv.de/100e3), 2.0)
		}
		propv.LVar = 0
	}

	zt = zzt
	zl = zzl
	zc = zzc
	switch propv.kdv {
	case 0:
		zt = zc
		zl = zc
	case 1:
		zl = zc
	case 2:
		zl = zt
	}

	if math.Abs(zt) > 3.1 || math.Abs(zl) > 3.1 || math.Abs(zc) > 3.1 {
		prop.Kwx = MaxInt(prop.Kwx, 1)
	}

	if zt < 0.0 {
		sgt = propv.sgtm
	} else if zt <= propv.zd {
		sgt = propv.sgtp
	} else {
		sgt = propv.sgtd + propv.tgtd/zt
	}

	vs = propv.vs0 + math.Pow(sgt*zt, 2.0)/(rt+zc*zc) + math.Pow(propv.sgl*zl, 2.0)/(rl+zc*zc)

	if propv.kdv == 0 {
		yr = 0.0
		propv.Sgc = math.Sqrt(sgt*sgt + propv.sgl*propv.sgl + vs)
	} else if propv.kdv == 1 {
		yr = sgt * zt
		propv.Sgc = math.Sqrt(propv.sgl*propv.sgl + vs)
	} else if propv.kdv == 2 {
		yr = math.Sqrt(sgt*sgt+propv.sgl*propv.sgl) * zt
		propv.Sgc = math.Sqrt(vs)
	} else {
		yr = sgt*zt + propv.sgl*zl
		propv.Sgc = math.Sqrt(vs)
	}

	avarv := prop.ARef - propv.vmd - yr - propv.Sgc*zc
	if avarv < 0.0 {
		avarv = avarv * (29.0 - avarv) / (29.0 - 10.0*avarv)
	}
	return avarv
}
