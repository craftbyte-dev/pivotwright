// Package design chooses a sprinkler package for a pivot: a nozzle for every outlet so
// that each waters its ring of ground to the same depth.
//
// An outlet's ring grows with its radius, so the outlets near the end of the lateral need
// many times the flow of those near the pivot. The pressure at each nozzle depends on
// the friction in the pipe, which depends on what every outlet further out takes, so the
// package is worked out again until the nozzle sizes stop changing.
package design

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Spec is what a sprinkler package is designed to.
type Spec struct {
	Flow       float64 // system flow on the lateral, m3/s, end gun not included
	End        float64 // pipe pressure wanted at the last outlet, Pa
	Regulator  float64 // nominal regulator pressure; 0 for an unregulated package
	Drop       float64 // nozzle height below the pipe, m; the water gains this head
	Catalog    nozzle.Catalog
	Conditions hydraulics.Conditions
}

// Sprinkler is one outlet with the nozzle chosen for it and how it runs.
type Sprinkler struct {
	machine.Outlet
	Want       float64 // flow its ring needs for an even depth
	Plugged    bool    // too little to nozzle; its share goes to the next outlet out
	Size       nozzle.Size
	Pipe       float64 // pressure in the pipe at the outlet
	Nozzle     float64 // pressure at the nozzle
	Regulating bool
	Flow       float64
}

// Package is a nozzle for every outlet and the pivot pressure it runs at.
type Package struct {
	Spec       Spec
	Sprinklers []Sprinkler
	Inlet      float64 // pivot pressure that gives Spec.End at the last outlet
	Flow       float64 // what the nozzles pass at that pressure
}

// iterations bounds the redesign loop; a package settles in three or four.
const iterations = 25

// Design works out a package for the machine.
func Design(m machine.Machine, s Spec) (Package, error) {
	if err := m.Validate(); err != nil {
		return Package{}, err
	}
	if !(s.Flow > 0) {
		return Package{}, fmt.Errorf("the system flow must be above zero")
	}
	if !(s.End > 0) {
		return Package{}, fmt.Errorf("the end pressure must be above zero")
	}
	outs := m.Outlets()
	area := m.Area()
	spr := make([]Sprinkler, len(outs))
	q := make([]float64, len(outs))
	for i, o := range outs {
		spr[i] = Sprinkler{Outlet: o, Want: s.Flow * o.Area() / area}
		q[i] = spr[i].Want
	}
	smallest := s.Catalog.Sizes()
	if len(smallest) == 0 {
		return Package{}, fmt.Errorf("the %s catalog has no sizes", s.Catalog.Name)
	}
	var inlet float64
	for it := 0; it < iterations; it++ {
		var err error
		inlet, err = hydraulics.InletFor(m, outs, q, s.End, s.Conditions)
		if err != nil {
			return Package{}, err
		}
		points, err := hydraulics.Lateral(m, outs, q, inlet, s.Conditions)
		if err != nil {
			return Package{}, err
		}
		changed := false
		carry := 0.0
		next := make([]float64, len(q))
		for i := range spr {
			sp := &spr[i]
			sp.Pipe = points[i].Pressure
			sp.Nozzle, sp.Regulating = s.atNozzle(sp.Pipe)
			need := sp.Want + carry
			// below three quarters of the smallest nozzle Pick refuses, so the outlet is
			// plugged and its share carried out to the next
			if need < smallest[0].Flow(sp.Nozzle)*0.75 && i < len(spr)-1 {
				changed = changed || !sp.Plugged
				sp.Plugged, sp.Size, sp.Flow = true, nozzle.Size{}, 0
				carry = need
				continue
			}
			carry = 0
			size, err := s.Catalog.Pick(need, sp.Nozzle)
			if err != nil {
				return Package{}, fmt.Errorf("outlet %d at %s: %v", sp.Number, units.Format(sp.Radius, units.Length, "m", 1), err)
			}
			changed = changed || sp.Plugged || size.Number != sp.Size.Number
			sp.Plugged, sp.Size = false, size
			sp.Flow = size.Flow(sp.Nozzle)
			next[i] = sp.Flow
		}
		q = next
		if !changed && it > 0 {
			break
		}
	}
	p := Package{Spec: s, Sprinklers: spr, Inlet: inlet}
	return p.Run(m, inlet, s.Conditions)
}

// atNozzle is the pressure at the nozzle for a pressure in the pipe above it.
func (s Spec) atNozzle(pipe float64) (float64, bool) {
	p := pipe + s.Drop*hydraulics.Gamma
	if s.Regulator > 0 {
		return nozzle.NewRegulator(s.Regulator).Outlet(p)
	}
	return math.Max(p, 0), false
}

// Run works out what the package's nozzles pass at a pivot pressure and under the given
// conditions, which may differ from those it was designed for: another end gun, or the
// lateral standing on a slope.
func (p Package) Run(m machine.Machine, inlet float64, c hydraulics.Conditions) (Package, error) {
	outs, q := p.lines()
	run := Package{Spec: p.Spec, Inlet: inlet, Sprinklers: append([]Sprinkler(nil), p.Sprinklers...)}
	run.Spec.Conditions = c
	for it := 0; it < 200; it++ {
		points, err := hydraulics.Lateral(m, outs, q, inlet, c)
		if err != nil {
			return Package{}, err
		}
		worst := 0.0
		for i := range run.Sprinklers {
			sp := &run.Sprinklers[i]
			sp.Pipe = points[i].Pressure
			sp.Nozzle, sp.Regulating = p.Spec.atNozzle(sp.Pipe)
			f := 0.0
			if !sp.Plugged {
				f = sp.Size.Flow(sp.Nozzle)
			}
			worst = math.Max(worst, math.Abs(f-q[i]))
			// half steps keep an unregulated package from swinging between too much
			// flow and too little pressure
			q[i] = (q[i] + f) / 2
			sp.Flow = f
		}
		if worst < 1e-12 {
			break
		}
	}
	run.Flow = 0
	for _, sp := range run.Sprinklers {
		run.Flow += sp.Flow
	}
	return run, nil
}

// lines are the package's outlets and the flow each passes, as the hydraulics take them.
func (p Package) lines() ([]machine.Outlet, []float64) {
	outs := make([]machine.Outlet, len(p.Sprinklers))
	q := make([]float64, len(p.Sprinklers))
	for i, sp := range p.Sprinklers {
		outs[i] = sp.Outlet
		q[i] = sp.Flow
	}
	return outs, q
}

// Points is the state of the pipe at each outlet as the package runs.
func (p Package) Points(m machine.Machine) ([]hydraulics.Point, error) {
	outs, q := p.lines()
	return hydraulics.Lateral(m, outs, q, p.Inlet, p.Spec.Conditions)
}
