package design_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/units"
)

func psi(v float64) float64 { return v * units.PSI }

func sevenTower() machine.Machine {
	m := machine.Machine{Name: "north quarter"}
	for i := 0; i < 7; i++ {
		m.Spans = append(m.Spans, machine.Span{Length: 54.864, Pipe: 0.1617, Spacing: 2.9})
	}
	m.Overhang = machine.Span{Length: 25, Pipe: 0.1, Spacing: 2.9}
	return m
}

func spec(regulator float64) design.Spec {
	return design.Spec{
		Flow:       0.05,
		End:        psi(25),
		Regulator:  regulator,
		Drop:       2.5,
		Catalog:    nozzle.Plain,
		Conditions: hydraulics.Conditions{Friction: hydraulics.HazenWilliams{C: 130}},
	}
}

func TestRegulatedPackage(t *testing.T) {
	m := sevenTower()
	p, err := design.Design(m, spec(psi(15)))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(p.Flow-0.05)/0.05 > 0.02 {
		t.Errorf("the package passes %v m3/s, wanted 0.05", p.Flow)
	}
	last := p.Sprinklers[len(p.Sprinklers)-1]
	if math.Abs(last.Pipe-psi(25)) > 1 {
		t.Errorf("end pressure %v psi", units.In(last.Pipe, units.Pressure, "psi"))
	}
	if p.Inlet <= psi(25) {
		t.Errorf("inlet %v below the end", p.Inlet)
	}
	plugged := 0
	prev := 0.0
	for _, sp := range p.Sprinklers {
		if sp.Plugged {
			plugged++
			if sp.Flow != 0 {
				t.Errorf("plugged outlet %d passes %v", sp.Number, sp.Flow)
			}
			continue
		}
		if !sp.Regulating || sp.Nozzle != psi(15) {
			t.Errorf("outlet %d is not held at 15 psi: %v", sp.Number, sp.Nozzle)
		}
		// on each span the sizes only grow outwards; the overhang's own spacing can
		// step them back
		if sp.Span < 7 && sp.Size.Number+1 < prev {
			t.Errorf("outlet %d has %v after %v", sp.Number, sp.Size, prev)
		}
		prev = sp.Size.Number
	}
	if plugged == 0 || p.Sprinklers[0].Plugged == false {
		t.Errorf("the first outlets want so little they should be plugged; %d were", plugged)
	}
	// each nozzle's flow is within a size of what its ring wants, carried shares aside
	for i, sp := range p.Sprinklers[20:] {
		if sp.Plugged || p.Sprinklers[20+i-1].Plugged {
			continue
		}
		if r := sp.Flow / sp.Want; r < 0.9 || r > 1.1 {
			t.Errorf("outlet %d passes %.3f of its share", sp.Number, r)
		}
	}
}

func TestRunAtTheDesignPressureChangesNothing(t *testing.T) {
	m := sevenTower()
	p, _ := design.Design(m, spec(psi(15)))
	again, err := p.Run(m, p.Inlet, p.Spec.Conditions)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(again.Flow-p.Flow) > 1e-12 {
		t.Errorf("flow %v then %v", p.Flow, again.Flow)
	}
}

func TestUnregulatedPackageFollowsThePressure(t *testing.T) {
	m := sevenTower()
	p, err := design.Design(m, spec(0))
	if err != nil {
		t.Fatal(err)
	}
	for _, sp := range p.Sprinklers {
		if sp.Regulating {
			t.Fatal("an unregulated package regulates")
		}
	}
	if math.Abs(p.Flow-0.05)/0.05 > 0.02 {
		t.Errorf("flow %v", p.Flow)
	}
	more, _ := p.Run(m, p.Inlet+psi(10), p.Spec.Conditions)
	if more.Flow <= p.Flow*1.05 {
		t.Errorf("10 psi more gave %v against %v", more.Flow, p.Flow)
	}
	// regulators hold the flow when the pivot pressure rises
	reg, _ := design.Design(m, spec(psi(15)))
	held, _ := reg.Run(m, reg.Inlet+psi(10), reg.Spec.Conditions)
	if math.Abs(held.Flow-reg.Flow) > 1e-9 {
		t.Errorf("regulated flow moved from %v to %v", reg.Flow, held.Flow)
	}
}

func TestDesignRefuses(t *testing.T) {
	m := sevenTower()
	cases := map[string]func(*design.Spec, *machine.Machine){
		"system flow":         func(s *design.Spec, _ *machine.Machine) { s.Flow = 0 },
		"end pressure":        func(s *design.Spec, _ *machine.Machine) { s.End = -1 },
		"at least one span":   func(_ *design.Spec, m *machine.Machine) { m.Spans = nil },
		"has no sizes":        func(s *design.Spec, _ *machine.Machine) { s.Catalog.Max = 1 },
		"beyond the largest":  func(s *design.Spec, _ *machine.Machine) { s.Flow = 1 },
		"no friction formula": func(s *design.Spec, _ *machine.Machine) { s.Conditions.Friction = nil },
		// worked by hand: outlet 12 sits at 11.5 gaps of 2.888 m, and its ring is 0.1146
		// percent of the circle, so 1 m3/s gives it 18.17 gpm
		"outlet 12 at 33.2 m: 18.17 gpm": func(s *design.Spec, _ *machine.Machine) { s.Flow = 1 },
	}
	for want, change := range cases {
		s, mm := spec(psi(15)), m
		mm.Spans = append([]machine.Span(nil), m.Spans...)
		change(&s, &mm)
		_, err := design.Design(mm, s)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
