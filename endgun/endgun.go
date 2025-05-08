// Package endgun works out an end gun: the big sprinkler at the end of the overhang that
// throws water past the lateral into the field's corners, switched on and off as the
// machine turns.
//
// A gun's wetted radius follows the usual fit for large sprinklers, 1.35 sqrt(d h) with
// the bore d in millimetres and the pressure head h in metres, giving metres. Only part of
// that radius adds to the machine's, since the gun is aimed back and its pattern thins
// toward its edge; three quarters is a common allowance.
package endgun

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/geom"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/nozzle"
)

// Gun is an end gun with its nozzle and the pressure it runs at.
type Gun struct {
	Bore     float64 // nozzle bore, m
	Cd       float64 // discharge coefficient of its taper nozzle
	Pressure float64 // at the gun, booster included, Pa
	Reach    float64 // share of the wetted radius added to the machine's
}

// Validate reports a gun that cannot throw.
func (g Gun) Validate() error {
	switch {
	case !(g.Bore > 0.003 && g.Bore < 0.05):
		return fmt.Errorf("a %.1f mm bore is not an end gun nozzle", g.Bore*1000)
	case !(g.Cd > 0.5 && g.Cd <= 1):
		return fmt.Errorf("a discharge coefficient of %g", g.Cd)
	case !(g.Pressure > 0):
		return errors.New("the gun needs pressure to throw")
	case !(g.Reach > 0 && g.Reach <= 1):
		return fmt.Errorf("a reach of %g of the wetted radius", g.Reach)
	}
	return nil
}

// Flow is what the gun passes.
func (g Gun) Flow() float64 { return nozzle.Flow(g.Bore, g.Pressure, g.Cd) }

// Throw is the gun's wetted radius.
func (g Gun) Throw() float64 {
	h := g.Pressure / hydraulics.Gamma
	return 1.35 * math.Sqrt(g.Bore*1000*h)
}

// Added is how far past the end of the lateral the gun waters.
func (g Gun) Added() float64 { return g.Reach * g.Throw() }

// Arc is a stretch of the turn, clockwise from From to To, in compass degrees.
type Arc struct{ From, To float64 }

// Sweep is the degrees the arc covers.
func (a Arc) Sweep() float64 {
	s := a.To - a.From
	if s <= 0 {
		s += 360
	}
	return s
}

// Step is the bearing step the arcs are found at, degrees.
const Step = 0.5

// Arcs are where the gun should run: where at least `cover` of the strip it would water
// lies in the field.
func Arcs(field geom.Polygon, pivot geom.Point, radius, added, cover float64) []Arc {
	n := int(360 / Step)
	on := make([]bool, n)
	for i := range on {
		b := (float64(i) + 0.5) * Step
		in := geom.Within(field.Ray(pivot, b), radius, radius+added)
		on[i] = in >= cover*added
	}
	all := true
	for _, v := range on {
		all = all && v
	}
	if all {
		return []Arc{{0, 360}}
	}
	// start the scan just after a step that is off, so no arc is split at north
	start := 0
	for on[start] {
		start++
	}
	var arcs []Arc
	for k := 1; k <= n; k++ {
		i := (start + k) % n
		if on[i] && (len(arcs) == 0 || !on[(i-1+n)%n]) {
			arcs = append(arcs, Arc{From: float64(i) * Step})
		}
		if on[i] && !on[(i+1)%n] {
			arcs[len(arcs)-1].To = float64(i+1) * Step
		}
	}
	return arcs
}

// Coverage is the ground the gun waters inside the field and the area of the strips it
// throws over, out of the field, while running on the arcs.
func Coverage(field geom.Polygon, pivot geom.Point, radius, added float64, arcs []Arc) (in, out float64) {
	for _, a := range arcs {
		sweep := a.Sweep()
		ring := math.Pi * ((radius+added)*(radius+added) - radius*radius) * sweep / 360
		got := field.AreaInRing(pivot, radius, radius+added, a.From, sweep)
		in += got
		out += ring - got
	}
	return in, out
}

// OnShare is the share of a turn the gun runs.
func OnShare(arcs []Arc) float64 {
	s := 0.0
	for _, a := range arcs {
		s += a.Sweep()
	}
	return s / 360
}

// Within keeps the parts of the arcs that lie on the stretch from `from` clockwise
// through `sweep` degrees, for a machine that sweeps only part of its circle.
func Within(arcs []Arc, from, sweep float64) []Arc {
	if sweep >= 360 {
		return arcs
	}
	rel := func(b float64) float64 { return math.Mod(b-from+720, 360) }
	var out []Arc
	for _, a := range arcs {
		s0 := rel(a.From)
		s1 := s0 + a.Sweep()
		// the arc may wrap past the end of the stretch back into its start
		for _, shift := range []float64{0, -360} {
			lo, hi := math.Max(s0+shift, 0), math.Min(s1+shift, sweep)
			if hi > lo {
				out = append(out, Arc{From: math.Mod(from+lo, 360), To: math.Mod(from+hi, 360)})
			}
		}
	}
	return out
}
