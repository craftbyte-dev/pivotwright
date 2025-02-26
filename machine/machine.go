// Package machine describes a centre pivot: a lateral of pipe spans carried on towers,
// turning about a fixed pivot point, with sprinkler outlets along it and an overhang past
// the last tower.
//
// Lengths are in metres and radii are measured from the pivot point along the lateral.
package machine

import (
	"errors"
	"fmt"
	"math"
)

// Span is one length of pipe between towers, or the overhang past the last tower.
type Span struct {
	Length  float64 // tower to tower
	Pipe    float64 // inside diameter of the pipe
	Spacing float64 // distance between outlets along the span
}

// Machine is a centre pivot lateral.
type Machine struct {
	Name     string
	Spans    []Span
	Overhang Span // Length 0 when there is none
}

// Outlet is one sprinkler position on the lateral.
type Outlet struct {
	Number int     // from 1 at the pivot end
	Span   int     // index into Spans, or len(Spans) for the overhang
	Radius float64 // from the pivot point
	Inner  float64 // radius the ground it serves starts at
	Outer  float64 // radius the ground it serves ends at
}

// Width is the radial width of ground an outlet serves.
func (o Outlet) Width() float64 { return o.Outer - o.Inner }

// Area is the ring of ground an outlet serves in a full turn.
func (o Outlet) Area() float64 { return math.Pi * (o.Outer*o.Outer - o.Inner*o.Inner) }

// Validate reports the first thing about the machine that cannot be built.
func (m Machine) Validate() error {
	if len(m.Spans) == 0 {
		return errors.New("a machine needs at least one span")
	}
	check := func(name string, s Span) error {
		switch {
		case !(s.Length > 0):
			return fmt.Errorf("%s: the length must be above zero", name)
		case !(s.Pipe > 0):
			return fmt.Errorf("%s: the pipe diameter must be above zero", name)
		case !(s.Spacing > 0):
			return fmt.Errorf("%s: the outlet spacing must be above zero", name)
		case s.Spacing > s.Length:
			return fmt.Errorf("%s: outlets %.2f m apart do not fit a %.2f m span", name, s.Spacing, s.Length)
		case s.Pipe > 0.5:
			return fmt.Errorf("%s: a %.0f mm pipe is not a pivot span; is the diameter in metres?", name, s.Pipe*1000)
		}
		return nil
	}
	for i, s := range m.Spans {
		if err := check(fmt.Sprintf("span %d", i+1), s); err != nil {
			return err
		}
	}
	if m.Overhang.Length > 0 {
		return check("overhang", m.Overhang)
	}
	return nil
}

// Towers are the radii of the drive towers, the last one carrying the overhang.
func (m Machine) Towers() []float64 {
	out := make([]float64, len(m.Spans))
	r := 0.0
	for i, s := range m.Spans {
		r += s.Length
		out[i] = r
	}
	return out
}

// LastTower is the radius of the outermost tower.
func (m Machine) LastTower() float64 {
	t := m.Towers()
	if len(t) == 0 {
		return 0
	}
	return t[len(t)-1]
}

// Length is the radius of the end of the lateral, overhang included.
func (m Machine) Length() float64 { return m.LastTower() + m.Overhang.Length }

// segments are the spans and then the overhang, if there is one.
func (m Machine) segments() []Span {
	all := append([]Span(nil), m.Spans...)
	if m.Overhang.Length > 0 {
		all = append(all, m.Overhang)
	}
	return all
}

// Outlets places sprinklers evenly along each span, as near the span's spacing as a whole
// number allows, half a gap in from each tower. Each outlet serves the ground half way to
// its neighbours; the first serves from the pivot point and the last to the end of the
// lateral.
func (m Machine) Outlets() []Outlet {
	var out []Outlet
	start := 0.0
	for i, s := range m.segments() {
		n := int(math.Max(1, math.Round(s.Length/s.Spacing)))
		gap := s.Length / float64(n)
		for k := 0; k < n; k++ {
			out = append(out, Outlet{Number: len(out) + 1, Span: i, Radius: start + (float64(k)+0.5)*gap})
		}
		start += s.Length
	}
	for i := range out {
		if i == 0 {
			out[i].Inner = 0
		} else {
			out[i].Inner = (out[i-1].Radius + out[i].Radius) / 2
		}
		if i == len(out)-1 {
			out[i].Outer = start
		} else {
			out[i].Outer = (out[i].Radius + out[i+1].Radius) / 2
		}
	}
	return out
}

// Area is the ground a full turn waters out to the end of the lateral.
func (m Machine) Area() float64 {
	r := m.Length()
	return math.Pi * r * r
}
