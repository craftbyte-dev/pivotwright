package capacity_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/capacity"
	"github.com/craftbyte-dev/pivotwright/units"
)

// 800 gpm on 129.9 acres, 85 percent efficient, 22 hours a day, against 8 mm a day.
func quarter() capacity.Check {
	return capacity.Check{Flow: 800 * units.Gallon / 60, Area: 129.9 * units.Acre, Efficiency: 0.85, Hours: 22, Peak: 0.008}
}

func TestCapacity(t *testing.T) {
	c := quarter()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	// 800 gpm a day over 129.9 ac is 0.327 in, 8.30 mm
	if g := c.Gross() * 1000; math.Abs(g-8.30) > 0.01 {
		t.Errorf("gross %v mm", g)
	}
	// net 8.30 x 0.85 x 22/24 = 6.47 mm, 1.53 mm a day short
	if n := c.Net() * 1000; math.Abs(n-6.47) > 0.01 {
		t.Errorf("net %v mm", n)
	}
	if m := c.Margin() * 1000; math.Abs(m+1.53) > 0.01 {
		t.Errorf("margin %v mm", m)
	}
	// it takes 800 x 8 / 6.4636 = 990 gpm to keep up, and 27 hours a day at 800
	if q := units.In(c.FlowNeeded(), units.Flow, "gpm"); math.Abs(q-990.2) > 0.1 {
		t.Errorf("flow needed %v gpm", q)
	}
	if h := c.HoursNeeded(); math.Abs(h-27.2) > 0.1 {
		t.Errorf("hours needed %v", h)
	}
	// 75 mm of readily available water lasts 49 days at that shortfall
	if d := c.Lasts(0.075); math.Abs(d-49.0) > 0.5 {
		t.Errorf("lasts %v days", d)
	}
	if s := c.Spell(10) * 1000; math.Abs(s-15.3) > 0.1 {
		t.Errorf("a ten day spell %v mm", s)
	}
}

func TestKeepingUp(t *testing.T) {
	c := quarter()
	c.Peak = 0.006
	if c.Margin() <= 0 || !math.IsInf(c.Lasts(0.05), 1) || c.Spell(30) != 0 || c.HoursNeeded() >= 22 {
		t.Errorf("%+v margin %v", c, c.Margin())
	}
	// the flow it needs gives it no margin at all
	c.Flow = c.FlowNeeded()
	if math.Abs(c.Margin()) > 1e-15 || math.Abs(c.HoursNeeded()-c.Hours) > 1e-9 {
		t.Errorf("margin %v at the flow needed", c.Margin())
	}
}

func TestValidate(t *testing.T) {
	cases := map[string]func(*capacity.Check){
		"flow and the area": func(c *capacity.Check) { c.Area = 0 },
		"efficiency":        func(c *capacity.Check) { c.Efficiency = 0 },
		"hours a day":       func(c *capacity.Check) { c.Hours = 25 },
		"peak use":          func(c *capacity.Check) { c.Peak = 0.05 },
	}
	for want, change := range cases {
		c := quarter()
		change(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
