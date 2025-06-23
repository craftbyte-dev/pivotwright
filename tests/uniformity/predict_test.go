package uniformity_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/uniformity"
)

// evenly makes sprinklers every `spacing` out to radius R, each with the flow its ring
// needs for an even depth from total flow q.
func evenly(R, spacing, q float64) []uniformity.Source {
	var out []uniformity.Source
	n := int(R / spacing)
	for i := 0; i < n; i++ {
		r := (float64(i) + 0.5) * spacing
		ring := 2 * math.Pi * r * spacing
		out = append(out, uniformity.Source{Radius: r, Flow: q * ring / (math.Pi * R * R)})
	}
	return out
}

func TestPredictEvenPackage(t *testing.T) {
	src := evenly(400, 3, 0.05)
	turn := 20 * 3600.0
	cans, err := uniformity.Predict(src, pattern.Elliptical, 9, turn, 60, 380, 2)
	if err != nil {
		t.Fatal(err)
	}
	// a 9 m pattern every 3 m: each strip is a parabola 9 m wide, and parabolas 3 m apart
	// leave a ripple, so the catch scores in the low nineties at the expected depth
	want := 0.05 * turn / (math.Pi * 400 * 400)
	res, err := uniformity.Score(cans, 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.Mean-want)/want > 0.02 || res.CU < 90 || res.CU > 97 {
		t.Errorf("mean %v want %v, CU %v", res.Mean, want, res.CU)
	}
	// half the spacing all but smooths it out
	close, _ := uniformity.Predict(evenly(400, 1.5, 0.05), pattern.Elliptical, 9, turn, 60, 380, 0.5)
	if c, _ := uniformity.Score(close, 0); c.CU < 98 || c.CU <= res.CU {
		t.Errorf("1.5 m spacing CU %v against %v", c.CU, res.CU)
	}
}

func TestWideSpacingScoresLow(t *testing.T) {
	src := evenly(400, 6, 0.05)
	close, _ := uniformity.Predict(src, pattern.Elliptical, 14, 72000, 60, 380, 0.5)
	far, _ := uniformity.Predict(src, pattern.Elliptical, 6, 72000, 60, 380, 0.5)
	a, _ := uniformity.Score(close, 0)
	b, _ := uniformity.Score(far, 0)
	if b.CU >= a.CU || b.CU > 90 {
		t.Errorf("wide throw CU %v, narrow %v", a.CU, b.CU)
	}
}

// Each shape's strip holds all of the sprinkler's water.
func TestStripsHoldTheWater(t *testing.T) {
	for _, shape := range []pattern.Shape{pattern.Elliptical, pattern.Triangular, pattern.Rectangular} {
		src := []uniformity.Source{{Radius: 200, Flow: 0.001}}
		turn := 1000.0
		cans, _ := uniformity.Predict(src, shape, 10, turn, 190, 210, 0.001)
		total := 0.0
		for _, c := range cans {
			total += c.Depth * 2 * math.Pi * c.Radius * 0.001
		}
		if math.Abs(total-0.001*turn)/(0.001*turn) > 1e-3 {
			t.Errorf("%v holds %v of %v", shape, total, 0.001*turn)
		}
	}
}

func TestPredictRefuses(t *testing.T) {
	src := evenly(100, 3, 0.01)
	if _, err := uniformity.Predict(nil, pattern.Elliptical, 9, 1, 1, 2, 1); err == nil {
		t.Error("no sprinklers")
	}
	for _, args := range [][5]float64{{0, 1, 1, 2, 1}, {9, 0, 1, 2, 1}, {9, 1, 1, 2, 0}, {9, 1, 2, 1, 1}, {9, 1, 0, 2, 1}} {
		if _, err := uniformity.Predict(src, pattern.Elliptical, args[0], args[1], args[2], args[3], args[4]); err == nil {
			t.Errorf("%v was taken", args)
		}
	}
}

func TestPackagePrediction(t *testing.T) {
	m := machine.Machine{}
	for i := 0; i < 5; i++ {
		m.Spans = append(m.Spans, machine.Span{Length: 50, Pipe: 0.16, Spacing: 2.5})
	}
	p, err := design.Design(m, design.Spec{Flow: 0.03, End: 170e3, Regulator: 100e3, Catalog: nozzle.Plain,
		Conditions: hydraulics.Conditions{Friction: hydraulics.HazenWilliams{C: 130}}})
	if err != nil {
		t.Fatal(err)
	}
	src := uniformity.Sources(p)
	plugged := 0
	for _, sp := range p.Sprinklers {
		if sp.Plugged {
			plugged++
		}
	}
	if len(src)+plugged != len(p.Sprinklers) || len(src) == 0 {
		t.Errorf("%d sources, %d plugged of %d", len(src), plugged, len(p.Sprinklers))
	}
	cans, res, err := uniformity.Package(p, m.Length(), pattern.Devices["rotator"], uniformity.Line{})
	if err != nil {
		t.Fatal(err)
	}
	// the cans start a tenth of the way out, a metre apart, to the last outlet
	if cans[0].Radius != 25 || cans[1].Radius-cans[0].Radius != 1 || res.CU < 90 {
		t.Errorf("first can %v, CU %v", cans[0].Radius, res.CU)
	}
	// the turn sets the depths, not the scores
	_, slow, _ := uniformity.Package(p, m.Length(), pattern.Devices["rotator"], uniformity.Line{Turn: 2 * 86400})
	if math.Abs(slow.CU-res.CU) > 1e-9 || math.Abs(slow.Mean-2*res.Mean) > 1e-12 {
		t.Errorf("%+v against %+v", slow, res)
	}
	if _, _, err := uniformity.Package(p, m.Length(), pattern.Device{Shape: pattern.Elliptical}, uniformity.Line{}); err == nil {
		t.Error("a device with no throw was predicted")
	}
}
