package hydraulics_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
)

func TestDarcyAgreesWithHazenWilliams(t *testing.T) {
	dw := hydraulics.DarcyWeisbach{Roughness: 0.00015}
	hw := hydraulics.HazenWilliams{C: 130}
	// over the flows a pivot span carries the two formulas stay within a fifth of each
	// other for galvanised pipe
	for _, q := range []float64{0.01, 0.03, 0.05, 0.08} {
		a, b := dw.Gradient(q, 0.1617), hw.Gradient(q, 0.1617)
		if r := a / b; r < 0.8 || r > 1.25 {
			t.Errorf("at %v m3/s Darcy %v against Hazen-Williams %v", q, a, b)
		}
	}
	if dw.Gradient(0, 0.1) != 0 || !strings.Contains(dw.Name(), "0.15 mm") {
		t.Error("zero flow or the name")
	}
}

func TestFrictionFactor(t *testing.T) {
	dw := hydraulics.DarcyWeisbach{Roughness: 0.00015}
	if f := dw.Factor(1000, 0.1); math.Abs(f-0.064) > 1e-12 {
		t.Errorf("laminar factor %v", f)
	}
	// a Moody chart reading: Re 1e5, relative roughness 0.0015, about 0.0245
	if f := dw.Factor(1e5, 0.1); math.Abs(f-0.0245) > 0.001 {
		t.Errorf("turbulent factor %v", f)
	}
	smooth := hydraulics.DarcyWeisbach{Roughness: 7e-6}
	if smooth.Gradient(0.05, 0.15) >= dw.Gradient(0.05, 0.15) {
		t.Error("smooth pipe lost more than rough")
	}
	if re := hydraulics.Reynolds(0.05, 0.15); math.Abs(re-422750) > 1000 {
		t.Errorf("Reynolds %v", re)
	}
}

func TestElevation(t *testing.T) {
	m := uniform(0.1617)
	outs := m.Outlets()
	q := flowsFor(outs, 0.05, m.Area())
	hw := hydraulics.HazenWilliams{C: 130}
	level, _ := hydraulics.Lateral(m, outs, q, 400000, hydraulics.Conditions{Friction: hw})
	up, _ := hydraulics.Lateral(m, outs, q, 400000, hydraulics.Conditions{Friction: hw, Elevation: hydraulics.Slope(0.02)})
	i := len(outs) - 1
	want := 0.02 * outs[i].Radius * hydraulics.Gamma
	if d := level[i].Pressure - up[i].Pressure; math.Abs(d-want) > 1e-6 {
		t.Errorf("uphill costs %v Pa, wanted %v", d, want)
	}
	if math.Abs(up[i].Rise-0.02*outs[i].Radius) > 1e-12 {
		t.Errorf("rise %v", up[i].Rise)
	}
	// the end pressure is met going uphill too
	c := hydraulics.Conditions{Friction: hw, Elevation: hydraulics.Slope(0.02)}
	inlet, _ := hydraulics.InletFor(m, outs, q, 140000, c)
	again, _ := hydraulics.Lateral(m, outs, q, inlet, c)
	if math.Abs(again[i].Pressure-140000) > 1e-6 {
		t.Errorf("end pressure %v", again[i].Pressure)
	}
}

func TestProfile(t *testing.T) {
	z, err := hydraulics.Profile([]float64{0, 100, 300}, []float64{10, 12, 8})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]float64{{-5, 10}, {0, 10}, {50, 11}, {200, 10}, {300, 8}, {400, 8}} {
		if got := z(c[0]); math.Abs(got-c[1]) > 1e-12 {
			t.Errorf("z(%v) = %v, want %v", c[0], got, c[1])
		}
	}
	if _, err := hydraulics.Profile([]float64{0, 0}, []float64{1, 2}); err == nil {
		t.Error("radii that do not rise were taken")
	}
	if _, err := hydraulics.Profile(nil, nil); err == nil {
		t.Error("an empty profile was taken")
	}
	// a profile measured from a pivot on a knoll: the lateral stands downhill
	m := uniform(0.1617)
	outs := m.Outlets()
	q := flowsFor(outs, 0.05, m.Area())
	c := hydraulics.Conditions{Friction: hydraulics.HazenWilliams{C: 130}, Elevation: z}
	points, _ := hydraulics.Lateral(m, outs, q, 300000, c)
	if points[len(points)-1].Rise != -2 {
		t.Errorf("rise at the end %v", points[len(points)-1].Rise)
	}
}
