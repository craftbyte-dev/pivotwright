package balance_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/pivotwright/balance"
	"github.com/craftbyte-dev/pivotwright/crop"
	"github.com/craftbyte-dev/pivotwright/soil"
)

func maizeOnLoam() balance.Field {
	return balance.Field{Crop: crop.Crops["maize"], Available: soil.Textures["loam"].Available}
}

func steady(n int, et0, rain, irr float64) []balance.Day {
	out := make([]balance.Day, n)
	for i := range out {
		out[i] = balance.Day{ET0: et0, Rain: rain, Irrigation: irr}
	}
	return out
}

func TestDryDownAndStress(t *testing.T) {
	f := maizeOnLoam()
	states, err := f.Run(steady(100, 0.006, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	first := states[0]
	// day 0: Kc 0.30, 0.15 m of roots holding 0.13: TAW 19.5 mm, uses 1.8 mm
	if math.Abs(first.TAW-0.0195) > 1e-12 || math.Abs(first.ETc-0.0018) > 1e-12 || first.Stressed() {
		t.Errorf("%+v", first)
	}
	stressed := -1
	for i, s := range states {
		if s.Depletion > s.TAW+1e-15 || s.Ks < 0 || s.Ks > 1 {
			t.Fatalf("day %d: %+v", i, s)
		}
		if s.Stressed() && stressed < 0 {
			stressed = i
		}
	}
	if stressed < 0 {
		t.Fatal("a hundred dry days never stressed the crop")
	}
	// once stressed, use is Ks of the full use
	s := states[stressed]
	if math.Abs(s.ETc-s.Ks*s.Kc*0.006) > 1e-15 {
		t.Errorf("%+v", s)
	}
}

func TestIrrigationKeepsItWatered(t *testing.T) {
	f := maizeOnLoam()
	days := steady(150, 0.007, 0, 0)
	for i := range days {
		if i%3 == 0 {
			days[i].Irrigation = 0.025
		}
	}
	states, _ := f.Run(days)
	drained := 0.0
	for _, s := range states {
		if s.Stressed() {
			t.Fatalf("day %d stressed: %+v", s.Day, s)
		}
		drained += s.Drained
	}
	// 25 mm every third day is more than the crop uses early on, so some drains away
	if drained <= 0 {
		t.Error("nothing drained")
	}
}

func TestRainAndBalance(t *testing.T) {
	if balance.Effective(0.001, 0.006) != 0 || balance.Effective(0.002, 0.006) != 0.002 || balance.Effective(-1, 0) != 0 {
		t.Error("effective rain")
	}
	f := maizeOnLoam()
	f.Start = 0.01
	days := []balance.Day{{ET0: 0.005, Rain: 0.03}, {ET0: 0.005}}
	states, _ := f.Run(days)
	// day 0: 10 mm down, 30 mm of rain, 1.5 mm used: 18.5 mm drains
	if math.Abs(states[0].Drained-0.0185) > 1e-12 || states[0].Depletion != 0 {
		t.Errorf("%+v", states[0])
	}
	// water in, water out and the change in store add up over the season
	days = steady(120, 0.006, 0, 0)
	days[10].Rain, days[40].Rain, days[41].Irrigation = 0.02, 0.05, 0.03
	states, _ = f.Run(days)
	in, out := 0.0, 0.0
	for i, s := range states {
		in += s.Effective + days[i].Irrigation
		out += s.ETc + s.Drained
	}
	last := states[len(states)-1]
	// soil reached by growing roots joins the store at field capacity, so the depletion
	// change is all that has to be accounted for
	if math.Abs((out-in)-(last.Depletion-f.Start)) > 1e-12 {
		t.Errorf("in %v out %v, depletion %v to %v", in, out, f.Start, last.Depletion)
	}
}

func TestValidate(t *testing.T) {
	f := maizeOnLoam()
	f.Available = 0
	if _, err := f.Run(steady(1, 0.005, 0, 0)); err == nil {
		t.Error("a soil holding nothing")
	}
	f = maizeOnLoam()
	f.Start = -1
	if f.Validate() == nil {
		t.Error("negative depletion")
	}
	f = maizeOnLoam()
	f.Crop.P = 2
	if f.Validate() == nil {
		t.Error("a bad crop")
	}
	if _, err := maizeOnLoam().Run([]balance.Day{{ET0: -1}}); err == nil {
		t.Error("negative ET0")
	}
}
