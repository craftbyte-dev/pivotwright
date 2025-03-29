package et_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/et"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestFAOHelpers(t *testing.T) {
	near(t, "e0(21.5)", et.Saturation(21.5), 2.564, 0.001)
	near(t, "slope at 16.9", et.SlopeOf(16.9), 0.122, 0.001)
	// FAO 56 example 2: 1800 m up, gamma 0.054
	near(t, "gamma at 1800 m", et.Psychrometric(1800), 0.054, 0.0005)
	// example 14: 3.2 m/s at 10 m is 2.4 m/s at 2 m
	near(t, "wind", et.WindAt2m(3.2, 10), 2.4, 0.01)
	near(t, "wind at 2 m", et.WindAt2m(3.2, 2), 3.2, 0)
}

func TestExtraterrestrial(t *testing.T) {
	// FAO 56 example 8: 20 S on 3 September, 32.2 MJ/m2
	ra, _ := et.Extraterrestrial(-20, 246)
	near(t, "Ra", ra, 32.2, 0.1)
	// example 9: day length 11.7 h there
	_, n := et.Extraterrestrial(-20, 246)
	near(t, "N", n, 11.7, 0.1)
	// in the polar night the sun does not rise
	ra, n = et.Extraterrestrial(80, 355)
	if ra != 0 || n != 0 {
		t.Errorf("polar night %v %v", ra, n)
	}
}

// FAO 56 example 18: Brussels, 6 July, 3.9 mm a day.
func brussels() (et.Site, et.Day) {
	s := et.Site{Latitude: 50 + 48.0/60, Elevation: 100, WindAt: 10}
	d := et.Blank(2025, 187)
	d.Tmax, d.Tmin = 21.5, 12.3
	d.RHmax, d.RHmin = 84, 63
	d.Wind = 10 / 3.6
	d.Sun = 9.25
	return s, d
}

func TestBrussels(t *testing.T) {
	s, d := brussels()
	res, err := et.PenmanMonteith(s, d)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "ET0", res.ET0, 3.9, 0.05)
	near(t, "Rs", res.Rs, 22.07, 0.1)
	near(t, "Rn", res.Rn, 13.28, 0.1)
	if res.Estimated {
		t.Error("radiation was estimated with sunshine hours given")
	}
	ea, _ := d.Actual()
	near(t, "ea", ea, 1.409, 0.002)
}

func TestFallbacks(t *testing.T) {
	s, d := brussels()
	base, _ := et.PenmanMonteith(s, d)
	// measured radiation in place of sunshine
	d2 := d
	d2.Sun, d2.Solar = math.NaN(), 22.07
	r2, _ := et.PenmanMonteith(s, d2)
	near(t, "with Rs", r2.ET0, base.ET0, 0.02)
	// no radiation at all: estimated from the spread
	d3 := d
	d3.Sun = math.NaN()
	r3, _ := et.PenmanMonteith(s, d3)
	if !r3.Estimated || math.Abs(r3.ET0-base.ET0) > 1.5 {
		t.Errorf("estimated %+v", r3)
	}
	// humidity from the dew point, the mean, or the night's low
	for _, change := range []func(*et.Day){
		func(d *et.Day) { d.Tdew = 12 },
		func(d *et.Day) { d.RHmax, d.RHmin, d.RHmean = math.NaN(), math.NaN(), 73 },
		func(d *et.Day) { d.RHmax, d.RHmin = math.NaN(), math.NaN() },
	} {
		dd := d
		change(&dd)
		r, err := et.PenmanMonteith(s, dd)
		if err != nil || math.Abs(r.ET0-base.ET0) > 1 {
			t.Errorf("%+v %v", r, err)
		}
	}
	// Hargreaves lands near it too
	near(t, "Hargreaves", et.Hargreaves(s.Latitude, d.DOY, d.Tmax, d.Tmin), base.ET0, 1.0)
}

func TestPenmanMonteithRefuses(t *testing.T) {
	s, d := brussels()
	cases := map[string]func(*et.Day){
		"maximum and a minimum": func(d *et.Day) { d.Tmax = math.NaN() },
		"is above the maximum":  func(d *et.Day) { d.Tmin = 30 },
		"day 400":               func(d *et.Day) { d.DOY = 400 },
		"wind speed":            func(d *et.Day) { d.Wind = math.NaN() },
	}
	for want, change := range cases {
		dd := d
		change(&dd)
		if _, err := et.PenmanMonteith(s, dd); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	if _, err := et.Blank(2025, 1).Actual(); err == nil {
		t.Error("a blank day has a vapour pressure")
	}
}
