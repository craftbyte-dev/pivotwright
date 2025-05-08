package endgun_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/endgun"
	"github.com/craftbyte-dev/pivotwright/geom"
	"github.com/craftbyte-dev/pivotwright/units"
)

func gun() endgun.Gun {
	return endgun.Gun{Bore: 0.6 * units.Inch, Cd: 0.97, Pressure: 50 * units.PSI, Reach: 0.75}
}

func TestGun(t *testing.T) {
	g := gun()
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	// a 0.6 inch nozzle at 50 psi: 1.35 sqrt(15.24 x 35.2) is 31 m, about 103 ft
	if r := g.Throw(); math.Abs(r-31.3) > 0.3 {
		t.Errorf("throw %v m", r)
	}
	if math.Abs(g.Added()-0.75*g.Throw()) > 1e-12 {
		t.Error("added reach")
	}
	// and passes 0.97 x 182.4 mm2 x 26.3 m/s, about 74 gpm
	if q := units.In(g.Flow(), units.Flow, "gpm"); math.Abs(q-73.7) > 0.1 {
		t.Errorf("flow %v gpm", q)
	}
	for want, change := range map[string]func(*endgun.Gun){
		"not an end gun nozzle": func(g *endgun.Gun) { g.Bore = 0.1 },
		"discharge coefficient": func(g *endgun.Gun) { g.Cd = 0 },
		"needs pressure":        func(g *endgun.Gun) { g.Pressure = 0 },
		"reach":                 func(g *endgun.Gun) { g.Reach = 2 },
	} {
		g := gun()
		change(&g)
		if err := g.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func square() (geom.Polygon, geom.Point, float64) {
	s := 804.672
	return geom.Polygon{{X: 0, Y: 0}, {X: s, Y: 0}, {X: s, Y: s}, {X: 0, Y: s}}, geom.Point{X: s / 2, Y: s / 2}, s / 2
}

func TestCornerArcs(t *testing.T) {
	field, pivot, h := square()
	// a lateral just short of the field's edge, the gun reaching 23 m on
	radius := h - 10
	arcs := endgun.Arcs(field, pivot, radius, 23.5, 0.5)
	if len(arcs) != 4 {
		t.Fatalf("%d arcs: %+v", len(arcs), arcs)
	}
	for _, a := range arcs {
		mid := math.Mod(a.From+a.Sweep()/2, 360)
		// each arc is centred on a corner, at 45, 135, 225 and 315
		if math.Abs(math.Mod(mid-45, 90)) > 1 && math.Abs(math.Mod(mid-45, 90)-90) > 1 {
			t.Errorf("arc %+v centred on %v", a, mid)
		}
	}
	share := endgun.OnShare(arcs)
	if share <= 0.3 || share >= 1 {
		t.Errorf("on for %v of the turn", share)
	}
	in, out := endgun.Coverage(field, pivot, radius, 23.5, arcs)
	if in <= 0 || out < 0 || out > in {
		t.Errorf("in %v out %v", in, out)
	}
	// the corners take more of the gun's water as the cover asked rises
	strict := endgun.Arcs(field, pivot, radius, 23.5, 0.99)
	in2, out2 := endgun.Coverage(field, pivot, radius, 23.5, strict)
	if endgun.OnShare(strict) >= share || out2/in2 >= out/in {
		t.Errorf("strict %v against %v", endgun.OnShare(strict), share)
	}
}

func TestArcsEverywhereAndNowhere(t *testing.T) {
	field, pivot, h := square()
	all := endgun.Arcs(field, pivot, h/2, 20, 0.5)
	if len(all) != 1 || all[0].Sweep() != 360 || endgun.OnShare(all) != 1 {
		t.Errorf("%+v", all)
	}
	none := endgun.Arcs(field, pivot, h*1.5, 20, 0.5)
	if len(none) != 0 || endgun.OnShare(none) != 0 {
		t.Errorf("%+v", none)
	}
	// an arc across north stays whole
	tall := geom.Polygon{{X: -50, Y: -50}, {X: 50, Y: -50}, {X: 50, Y: 400}, {X: -50, Y: 400}}
	arcs := endgun.Arcs(tall, geom.Point{}, 100, 30, 0.5)
	found := false
	for _, a := range arcs {
		if a.From > 300 && a.To < 60 {
			found = true
		}
	}
	if !found {
		t.Errorf("no arc across north: %+v", arcs)
	}
}

func TestWithin(t *testing.T) {
	arcs := []endgun.Arc{{From: 20, To: 70}, {From: 110, To: 160}, {From: 340, To: 30}}
	got := endgun.Within(arcs, 0, 360)
	if len(got) != 3 {
		t.Errorf("%+v", got)
	}
	// keep 45 to 135 only
	got = endgun.Within(arcs, 45, 90)
	if len(got) != 2 || got[0] != (endgun.Arc{From: 45, To: 70}) || got[1] != (endgun.Arc{From: 110, To: 135}) {
		t.Errorf("%+v", got)
	}
	// a stretch across north, 350 to 20, lies inside the arc that wraps; the arc from 20
	// only touches its end
	got = endgun.Within(arcs, 350, 30)
	if len(got) != 1 || got[0] != (endgun.Arc{From: 350, To: 20}) {
		t.Errorf("%+v", got)
	}
	// an arc running past both ends of a short stretch is cut to it
	got = endgun.Within([]endgun.Arc{{From: 300, To: 100}}, 10, 40)
	if len(got) != 1 || got[0] != (endgun.Arc{From: 10, To: 50}) {
		t.Errorf("%+v", got)
	}
}
