package application_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/application"
	"github.com/craftbyte-dev/pivotwright/units"
)

// quarter is 800 gpm on a 1342 ft machine whose last tower, at 1260 ft, runs 9 ft/min.
func quarter() application.Machine {
	r := 1342 * units.Foot
	return application.Machine{
		Flow:      800 * units.Gallon / 60,
		Area:      math.Pi * r * r,
		LastTower: 1260 * units.Foot,
		Speed:     9 * units.Foot / 60,
	}
}

func TestTurnAndDepth(t *testing.T) {
	m := quarter()
	// 2 pi 1260 ft at 9 ft/min is 879.6 minutes, 14.66 hours
	if h := m.Turn(100) / 3600; math.Abs(h-14.66) > 0.01 {
		t.Errorf("full speed turn %v h", h)
	}
	if r := m.Turn(25) / m.Turn(100); math.Abs(r-4) > 1e-12 {
		t.Errorf("a quarter timer takes %v times as long", r)
	}
	// 800 gpm for 14.66 h over 129.9 ac: 703,700 gal is 0.200 in
	if d := units.In(m.Least(), units.Depth, "in"); math.Abs(d-0.1995) > 0.001 {
		t.Errorf("least depth %v in", d)
	}
	// a day's running puts on 800 gpm x 1440 min over 129.9 ac, 0.327 in
	if d := units.In(m.Daily(), units.Depth, "in"); math.Abs(d-0.3266) > 0.001 {
		t.Errorf("daily %v in", d)
	}
}

func TestTimerFor(t *testing.T) {
	m := quarter()
	timer, err := m.TimerFor(m.Depth(40))
	if err != nil || math.Abs(timer-40) > 1e-9 {
		t.Errorf("timer %v, %v", timer, err)
	}
	if timer, err := m.TimerFor(m.Least()); err != nil || timer != 100 {
		t.Errorf("full speed: %v %v", timer, err)
	}
	if _, err := m.TimerFor(m.Least() / 2); err == nil || !strings.Contains(err.Error(), "cannot be applied in one turn") {
		t.Errorf("half the least depth: %v", err)
	}
	if _, err := m.TimerFor(0); err == nil {
		t.Error("no depth")
	}
	bad := m
	bad.Speed = 0
	if _, err := bad.TimerFor(0.01); err == nil {
		t.Error("no speed")
	}
}

func TestChart(t *testing.T) {
	m := quarter()
	rows, err := m.Chart(application.Settings)
	if err != nil || len(rows) != len(application.Settings) {
		t.Fatal(rows, err)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].Depth <= rows[i-1].Depth || rows[i].Turn <= rows[i-1].Turn {
			t.Fatalf("row %d does not put on more than row %d", i, i-1)
		}
	}
	if _, err := m.Chart([]float64{120}); err == nil {
		t.Error("a timer above 100 percent")
	}
	if _, err := m.Chart([]float64{0}); err == nil {
		t.Error("a timer of nothing")
	}
}

func TestValidate(t *testing.T) {
	for want, change := range map[string]func(*application.Machine){
		"flow":       func(m *application.Machine) { m.Flow = 0 },
		"area":       func(m *application.Machine) { m.Area = math.NaN() },
		"last tower": func(m *application.Machine) { m.LastTower = -1 },
		"speed":      func(m *application.Machine) { m.Speed = 0 },
	} {
		m := quarter()
		change(&m)
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
		if _, err := m.Chart([]float64{50}); err == nil {
			t.Errorf("%s: a chart was drawn", want)
		}
	}
}

func TestPartCircle(t *testing.T) {
	full := quarter()
	part := full
	part.Sweep = 270
	part.Area = full.Area * 0.75
	// a pass over three quarters of the circle takes three quarters of the time and
	// puts on the same depth
	if r := part.Turn(50) / full.Turn(50); math.Abs(r-0.75) > 1e-12 {
		t.Errorf("pass ratio %v", r)
	}
	if math.Abs(part.Depth(50)-full.Depth(50)) > 1e-15 {
		t.Errorf("depths %v %v", part.Depth(50), full.Depth(50))
	}
	// and a day's running puts on a third more
	if r := part.Daily() / full.Daily(); math.Abs(r-4.0/3) > 1e-12 {
		t.Errorf("daily ratio %v", r)
	}
	part.Sweep = 400
	if part.Validate() == nil {
		t.Error("an arc of 400 degrees")
	}
}
