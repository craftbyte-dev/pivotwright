// Package hydraulics works out the flow and pressure along a pivot lateral.
//
// Water enters at the pivot point and each outlet takes its share on the way out, so the
// flow in the pipe falls from the whole system flow at the pivot to the end gun's flow
// (or nothing) past the last outlet. Friction is worked out piece by piece between
// outlets, splitting a piece where it crosses a tower into a pipe of another size.
package hydraulics

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/machine"
)

// Gamma is the unit weight of water at 20 C, pascals per metre of head.
const Gamma = 9789.0

// Friction gives the head lost to friction per metre of pipe.
type Friction interface {
	// Gradient is metres of head lost per metre of pipe at flow q (m3/s) in a pipe of
	// inside diameter d (m).
	Gradient(q, d float64) float64
	Name() string
}

// HazenWilliams is the Hazen-Williams formula with roughness coefficient C: about 130
// for galvanised pivot pipe and 140 to 150 for polyethylene lined or new pipe.
type HazenWilliams struct{ C float64 }

func (h HazenWilliams) Gradient(q, d float64) float64 {
	if q == 0 {
		return 0
	}
	return 10.67 * math.Pow(math.Abs(q), 1.852) / (math.Pow(h.C, 1.852) * math.Pow(d, 4.8704))
}

func (h HazenWilliams) Name() string { return fmt.Sprintf("Hazen-Williams C %g", h.C) }

// Point is the state of the pipe at one outlet.
type Point struct {
	Outlet   int
	Radius   float64
	Flow     float64 // in the pipe just before the outlet takes its share
	Loss     float64 // friction head lost from the pivot point to here, m
	Rise     float64 // ground here above the ground at the pivot point, m
	Pressure float64 // in the pipe at the outlet, Pa
}

// pipeAt is the inside diameter of the pipe at radius r.
func pipeAt(m machine.Machine, r float64) float64 {
	start := 0.0
	for _, s := range m.Spans {
		if r < start+s.Length {
			return s.Pipe
		}
		start += s.Length
	}
	if m.Overhang.Length > 0 {
		return m.Overhang.Pipe
	}
	return m.Spans[len(m.Spans)-1].Pipe
}

// loss is the friction head lost carrying flow q from radius a out to radius b, split at
// the towers so each part uses its own pipe.
func loss(m machine.Machine, f Friction, q, a, b float64) float64 {
	cuts := []float64{a}
	for _, t := range m.Towers() {
		if t > a && t < b {
			cuts = append(cuts, t)
		}
	}
	cuts = append(cuts, b)
	h := 0.0
	for i := 1; i < len(cuts); i++ {
		mid := (cuts[i-1] + cuts[i]) / 2
		h += f.Gradient(q, pipeAt(m, mid)) * (cuts[i] - cuts[i-1])
	}
	return h
}

// Conditions are what the pressure along a lateral depends on besides its outlets.
type Conditions struct {
	Friction Friction
	// EndFlow is carried past the last outlet to an end gun.
	EndFlow float64
	// Elevation is the height of the ground at radius r above the ground at the pivot
	// point, where the lateral is standing; nil for level ground.
	Elevation func(r float64) float64
	// Joint is the minor loss coefficient of the flexible joint and hose at each tower,
	// so a tower costs Joint v^2 / 2g of head; 0 leaves them out.
	Joint float64
}

// jointLoss is the head lost at the towers between radii a and b carrying flow q.
func jointLoss(m machine.Machine, k, q, a, b float64) float64 {
	if k == 0 {
		return 0
	}
	h := 0.0
	for _, t := range m.Towers() {
		if t > a && t <= b {
			d := pipeAt(m, t-1e-9)
			v := 4 * q / (math.Pi * d * d)
			h += k * v * v / (2 * 9.80665)
		}
	}
	return h
}

func (c Conditions) rise(r float64) float64 {
	if c.Elevation == nil {
		return 0
	}
	return c.Elevation(r) - c.Elevation(0)
}

// Lateral works out the pressure at each outlet given the flow each one takes and the
// pressure at the pivot point at the height of the lateral.
func Lateral(m machine.Machine, outlets []machine.Outlet, q []float64, inlet float64, c Conditions) ([]Point, error) {
	if len(q) != len(outlets) {
		return nil, fmt.Errorf("%d flows for %d outlets", len(q), len(outlets))
	}
	if c.Friction == nil {
		return nil, fmt.Errorf("no friction formula")
	}
	carried := c.EndFlow
	for _, v := range q {
		if v < 0 || math.IsNaN(v) {
			return nil, fmt.Errorf("an outlet flow of %v", v)
		}
		carried += v
	}
	points := make([]Point, len(outlets))
	head, r := 0.0, 0.0
	for i, o := range outlets {
		head += loss(m, c.Friction, carried, r, o.Radius) + jointLoss(m, c.Joint, carried, r, o.Radius)
		z := c.rise(o.Radius)
		points[i] = Point{Outlet: o.Number, Radius: o.Radius, Flow: carried, Loss: head, Rise: z, Pressure: inlet - (head+z)*Gamma}
		carried -= q[i]
		r = o.Radius
	}
	return points, nil
}

// InletFor is the pivot pressure that leaves `end` at the last outlet.
func InletFor(m machine.Machine, outlets []machine.Outlet, q []float64, end float64, c Conditions) (float64, error) {
	points, err := Lateral(m, outlets, q, 0, c)
	if err != nil {
		return 0, err
	}
	if len(points) == 0 {
		return end, nil
	}
	return end - points[len(points)-1].Pressure, nil
}

// PipeLoss is the friction head lost carrying a steady flow q over a length of pipe.
func PipeLoss(f Friction, q, d, length float64) float64 { return f.Gradient(q, d) * length }
