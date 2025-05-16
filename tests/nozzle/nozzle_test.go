package nozzle_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/units"
)

func psi(v float64) float64 { return v * units.PSI }
func gpm(v float64) float64 { return v * units.Gallon / 60 }

func TestOrificeFlow(t *testing.T) {
	// a #20 bore (0.156 in) at 15 psi passes a little under 3 gpm
	q := nozzle.Flow(nozzle.Diameter(20), psi(15), 0.96)
	if g := units.In(q, units.Flow, "gpm"); g < 2.6 || g > 2.9 {
		t.Errorf("#20 at 15 psi gives %v gpm", g)
	}
	// four times the pressure doubles the flow
	if r := nozzle.Flow(0.004, psi(40), 0.96) / nozzle.Flow(0.004, psi(10), 0.96); math.Abs(r-2) > 1e-12 {
		t.Errorf("ratio %v", r)
	}
	if nozzle.Flow(0.004, 0, 0.96) != 0 || nozzle.Flow(0, psi(10), 0.96) != 0 {
		t.Error("flow without pressure or bore")
	}
	if d := nozzle.Bore(q, psi(15), 0.96); math.Abs(d-nozzle.Diameter(20)) > 1e-12 {
		t.Errorf("bore %v", d)
	}
}

func TestCatalogAndPick(t *testing.T) {
	sizes := nozzle.Plain.Sizes()
	if len(sizes) != 95 || sizes[0].String() != "#3" || sizes[94].String() != "#50" || sizes[1].String() != "#3.5" {
		t.Fatalf("%d sizes from %v to %v", len(sizes), sizes[0], sizes[len(sizes)-1])
	}
	for _, s := range []nozzle.Size{sizes[10], sizes[40], sizes[90]} {
		got, err := nozzle.Plain.Pick(s.Flow(psi(15)), psi(15))
		if err != nil || got.Number != s.Number {
			t.Errorf("picking %v's own flow gave %v, %v", s, got, err)
		}
	}
	// a flow between two sizes goes to the nearer
	a, b := sizes[30].Flow(psi(10)), sizes[31].Flow(psi(10))
	got, _ := nozzle.Plain.Pick(a+0.3*(b-a), psi(10))
	if got.Number != sizes[30].Number {
		t.Errorf("got %v", got)
	}
	got, _ = nozzle.Plain.Pick(a+0.7*(b-a), psi(10))
	if got.Number != sizes[31].Number {
		t.Errorf("got %v", got)
	}
	// the ends of the range
	if got, err := nozzle.Plain.Pick(sizes[0].Flow(psi(20))*0.9, psi(20)); err != nil || got.Number != 3 {
		t.Errorf("just under the smallest: %v %v", got, err)
	}
	if got, err := nozzle.Plain.Pick(sizes[94].Flow(psi(20))*1.02, psi(20)); err != nil || got.Number != 50 {
		t.Errorf("just over the largest: %v %v", got, err)
	}
}

func TestPickRefuses(t *testing.T) {
	cases := map[string]func() error{
		"below the smallest": func() error { _, err := nozzle.Plain.Pick(gpm(0.01), psi(15)); return err },
		"beyond the largest": func() error { _, err := nozzle.Plain.Pick(gpm(80), psi(15)); return err },
		"no nozzle passes":   func() error { _, err := nozzle.Plain.Pick(gpm(5), 0); return err },
		"has no sizes": func() error {
			_, err := nozzle.Catalog{Name: "empty", Cd: 1, Min: 5, Max: 4, Step: 1}.Pick(gpm(5), psi(10))
			return err
		},
	}
	for want, f := range cases {
		if err := f(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestParseSize(t *testing.T) {
	for _, text := range []string{"#24", "24", " 24 "} {
		s, err := nozzle.ParseSize(text, nozzle.Plain)
		if err != nil || s.Number != 24 || s.Bore != nozzle.Diameter(24) {
			t.Errorf("%q: %v %v", text, s, err)
		}
	}
	for _, text := range []string{"#", "big", "-3", "#0", "1e999"} {
		if _, err := nozzle.ParseSize(text, nozzle.Plain); err == nil {
			t.Errorf("%q was read", text)
		}
	}
}

func TestRegulator(t *testing.T) {
	r := nozzle.NewRegulator(psi(15))
	if p, ok := r.Outlet(psi(30)); !ok || p != psi(15) {
		t.Errorf("at 30 psi in: %v %v", p, ok)
	}
	if p, ok := r.Outlet(psi(20)); !ok || p != psi(15) {
		t.Errorf("at exactly the margin: %v %v", p, ok)
	}
	if p, ok := r.Outlet(psi(17)); ok || p != psi(15) {
		t.Errorf("just short of the margin it passes what it can: %v %v", p, ok)
	}
	if p, ok := r.Outlet(psi(12)); ok || math.Abs(p-psi(10)) > 1e-9 {
		t.Errorf("starved: %v %v", p, ok)
	}
	if p, _ := r.Outlet(psi(1)); p != 0 {
		t.Errorf("nearly dry: %v", p)
	}
	if !nozzle.Standard(psi(15)) || nozzle.Standard(psi(17)) || !nozzle.Standard(100e3) || !nozzle.Standard(140e3) {
		t.Error("standard settings")
	}
}
