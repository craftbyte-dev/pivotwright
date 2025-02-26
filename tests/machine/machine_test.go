package machine_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/machine"
)

// sevenTower is a common quarter section machine: seven 54.9 m (180 ft) spans of 168 mm
// pipe with outlets about 2.9 m apart, and a 25 m overhang.
func sevenTower() machine.Machine {
	m := machine.Machine{Name: "north quarter"}
	for i := 0; i < 7; i++ {
		m.Spans = append(m.Spans, machine.Span{Length: 54.864, Pipe: 0.1617, Spacing: 2.9})
	}
	m.Overhang = machine.Span{Length: 25, Pipe: 0.1, Spacing: 2.9}
	return m
}

func TestTowersAndLength(t *testing.T) {
	m := sevenTower()
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	towers := m.Towers()
	if len(towers) != 7 || math.Abs(towers[6]-384.048) > 1e-9 {
		t.Fatalf("towers %v", towers)
	}
	if math.Abs(m.Length()-409.048) > 1e-9 || m.LastTower() != towers[6] {
		t.Errorf("length %v", m.Length())
	}
	if (machine.Machine{}).LastTower() != 0 {
		t.Error("an empty machine has a tower")
	}
}

func TestOutletsCoverTheLateral(t *testing.T) {
	m := sevenTower()
	outs := m.Outlets()
	// 54.864 / 2.9 rounds to 19 a span, and 25 / 2.9 to 9 on the overhang
	if len(outs) != 7*19+9 {
		t.Fatalf("%d outlets", len(outs))
	}
	if outs[0].Inner != 0 || math.Abs(outs[len(outs)-1].Outer-m.Length()) > 1e-9 {
		t.Errorf("the outlets serve %v to %v", outs[0].Inner, outs[len(outs)-1].Outer)
	}
	total := 0.0
	for i, o := range outs {
		if o.Number != i+1 || o.Radius <= o.Inner || o.Radius >= o.Outer {
			t.Fatalf("outlet %+v", o)
		}
		if i > 0 && o.Inner != outs[i-1].Outer {
			t.Fatalf("a gap between outlets %d and %d", i, i+1)
		}
		total += o.Area()
	}
	if math.Abs(total-m.Area()) > 1e-6*m.Area() {
		t.Errorf("the rings add to %v, the circle is %v", total, m.Area())
	}
	if last := outs[len(outs)-1]; last.Span != 7 {
		t.Errorf("the last outlet is on span %d, not the overhang", last.Span)
	}
	// half a gap in from the pivot
	if gap := 54.864 / 19; math.Abs(outs[0].Radius-gap/2) > 1e-9 || math.Abs(outs[0].Width()-(outs[0].Radius+gap/2)) > 1e-9 {
		t.Errorf("first outlet %+v", outs[0])
	}
}

func TestNoOverhang(t *testing.T) {
	m := sevenTower()
	m.Overhang = machine.Span{}
	outs := m.Outlets()
	if len(outs) != 133 || math.Abs(outs[len(outs)-1].Outer-m.LastTower()) > 1e-9 {
		t.Errorf("%d outlets ending at %v", len(outs), outs[len(outs)-1].Outer)
	}
	if err := m.Validate(); err != nil {
		t.Error(err)
	}
}

func TestValidate(t *testing.T) {
	cases := map[string]func(*machine.Machine){
		"at least one span":           func(m *machine.Machine) { m.Spans = nil },
		"span 2: the length":          func(m *machine.Machine) { m.Spans[1].Length = 0 },
		"span 3: the pipe diameter":   func(m *machine.Machine) { m.Spans[2].Pipe = -1 },
		"span 1: the outlet spacing":  func(m *machine.Machine) { m.Spans[0].Spacing = math.NaN() },
		"do not fit a 54.86 m span":   func(m *machine.Machine) { m.Spans[0].Spacing = 60 },
		"is the diameter in metres":   func(m *machine.Machine) { m.Spans[4].Pipe = 168 },
		"overhang: the pipe diameter": func(m *machine.Machine) { m.Overhang.Pipe = 0 },
	}
	for want, change := range cases {
		m := sevenTower()
		change(&m)
		err := m.Validate()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
}

func TestShortSpanGetsOneOutlet(t *testing.T) {
	m := machine.Machine{Spans: []machine.Span{{Length: 2, Pipe: 0.1, Spacing: 2}}}
	outs := m.Outlets()
	if len(outs) != 1 || outs[0].Radius != 1 || outs[0].Outer != 2 {
		t.Errorf("%+v", outs)
	}
}
