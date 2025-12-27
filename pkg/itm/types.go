package itm

// Prop contains the primary propagation parameters for the ITM model.
// This structure holds both input parameters (like antenna heights) and
// intermediate results calculated during the model execution.
// It corresponds to the `prop_type` structure in the reference implementation.
type Prop struct {
	// ARef is the reference attenuation in dB.
	ARef float64
	// Dist is the propagation distance in meters.
	Dist float64
	// HG is the antenna heights above ground level (m). HG[0] is transmitter, HG[1] is receiver.
	HG [2]float64
	// WN is the wave number (1/m).
	WN float64
	// DH is the terrain irregularity parameter (m).
	DH float64
	// Ens is the surface refractivity (N-units).
	Ens float64
	// Gme is the earth's effective curvature (1/m).
	Gme float64
	// ZGnd is the complex surface impedance.
	ZGnd Complex
	// He is the effective antenna heights (m).
	He [2]float64
	// Dl is the distance to the horizons (m).
	Dl [2]float64
	// The is the horizon elevation angles (rad).
	The [2]float64
	// Kwx is the error/warning indicator.
	Kwx int
	// Mdp is the model driver parameter.
	Mdp int
}

// PropV contains the variability parameters and internal coefficients for the ITM model.
// It handles climate-specific adjustments and maintains state for variability routines.
// It corresponds to the `propv_type` structure in the reference implementation.
type PropV struct {
	// Sgc is the confidence standard deviation.
	Sgc float64
	// LVar is the variability control.
	LVar int
	// MdVar is the variability mode.
	MdVar int
	// Klim is the climate indicator.
	Klim int

	// Internal state (previously static variables in C++ avar routine)
	kdv                     int
	ws, w1                  bool
	dexa, de, vmd, vs0, sgl float64
	sgtm, sgtp, sgtd, tgtd  float64
	gm, gp                  float64
	cv1, cv2                float64
	yv1, yv2, yv3           float64
	csm1, csm2              float64
	ysm1, ysm2, ysm3        float64
	csp1, csp2              float64
	ysp1, ysp2, ysp3        float64
	csd1, zd                float64
	cfm1, cfm2, cfm3        float64
	cfp1, cfp2, cfp3        float64
}

// Propa contains internal algorithm coefficients and session-specific constants.
// This structure is used to maintain state across different propagation sub-models
// (Diffraction, Scatter, LOS) to ensure re-entrancy and thread safety.
// It corresponds to the `propa_type` structure in the reference implementation.
type Propa struct {
	// Dlsa is the smooth-earth distance to the horizon (m).
	Dlsa float64
	// Dx is the scatter distance (m).
	Dx float64
	// Ael is the line-of-sight attenuation constant (dB).
	Ael float64
	// Ak1 is the line-of-los attenuation constant (dB/m).
	Ak1 float64
	// Ak2 is the line-of-los attenuation constant (dB/log m).
	Ak2 float64
	// Aed is the diffraction attenuation constant (dB).
	Aed float64
	// Emd is the diffraction attenuation constant (dB/m).
	Emd float64
	// Aes is the scatter attenuation constant (dB).
	Aes float64
	// Ems is the scatter attenuation constant (dB/m).
	Ems float64
	// Dls is the smooth-earth horizon distances (m).
	Dls [2]float64
	// Dla is the actual horizon distances (m).
	Dla float64
	// Tha is the actual horizon elevation angles (rad).
	Tha float64

	// Internal state (previously static variables in C++ routines)
	// These are used to ensure thread safety and re-entrancy.

	// From adiff
	wd1, xd1, afo, qk, aht, xht float64

	// From ascat
	ad, rr, etq, h0s float64

	// From alos
	wls float64

	// From lrprop
	wlos, wscat bool
	dmin, xae   float64
}

// Complex represents a simple complex number with real and imaginary components.
// While Go has a native complex128 type, this structure is used to match the
// memory layout and interaction patterns of the original C++ tcomplex type.
type Complex struct {
	Real float64
	Imag float64
}
