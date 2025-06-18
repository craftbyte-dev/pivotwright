package pump_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/pump"
	"github.com/craftbyte-dev/pivotwright/units"
)

func system(holds bool) pump.System {
	return pump.System{
		Lift: 45, Rise: 3, Riser: 4.5,
		Main: pump.Main{Length: 400, Pipe: 0.2, Friction: hydraulics.HazenWilliams{C: 140}, Fittings: 0.1},
		Flow: 0.05, Inlet: 37 * units.PSI, Holds: holds,
	}
}

func TestTDH(t *testing.T) {
	s := system(true)
	// 37 psi is 26.06 m of head; 400 m of 200 mm pipe at 50 L/s loses 4.47 m, plus a
	// tenth for the fittings
	main := s.Main.Loss(0.05)
	if math.Abs(main-4.92) > 0.01 {
		t.Errorf("main loss %v m", main)
	}
	want := 45 + 3 + 4.5 + main + 37*units.PSI/hydraulics.Gamma
	if math.Abs(s.TDH()-want) > 1e-9 || s.Static() != 52.5 {
		t.Errorf("TDH %v, want %v", s.TDH(), want)
	}
	// an open package wants a quarter of its pressure at half the flow
	open := system(false)
	if h := open.Head(0.025) - open.Static() - open.Main.Loss(0.025); math.Abs(h-37*units.PSI/hydraulics.Gamma/4) > 1e-9 {
		t.Errorf("pivot head at half flow %v", h)
	}
	if (pump.Main{}).Loss(0.05) != 0 {
		t.Error("no main line lost head")
	}
}

func TestOperatingPoint(t *testing.T) {
	c := pump.Curve{Shutoff: 100, Flow: 0.05, Head: 85, Efficiency: 0.78}
	s := system(false)
	p, err := pump.Operating(c, s)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(c.HeadAt(p.Flow)-s.Head(p.Flow)) > 1e-6 {
		t.Errorf("the curves do not meet at %+v", p)
	}
	// the pump gives more than the 81 m the pivot needs, so it runs past the design flow
	if p.Flow <= 0.05 || p.Head >= 85 {
		t.Errorf("%+v", p)
	}
	want := hydraulics.Gamma * p.Flow * p.Head / p.Efficiency
	if math.Abs(p.Power-want) > 1e-6 || p.Efficiency >= 0.78 {
		t.Errorf("power %v", p.Power)
	}
	// a weaker pump falls short of the design flow
	weak := pump.Curve{Shutoff: 80, Flow: 0.05, Head: 70, Efficiency: 0.75}
	q, _ := pump.Operating(weak, s)
	if q.Flow >= 0.05 {
		t.Errorf("a weak pump gave %+v", q)
	}
	if c.EfficiencyAt(0.05) != 0.78 || c.EfficiencyAt(0) != 0 || c.EfficiencyAt(0.11) != 0 {
		t.Error("efficiency curve")
	}
}

func TestRegulatedTakesTheDesignFlow(t *testing.T) {
	c := pump.Curve{Shutoff: 100, Flow: 0.05, Head: 85, Efficiency: 0.78}
	s := system(true)
	p, _ := pump.Operating(c, s)
	if p.Flow != 0.05 || p.Head != 85 || p.Efficiency != 0.78 {
		t.Errorf("%+v", p)
	}
	// short of the head, the regulators open and the flow falls
	weak := pump.Curve{Shutoff: 80, Flow: 0.05, Head: 70, Efficiency: 0.75}
	q, _ := pump.Operating(weak, s)
	if q.Flow >= 0.05 {
		t.Errorf("%+v", q)
	}
}

func TestOperatingRefuses(t *testing.T) {
	s := system(false)
	if _, err := pump.Operating(pump.Curve{Shutoff: 40, Flow: 0.05, Head: 35, Efficiency: 0.7}, s); err == nil || !strings.Contains(err.Error(), "cannot lift the water") {
		t.Errorf("%v", err)
	}
	cases := map[string]pump.Curve{
		"rated flow and head": {Shutoff: 100, Head: 80, Efficiency: 0.7},
		"shutoff head must":   {Shutoff: 70, Flow: 0.05, Head: 80, Efficiency: 0.7},
		"no centrifugal pump": {Shutoff: 200, Flow: 0.05, Head: 80, Efficiency: 0.7},
		"pump efficiency":     {Shutoff: 100, Flow: 0.05, Head: 80, Efficiency: 1},
	}
	for want, c := range cases {
		if _, err := pump.Operating(c, s); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	// with nothing to push against, the pump runs out to the end of its curve, where it
	// does no useful work
	free := pump.System{Main: pump.Main{}, Flow: 0.05}
	p, err := pump.Operating(pump.Curve{Shutoff: 100, Flow: 0.05, Head: 85, Efficiency: 0.7}, free)
	if err != nil || math.Abs(p.Head) > 1e-6 || p.Efficiency != 0 || p.Power != 0 {
		t.Errorf("%+v %v", p, err)
	}
}

// The pivot's own fittings lose head as the square of the flow through them.
func TestPivotFittingsScale(t *testing.T) {
	s := system(true)
	s.Pivot = 2
	bare := system(true)
	if d := s.Head(0.05) - bare.Head(0.05); math.Abs(d-2) > 1e-12 {
		t.Errorf("at the design flow %v", d)
	}
	if d := s.Head(0.025) - bare.Head(0.025); math.Abs(d-0.5) > 1e-12 {
		t.Errorf("at half the flow %v", d)
	}
}
