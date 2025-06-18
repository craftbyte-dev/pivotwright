// Package pump works out the head a pivot's pump must give and where a pump runs on its
// curve.
//
// The total dynamic head is the pressure the pivot wants at the top of its riser, turned
// to head, plus the riser, the rise from the pump to the pivot point, the lift from the
// water to the pump, and the friction in the main line between them. A centrifugal pump's
// head falls as its flow rises, close to a parabola from its shutoff head; it runs where
// that curve crosses the system's.
package pump

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
)

// Main is the supply line from the pump to the pivot.
type Main struct {
	Length   float64
	Pipe     float64 // inside diameter
	Friction hydraulics.Friction
	Fittings float64 // minor losses as a share of the pipe's friction
}

// Loss is the friction head lost in the main at flow q.
func (m Main) Loss(q float64) float64 {
	if m.Length == 0 {
		return 0
	}
	return hydraulics.PipeLoss(m.Friction, q, m.Pipe, m.Length) * (1 + m.Fittings)
}

// System is what the pump works against.
type System struct {
	Lift  float64 // from the water surface to the pump outlet, m
	Rise  float64 // ground at the pivot point above the pump outlet, m
	Riser float64 // pivot point ground to the lateral, m
	// Pivot is the head lost in the pivot's own elbow, swivel and riser fittings at the
	// design flow, m; it grows as the square of the flow.
	Pivot float64
	Main  Main
	Flow  float64 // design flow, m3/s
	Inlet float64 // pivot pressure at the lateral for the design flow, Pa
	Holds bool    // the package holds its flow whatever the pressure, as regulators do
}

// Static is the head the pump gives before any water moves.
func (s System) Static() float64 { return s.Lift + s.Rise + s.Riser }

// TDH is the total dynamic head at the design flow.
func (s System) TDH() float64 { return s.Head(s.Flow) }

// Head is the head the system wants to pass flow q: with an open package the pivot's
// pressure rises as the square of the flow through it.
func (s System) Head(q float64) float64 {
	pivot := s.Inlet / hydraulics.Gamma
	if !s.Holds && s.Flow > 0 {
		pivot *= (q / s.Flow) * (q / s.Flow)
	}
	fittings := 0.0
	if s.Flow > 0 {
		fittings = s.Pivot * (q / s.Flow) * (q / s.Flow)
	}
	return s.Static() + s.Main.Loss(q) + fittings + pivot
}

// Curve is a pump's head against its flow, as a parabola through its shutoff head and its
// rated point, with the efficiency at the rated point.
type Curve struct {
	Shutoff    float64 // head at no flow, m
	Flow       float64 // rated flow, m3/s
	Head       float64 // head at the rated flow, m
	Efficiency float64 // at the rated point
}

// Validate reports a curve that cannot be.
func (c Curve) Validate() error {
	switch {
	case !(c.Flow > 0) || !(c.Head > 0):
		return errors.New("the rated flow and head must be above zero")
	case !(c.Shutoff > c.Head):
		return fmt.Errorf("the shutoff head must be above the rated head")
	case c.Shutoff > 1.6*c.Head:
		return fmt.Errorf("a shutoff head %.0f%% above the rated head is no centrifugal pump", (c.Shutoff/c.Head-1)*100)
	case !(c.Efficiency > 0.2 && c.Efficiency < 0.95):
		return fmt.Errorf("a pump efficiency of %g", c.Efficiency)
	}
	return nil
}

// HeadAt is the pump's head at flow q.
func (c Curve) HeadAt(q float64) float64 {
	k := (c.Shutoff - c.Head) / (c.Flow * c.Flow)
	return c.Shutoff - k*q*q
}

// EfficiencyAt falls away either side of the rated flow, as a parabola reaching zero at no
// flow and at twice the rated flow.
func (c Curve) EfficiencyAt(q float64) float64 {
	x := q / c.Flow
	return math.Max(0, c.Efficiency*x*(2-x))
}

// Point is where the pump runs.
type Point struct {
	Flow       float64
	Head       float64
	Efficiency float64
	Power      float64 // at the pump shaft, W
}

// Operating finds where the pump runs. A package that holds its flow takes the design
// flow at whatever head the pump gives there, burning what is over in its regulators;
// short of the head it needs, the regulators open and the package behaves as an open
// one, so the pump runs where its curve crosses the system's.
func Operating(c Curve, s System) (Point, error) {
	if err := c.Validate(); err != nil {
		return Point{}, err
	}
	if s.Holds && c.HeadAt(s.Flow) >= s.TDH() {
		p := Point{Flow: s.Flow, Head: c.HeadAt(s.Flow), Efficiency: c.EfficiencyAt(s.Flow)}
		p.Power = Power(p.Flow, p.Head, p.Efficiency)
		return p, nil
	}
	s.Holds = false
	f := func(q float64) float64 { return c.HeadAt(q) - s.Head(q) }
	if f(0) <= 0 {
		return Point{}, fmt.Errorf("the pump's %.1f m at shutoff cannot lift the water %.1f m", c.Shutoff, s.Static())
	}
	// the pump's head reaches zero at sqrt(H0 / k), and the system's never goes below
	// zero, so the curves cross by then
	lo, hi := 0.0, c.Flow*math.Sqrt(c.Shutoff/(c.Shutoff-c.Head))
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if f(mid) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	q := (lo + hi) / 2
	p := Point{Flow: q, Head: c.HeadAt(q), Efficiency: c.EfficiencyAt(q)}
	if p.Efficiency > 0 {
		p.Power = Power(q, p.Head, p.Efficiency)
	}
	return p, nil
}

// Power is the shaft power to pass flow q against head h at efficiency eff, W.
func Power(q, h, eff float64) float64 { return hydraulics.Gamma * q * h / eff }
