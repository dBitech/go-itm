package itm

import (
	"math"
	"testing"
)

func TestQerfi(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
		epsilon  float64
	}{
		{0.5, 0.0, 1e-8},
		{0.1, 1.281728817, 1e-7},
		{0.9, -1.281728817, 1e-7},
	}

	for _, tt := range tests {
		actual := Qerfi(tt.input)
		t.Logf("Qerfi(%v) = %.15f (expected %.15f)", tt.input, actual, tt.expected)
		if math.Abs(actual-tt.expected) > tt.epsilon {
			t.Errorf("Qerfi(%v) = %.15f, expected %.15f", tt.input, actual, tt.expected)
		}
	}
}

func TestQerf(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
		epsilon  float64
	}{
		{0.0, 0.4999999953815895, 1e-9},
		{1.281728817, 0.09996895710367314, 1e-7},
		{-1.281728817, 0.9000310428963268, 1e-7},
	}

	for _, tt := range tests {
		actual := Qerf(tt.input)
		if math.Abs(actual-tt.expected) > tt.epsilon {
			t.Errorf("Qerf(%v) = %v, expected %v", tt.input, actual, tt.expected)
		}
	}
}

func TestAknfe(t *testing.T) {
	// Reference values from a test run of the original C++ code (if I had one)
	// For now, testing basic properties.
	if Aknfe(1.0) <= 0 {
		t.Errorf("Aknfe(1.0) should be positive")
	}
}

func TestFortranDim(t *testing.T) {
	if FortranDim(10.0, 5.0) != 5.0 {
		t.Errorf("FortranDim(10, 5) = %v, expected 5", FortranDim(10, 5))
	}
	if FortranDim(5.0, 10.0) != 0.0 {
		t.Errorf("FortranDim(5, 10) = %v, expected 0", FortranDim(5, 10))
	}
}
