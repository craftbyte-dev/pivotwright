package chem_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/chem"
	"github.com/craftbyte-dev/pivotwright/units"
)

func TestParseRate(t *testing.T) {
	v, err := chem.ParseRate("30 lb/ac")
	if err != nil || math.Abs(v*1e4-33.63) > 0.01 {
		t.Errorf("30 lb/ac is %v kg/ha, %v", v*1e4, err)
	}
	if v, _ := chem.ParseRate("35 KG/HA"); math.Abs(v-35e-4) > 1e-15 {
		t.Errorf("%v", v)
	}
	for _, s := range []string{"30", "lots lb/ac", "-3 kg/ha", "3 t/ha"} {
		if _, err := chem.ParseRate(s); err == nil {
			t.Errorf("%q was read", s)
		}
	}
}

func TestInject(t *testing.T) {
	p, _ := chem.FindProduct("UAN32")
	rate, _ := chem.ParseRate("30 lb/ac")
	area := 129.9 * units.Acre
	turn := 24 * 3600.0
	flow := 800 * units.Gallon / 60
	pl, err := chem.Inject(rate, p, area, turn, flow)
	if err != nil {
		t.Fatal(err)
	}
	// UAN 32 weighs 11.0 lb a gallon and holds 3.53 lb of nitrogen: 8.5 gal an acre
	if g := pl.PerArea * units.Acre / units.Gallon; math.Abs(g-8.51) > 0.02 {
		t.Errorf("%v gal/ac", g)
	}
	// 1105 gallons over a day is 46 gal an hour
	if g := pl.Total / units.Gallon; math.Abs(g-1105) > 3 {
		t.Errorf("total %v gal", g)
	}
	if g := pl.Rate * 3600 / units.Gallon; math.Abs(g-46.0) > 0.2 {
		t.Errorf("rate %v gal/h", g)
	}
	// 3900 lb of nitrogen into 1.15 million gallons, about 405 ppm
	if math.Abs(pl.Concentration-405) > 3 {
		t.Errorf("%v ppm", pl.Concentration)
	}
	// a slower turn wants a slower pump and a weaker mix
	slow, _ := chem.Inject(rate, p, area, 2*turn, flow)
	if math.Abs(slow.Rate-pl.Rate/2) > 1e-15 || math.Abs(slow.Concentration-pl.Concentration/2) > 1e-9 {
		t.Errorf("%+v", slow)
	}
}

func TestInjectRefuses(t *testing.T) {
	p := chem.Products["uan28"]
	if _, err := chem.Inject(1, p, 1, 1, 1); err == nil {
		t.Error("10000 kg/ha")
	}
	if _, err := chem.Inject(0.003, chem.Product{Name: "water"}, 1, 1, 1); err == nil || !strings.Contains(err.Error(), "no nutrient") {
		t.Errorf("%v", err)
	}
	if _, err := chem.Inject(0.003, p, 0, 1, 1); err == nil {
		t.Error("no area")
	}
	if _, err := chem.FindProduct("manure"); err == nil || !strings.Contains(err.Error(), "10-34-0, ats, uan28, uan32") {
		t.Errorf("%v", err)
	}
}
