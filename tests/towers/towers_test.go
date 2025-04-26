package towers_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/towers"
	"github.com/craftbyte-dev/pivotwright/units"
)

func sevenTower() machine.Machine {
	m := machine.Machine{}
	for i := 0; i < 7; i++ {
		m.Spans = append(m.Spans, machine.Span{Length: 54.864, Pipe: 6.407 * units.Inch, Spacing: 2.9})
	}
	m.Overhang = machine.Span{Length: 25, Pipe: 4.282 * units.Inch, Spacing: 1.45}
	return m
}

func tyres() towers.Tyres { return towers.Tyres{Wheels: 2, Inflation: 22 * units.PSI, Width: 0.28} }

func TestLoads(t *testing.T) {
	ts, err := towers.Loads(sevenTower(), tyres())
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) != 7 {
		t.Fatalf("%d towers", len(ts))
	}
	// an inner tower carries a whole 180 ft span of 6 5/8 pipe full of water and its own
	// frame: water 20.8 kg/m, pipe 11.3 kg/m with 60 percent more for trusses, drops
	// 0.86 kg/m, so 39.7 kg/m, 2.18 t a span, 2.83 t a tower
	mid := ts[3]
	if tonnes := mid.Load / 9.80665 / 1000; math.Abs(tonnes-2.83) > 0.01 {
		t.Errorf("an inner tower carries %v t", tonnes)
	}
	// the last tower also carries the overhang, and only half a span
	if ts[6].Load >= mid.Load+1 && ts[6].Load <= mid.Load-1 {
		t.Errorf("last %v against %v", ts[6].Load, mid.Load)
	}
	for i, tw := range ts[:6] {
		if math.Abs(tw.Load-mid.Load) > 1e-6 || tw.Number != i+1 {
			t.Errorf("tower %d carries %v", tw.Number, tw.Load)
		}
	}
	if math.Abs(mid.PerWheel-mid.Load/2) > 1e-9 || math.Abs(mid.Pressure-1.15*22*units.PSI) > 1e-9 {
		t.Errorf("%+v", mid)
	}
	// the patch is the wheel load over the ground pressure, about 0.1 m2
	if math.Abs(mid.Patch*mid.Pressure-mid.PerWheel) > 1e-6 || mid.Patch < 0.07 || mid.Patch > 0.13 {
		t.Errorf("patch %v m2", mid.Patch)
	}
	if ts[6].Share != 1 || math.Abs(ts[0].Share-1.0/7) > 1e-12 {
		t.Errorf("shares %v %v", ts[0].Share, ts[6].Share)
	}
}

func TestRatingAndTrack(t *testing.T) {
	if towers.Rating(80e3) != "light" || towers.Rating(150e3) != "moderate" || towers.Rating(200e3) != "heavy" {
		t.Error("ratings")
	}
	if math.Abs(towers.Track(100)-200*math.Pi) > 1e-12 {
		t.Error("track")
	}
}

func TestLoadsRefuse(t *testing.T) {
	if _, err := towers.Loads(machine.Machine{}, tyres()); err == nil {
		t.Error("an empty machine")
	}
	bad := tyres()
	bad.Wheels = 1
	if _, err := towers.Loads(sevenTower(), bad); err == nil || !strings.Contains(err.Error(), "1 wheels") {
		t.Errorf("%v", err)
	}
	bad = tyres()
	bad.Inflation = 0
	if _, err := towers.Loads(sevenTower(), bad); err == nil {
		t.Error("flat tyres")
	}
}
