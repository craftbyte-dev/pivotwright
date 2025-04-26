// Package towers works out what each drive tower carries and what its wheels do to the
// ground they run on.
//
// A tower carries half of each span it joins, full of water, and the last tower the
// whole overhang too. Its two tyres spread that over the area the inflation pressure
// gives them: a tyre's contact patch presses on the ground a little above its inflation
// pressure, the carcass carrying the rest. Wheel tracks rut where the ground pressure is
// high and the track wet from the lateral passing over it.
package towers

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/machine"
)

const (
	steel = 7850.0 // kg/m3
	water = 998.2  // kg/m3
	g     = 9.80665
	// Wall is the pipe wall assumed for a span: 0.109 in, 12 gauge.
	Wall = 0.0027686
	// Truss is the mass of a span's trusses, rods and braces against its pipe's.
	Truss = 0.6
	// Drop is the mass of one drop hose with its weight, regulator and sprinkler, kg.
	Drop = 2.5
	// Carcass is the ground pressure over the inflation pressure.
	Carcass = 1.15
)

// Tyres are the tyres on every tower.
type Tyres struct {
	Wheels    int     // per tower
	Inflation float64 // Pa
	Width     float64 // section width, m, to give the track's width
}

// Tower is what one tower carries.
type Tower struct {
	Number   int
	Radius   float64
	Load     float64 // N on the tower's wheels
	PerWheel float64 // N
	Pressure float64 // on the ground, Pa
	Patch    float64 // contact area of one tyre, m2
	Share    float64 // of the last tower's speed
}

// spanWeight is a span's weight a metre, full of water, N/m.
func spanWeight(s machine.Span) float64 {
	d := s.Pipe
	pipe := math.Pi * (d + Wall) * Wall * steel
	return g * (pipe*(1+Truss) + math.Pi*d*d/4*water + Drop/s.Spacing)
}

// Engine is the mass of a tower's own drive unit, gearboxes, wheels and frame, kg.
const Engine = 650.0

// Loads works out every tower.
func Loads(m machine.Machine, t Tyres) ([]Tower, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	if t.Wheels < 2 || t.Wheels > 4 {
		return nil, fmt.Errorf("%d wheels on a tower", t.Wheels)
	}
	if !(t.Inflation > 0) {
		return nil, errors.New("the tyres need an inflation pressure")
	}
	radii := m.Towers()
	last := radii[len(radii)-1]
	out := make([]Tower, len(m.Spans))
	for i, s := range m.Spans {
		w := spanWeight(s) * s.Length / 2
		out[i].Load += w
		if i > 0 {
			// the inner half of span i rests on tower i-1; the pivot carries span 0's
			out[i-1].Load += w
		}
	}
	if m.Overhang.Length > 0 {
		out[len(out)-1].Load += spanWeight(m.Overhang) * m.Overhang.Length
	}
	for i := range out {
		tw := &out[i]
		tw.Number, tw.Radius = i+1, radii[i]
		tw.Load += Engine * g
		tw.PerWheel = tw.Load / float64(t.Wheels)
		tw.Pressure = Carcass * t.Inflation
		tw.Patch = tw.PerWheel / tw.Pressure
		tw.Share = radii[i] / last
	}
	return out, nil
}

// Rating is how hard a ground pressure is on a wet wheel track.
func Rating(p float64) string {
	switch {
	case p < 120e3:
		return "light"
	case p < 200e3:
		return "moderate"
	}
	return "heavy"
}

// Track is the length a tower's wheels run in one turn.
func Track(radius float64) float64 { return 2 * math.Pi * radius }
