// Package pattern works out how fast water lands under a moving lateral.
//
// The sprinklers along a lateral overlap into a band as wide as one sprinkler's wetted
// diameter, and the band sweeps round with the lateral. A point at radius r stays under
// it for the band's width over the lateral's speed there, so the average rate it gets is
//
//	I = (Q / A) 2 pi r / w
//
// for system flow Q over area A and wetted width w. The timer does not come into it: a
// slower turn puts on more water over a longer wetting in the same proportion. The rate
// rises with radius, and the outer end of the lateral is where runoff starts.
package pattern

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Shape is how the rate rises and falls as the band passes over a point.
type Shape int

const (
	// Elliptical is the shape of spray plates and rotators: the peak is 4/pi times the
	// average.
	Elliptical Shape = iota
	// Triangular is the shape of a single impact sprinkler: the peak is twice the
	// average.
	Triangular
	// Rectangular is a steady rate for the whole pass, the way bubblers and drag hoses
	// put water straight onto the ground.
	Rectangular
)

func (s Shape) String() string {
	switch s {
	case Elliptical:
		return "elliptical"
	case Triangular:
		return "triangular"
	case Rectangular:
		return "rectangular"
	}
	return fmt.Sprintf("Shape(%d)", int(s))
}

// PeakRatio is the peak rate over the average rate.
func (s Shape) PeakRatio() float64 {
	switch s {
	case Elliptical:
		return 4 / math.Pi
	case Triangular:
		return 2
	}
	return 1
}

// Device is a kind of sprinkler with the wetted diameter it throws at its usual height
// and pressure.
type Device struct {
	Name  string
	Shape Shape
	Throw float64 // wetted diameter, m
}

// Devices are the usual kinds, with typical wetted diameters. A maker's chart for the
// height and pressure in use is better; a machine file can give its own throw.
var Devices = map[string]Device{
	"spray":   {Name: "spray plate", Shape: Elliptical, Throw: 8},
	"rotator": {Name: "rotator", Shape: Elliptical, Throw: 14},
	"impact":  {Name: "impact sprinkler", Shape: Triangular, Throw: 24},
	"lepa":    {Name: "LEPA bubbler", Shape: Rectangular, Throw: 1},
}

// DeviceNames lists the kinds in order.
func DeviceNames() []string {
	out := make([]string, 0, len(Devices))
	for n := range Devices {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Find looks a kind up by name, ignoring case.
func Find(name string) (Device, error) {
	if d, ok := Devices[strings.ToLower(strings.TrimSpace(name))]; ok {
		return d, nil
	}
	return Device{}, fmt.Errorf("no sprinkler kind %q (%s)", name, strings.Join(DeviceNames(), ", "))
}

// Average is the average rate at radius r under a band of width w, for a gross system
// capacity c, the flow per unit area.
func Average(c, r, w float64) float64 { return c * 2 * math.Pi * r / w }

// Pass is the wetting one point gets as the band goes over it.
type Pass struct {
	Shape    Shape
	Duration float64 // seconds the point is wet
	Average  float64 // m/s
	Peak     float64 // m/s
}

// PassAt is the pass at radius r for capacity c, wetted width w and gross depth d.
func PassAt(shape Shape, c, r, w, d float64) (Pass, error) {
	if !(c > 0) || !(r > 0) || !(w > 0) || !(d > 0) {
		return Pass{}, fmt.Errorf("a pass needs a capacity, a radius, a wetted width and a depth above zero")
	}
	avg := Average(c, r, w)
	return Pass{Shape: shape, Duration: d / avg, Average: avg, Peak: avg * shape.PeakRatio()}, nil
}

// Rate is the rate t seconds into the pass, nothing before or after it.
func (p Pass) Rate(t float64) float64 {
	if t < 0 || t > p.Duration {
		return 0
	}
	x := 2*t/p.Duration - 1
	switch p.Shape {
	case Elliptical:
		return p.Peak * math.Sqrt(math.Max(0, 1-x*x))
	case Triangular:
		return p.Peak * (1 - math.Abs(x))
	}
	return p.Peak
}

// Applied is the depth put on by t seconds into the pass.
func (p Pass) Applied(t float64) float64 {
	t = math.Max(0, math.Min(t, p.Duration))
	x := 2*t/p.Duration - 1
	half := p.Duration / 2
	switch p.Shape {
	case Elliptical:
		// the integral of sqrt(1 - x^2) from -1 to x
		return p.Peak * half * (x*math.Sqrt(1-x*x) + math.Asin(x) + math.Pi/2) / 2
	case Triangular:
		if x <= 0 {
			return p.Peak * half * (1 + x) * (1 + x) / 2
		}
		return p.Peak * half * (1 - (1-x)*(1-x)/2)
	}
	return p.Peak * t
}
