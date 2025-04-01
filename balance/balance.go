// Package balance keeps the daily water balance of a crop's root zone, the way FAO 56
// does: the depletion below field capacity grows with the crop's use and shrinks with
// rain and irrigation, and whatever would take it below zero drains away.
//
//	Dr = Dr' - (rain - lost) - irrigation + ETc + drained
//
// The crop uses its full Kc ET0 until the depletion passes the readily available water,
// p of the total; beyond it the use falls off in proportion to the water left.
package balance

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/crop"
)

// Field is a crop on a soil.
type Field struct {
	Crop      crop.Crop
	Available float64 // m of water a metre of soil holds for the crop
	Start     float64 // depletion at planting, m
}

// Day is what one day brings.
type Day struct {
	ET0        float64 // m
	Rain       float64 // m
	Irrigation float64 // net depth that reaches the root zone, m
}

// State is the root zone at the end of a day.
type State struct {
	Day       int // after planting
	Kc        float64
	Ks        float64 // stress coefficient, 1 without stress
	ETc       float64 // what the crop used, m
	Root      float64 // m
	TAW       float64 // total available water, m
	RAW       float64 // readily available water, m
	Effective float64 // rain that counted, m
	Drained   float64 // water that went below the roots, m
	Depletion float64 // m
}

// Stressed reports whether the crop went short that day.
func (s State) Stressed() bool { return s.Ks < 1 }

// Validate reports a field that cannot be balanced.
func (f Field) Validate() error {
	if err := f.Crop.Validate(); err != nil {
		return err
	}
	if !(f.Available > 0 && f.Available < 0.4) {
		return fmt.Errorf("a soil holding %g m of water a metre", f.Available)
	}
	if f.Start < 0 {
		return errors.New("the depletion at planting cannot be below zero")
	}
	return nil
}

// Effective is the share of a day's rain that counts: rain under a fifth of the day's
// ET0 wets the canopy and the surface and is gone again.
func Effective(rain, et0 float64) float64 {
	if rain <= 0 || rain < 0.2*et0 {
		return 0
	}
	return rain
}

// Step moves the root zone on by one day.
func (f Field) Step(prev State, day int, in Day) State {
	c := f.Crop
	s := State{Day: day, Kc: c.Kc(day), Root: c.Root(day)}
	s.TAW = f.Available * s.Root
	etcFull := s.Kc * in.ET0
	s.RAW = c.Depletion(etcFull*1000) * s.TAW
	dr := math.Min(prev.Depletion, s.TAW)
	s.Ks = 1
	if dr > s.RAW && s.TAW > s.RAW {
		s.Ks = math.Max(0, (s.TAW-dr)/(s.TAW-s.RAW))
	}
	s.ETc = s.Ks * etcFull
	s.Effective = Effective(in.Rain, in.ET0)
	dr = dr - s.Effective - in.Irrigation + s.ETc
	if dr < 0 {
		s.Drained = -dr
		dr = 0
	}
	s.Depletion = math.Min(dr, s.TAW)
	return s
}

// Run balances a season, day 0 being planting.
func (f Field) Run(days []Day) ([]State, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	out := make([]State, len(days))
	prev := State{Depletion: f.Start}
	for i, d := range days {
		if d.ET0 < 0 || d.Rain < 0 || d.Irrigation < 0 || math.IsNaN(d.ET0+d.Rain+d.Irrigation) {
			return nil, fmt.Errorf("day %d: ET0 %v, rain %v, irrigation %v", i, d.ET0, d.Rain, d.Irrigation)
		}
		prev = f.Step(prev, i, d)
		out[i] = prev
	}
	return out, nil
}
