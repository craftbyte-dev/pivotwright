package hydraulics

import (
	"fmt"
	"math"
)

// Gravity is the standard acceleration of gravity, m/s2.
const Gravity = 9.80665

// Viscosity is the kinematic viscosity of water at 20 C, m2/s.
const Viscosity = 1.004e-6

// DarcyWeisbach is the Darcy-Weisbach formula with the friction factor of Swamee and Jain
// for turbulent flow and 64/Re for laminar flow. Roughness is the pipe's absolute
// roughness in metres: about 0.15 mm for galvanised steel and 0.007 mm for polyethylene.
type DarcyWeisbach struct{ Roughness float64 }

// Reynolds is the Reynolds number of flow q in a pipe of diameter d.
func Reynolds(q, d float64) float64 {
	v := 4 * math.Abs(q) / (math.Pi * d * d)
	return v * d / Viscosity
}

// Factor is the Darcy friction factor at a Reynolds number in a pipe of diameter d.
func (dw DarcyWeisbach) Factor(re, d float64) float64 {
	if re < 2000 {
		return 64 / re
	}
	x := math.Log10(dw.Roughness/(3.7*d) + 5.74/math.Pow(re, 0.9))
	return 0.25 / (x * x)
}

func (dw DarcyWeisbach) Gradient(q, d float64) float64 {
	if q == 0 {
		return 0
	}
	re := Reynolds(q, d)
	v := 4 * math.Abs(q) / (math.Pi * d * d)
	return dw.Factor(re, d) * v * v / (2 * Gravity * d)
}

func (dw DarcyWeisbach) Name() string {
	return fmt.Sprintf("Darcy-Weisbach, roughness %g mm", dw.Roughness*1000)
}

// Slope is ground that rises steadily along the lateral: `grade` metres up for each metre
// out, negative for a lateral standing downhill.
func Slope(grade float64) func(r float64) float64 {
	return func(r float64) float64 { return grade * r }
}

// Profile is ground given as heights at radii, straight between them and level past the
// ends. The radii must rise.
func Profile(radii, heights []float64) (func(r float64) float64, error) {
	if len(radii) != len(heights) || len(radii) == 0 {
		return nil, fmt.Errorf("a profile needs as many heights as radii, and at least one")
	}
	for i := 1; i < len(radii); i++ {
		if !(radii[i] > radii[i-1]) {
			return nil, fmt.Errorf("profile radii must rise: %v then %v", radii[i-1], radii[i])
		}
	}
	rs := append([]float64(nil), radii...)
	hs := append([]float64(nil), heights...)
	return func(r float64) float64 {
		if r <= rs[0] {
			return hs[0]
		}
		for i := 1; i < len(rs); i++ {
			if r <= rs[i] {
				t := (r - rs[i-1]) / (rs[i] - rs[i-1])
				return hs[i-1] + t*(hs[i]-hs[i-1])
			}
		}
		return hs[len(hs)-1]
	}, nil
}
