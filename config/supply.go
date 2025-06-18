package config

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/pump"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Supply is the pump and the line that feed the pivot.
type Supply struct {
	Given  bool
	System pump.System // without the design flow and inlet, which the package gives
	Curve  pump.Curve
	Motor  float64 // motor efficiency
	Price  float64 // per kWh, in whatever money the farm counts in
}

type rawMain struct {
	Length   string       `json:"length"`
	Pipe     string       `json:"pipe"`
	Friction *rawFriction `json:"friction"`
	Fittings float64      `json:"fittings"`
}

type rawPump struct {
	Shutoff    string  `json:"shutoff"`
	Flow       string  `json:"flow"`
	Head       string  `json:"head"`
	Efficiency float64 `json:"efficiency"`
}

type rawSupply struct {
	Lift  string   `json:"lift"`
	Rise  string   `json:"rise"`
	Riser string   `json:"riser"`
	Pivot string   `json:"pivotLoss"`
	Main  *rawMain `json:"main"`
	Pump  *rawPump `json:"pump"`
	Motor float64  `json:"motor"`
	Price float64  `json:"price"`
}

func supply(r *rawSupply) (Supply, error) {
	s := Supply{Motor: 0.92}
	if r == nil {
		return s, nil
	}
	s.Given = true
	var err error
	if s.System.Lift, err = quantity("supply.lift", r.Lift, units.Length, false); err != nil {
		return s, err
	}
	if r.Rise != "" {
		if s.System.Rise, err = units.Parse(r.Rise, units.Length); err != nil {
			return s, fmt.Errorf("supply.rise: %v", err)
		}
	}
	s.System.Riser = 4
	if r.Riser != "" {
		if s.System.Riser, err = quantity("supply.riser", r.Riser, units.Length, true); err != nil {
			return s, err
		}
	}
	if r.Pivot != "" {
		loss, err := quantity("supply.pivotLoss", r.Pivot, units.Pressure, true)
		if err != nil {
			return s, err
		}
		if loss > 100e3 {
			return s, fmt.Errorf("supply.pivotLoss: %s is more than fittings lose", r.Pivot)
		}
		s.System.Pivot = loss / hydraulics.Gamma
	}
	if m := r.Main; m != nil {
		main := &s.System.Main
		if main.Length, err = quantity("supply.main.length", m.Length, units.Length, true); err != nil {
			return s, err
		}
		if main.Pipe, err = quantity("supply.main.pipe", m.Pipe, units.Length, true); err != nil {
			return s, err
		}
		if !(main.Pipe > 0.02 && main.Pipe < 1.5) {
			return s, fmt.Errorf("supply.main.pipe: %s is not the bore of a main", m.Pipe)
		}
		if main.Friction, err = friction(m.Friction); err != nil {
			return s, fmt.Errorf("supply.main: %v", err)
		}
		if m.Fittings < 0 || m.Fittings > 2 {
			return s, fmt.Errorf("supply.main.fittings: %g is not a share of the pipe's friction", m.Fittings)
		}
		main.Fittings = m.Fittings
	}
	if p := r.Pump; p != nil {
		c := &s.Curve
		if c.Shutoff, err = quantity("supply.pump.shutoff", p.Shutoff, units.Length, true); err != nil {
			return s, err
		}
		if c.Flow, err = quantity("supply.pump.flow", p.Flow, units.Flow, true); err != nil {
			return s, err
		}
		if c.Head, err = quantity("supply.pump.head", p.Head, units.Length, true); err != nil {
			return s, err
		}
		c.Efficiency = p.Efficiency
		if c.Efficiency == 0 {
			c.Efficiency = 0.75
		}
		if err := c.Validate(); err != nil {
			return s, fmt.Errorf("supply.pump: %v", err)
		}
	}
	if r.Motor != 0 {
		if !(r.Motor > 0.5 && r.Motor <= 1) {
			return s, fmt.Errorf("supply.motor: %g is not a motor efficiency", r.Motor)
		}
		s.Motor = r.Motor
	}
	if r.Price < 0 {
		return s, errors.New("supply.price: cannot be below zero")
	}
	s.Price = r.Price
	return s, nil
}
