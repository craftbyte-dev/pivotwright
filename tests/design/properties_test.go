package design_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/units"
)

// randomMachine is a machine of 2 to 10 spans with pipe stepping down outward, and a
// flow between 4 and 9 gpm an acre.
func randomMachine(r *rand.Rand) (machine.Machine, design.Spec) {
	pipes := []float64{0.247, 0.212, 0.1627, 0.1468, 0.1357}
	m := machine.Machine{}
	n := 2 + r.Intn(9)
	p := r.Intn(2)
	for i := 0; i < n; i++ {
		if i > 0 && r.Intn(3) == 0 && p < len(pipes)-1 {
			p++
		}
		m.Spans = append(m.Spans, machine.Span{Length: 40 + r.Float64()*25, Pipe: pipes[p], Spacing: 1.4 + r.Float64()*1.5})
	}
	if r.Intn(2) == 0 {
		m.Overhang = machine.Span{Length: 10 + r.Float64()*15, Pipe: 0.1088, Spacing: 1.45}
	}
	perAcre := (4 + r.Float64()*5) * units.Gallon / 60 / units.Acre
	s := design.Spec{
		Flow:       perAcre * m.Area(),
		End:        (15 + r.Float64()*20) * units.PSI,
		Drop:       r.Float64() * 3,
		Catalog:    nozzle.Plain,
		Conditions: hydraulics.Conditions{Friction: hydraulics.HazenWilliams{C: 130}},
	}
	if r.Intn(2) == 0 {
		s.Regulator = nozzle.Settings[1+r.Intn(3)] * units.PSI
	}
	if r.Intn(3) == 0 {
		s.Conditions.Elevation = hydraulics.Slope((r.Float64() - 0.5) * 0.04)
	}
	return m, s
}

func TestRandomPackages(t *testing.T) {
	r := rand.New(rand.NewSource(2025))
	designed := 0
	for trial := 0; trial < 60; trial++ {
		m, s := randomMachine(r)
		p, err := design.Design(m, s)
		if err != nil {
			// a flow beyond the largest nozzle at a low setting is a fair refusal
			continue
		}
		designed++
		if math.Abs(p.Flow-s.Flow)/s.Flow > 0.02 {
			t.Errorf("trial %d: %v m3/s for %v", trial, p.Flow, s.Flow)
		}
		last := p.Sprinklers[len(p.Sprinklers)-1]
		// an open package's last pass leaves the end a few pascals off, a thousandth of
		// a psi
		if math.Abs(last.Pipe-s.End) > 0.01*units.PSI {
			t.Errorf("trial %d: end pressure %v for %v", trial, last.Pipe, s.End)
		}
		if p.Inlet < s.End-1 && s.Conditions.Elevation == nil {
			t.Errorf("trial %d: the pivot needs %v for %v at the end", trial, p.Inlet, s.End)
		}
		carry := 0.0
		for _, sp := range p.Sprinklers {
			if sp.Plugged {
				carry += sp.Want
				continue
			}
			want := sp.Want + carry
			carry = 0
			// near the pivot the sizes step a long way in flow, #3 to #3.5 by 36
			// percent; from #10 out a step is under a tenth, so a nozzle is within half
			// of one of its share, and a little for the pressure an open package drifts by
			if sp.Size.Number < 10 {
				continue
			}
			if r := sp.Flow / want; r < 0.9 || r > 1.1 {
				t.Errorf("trial %d outlet %d: %.3f of its share", trial, sp.Number, r)
				break
			}
		}
		// an open package passes more water at a higher pivot pressure
		if s.Regulator == 0 {
			more, _ := p.Run(m, p.Inlet*1.2, s.Conditions)
			if more.Flow <= p.Flow {
				t.Errorf("trial %d: 20 percent more pressure gave %v against %v", trial, more.Flow, p.Flow)
			}
		}
	}
	if designed < 40 {
		t.Errorf("only %d of 60 random machines designed", designed)
	}
}
