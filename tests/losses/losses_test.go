package losses_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/pivotwright/et"
	"github.com/craftbyte-dev/pivotwright/losses"
	"github.com/craftbyte-dev/pivotwright/pattern"
)

func TestDeficit(t *testing.T) {
	// FAO 56 table 2.3: 4.243 kPa at 30 C
	if v := losses.Deficit(30, 40); math.Abs(v-4.243*0.6) > 0.001 {
		t.Errorf("deficit %v", v)
	}
}

func TestTrimmerWorkedByHand(t *testing.T) {
	// a 4.8 mm nozzle at 103 kPa, 10 km/h, deficit 2 kPa:
	// 0.640 + 0.3405 + 0.0780 + 0.7017 = 1.760, to the 4.2 is 10.7 percent
	rh := 100 * (1 - 2/et.Saturation(25))
	w := losses.Weather{Temperature: 25, Humidity: rh, Wind: 10 / 3.6}
	if e := losses.Trimmer(0.0048, 103000, w); math.Abs(e-0.107) > 0.002 {
		t.Errorf("loss %v", e)
	}
}

func TestTrimmerTrends(t *testing.T) {
	calm := losses.Weather{Temperature: 20, Humidity: 70, Wind: 1}
	hot := losses.Weather{Temperature: 35, Humidity: 15, Wind: 6}
	small, big := losses.Trimmer(0.002, 100000, calm), losses.Trimmer(0.008, 100000, calm)
	if small <= big {
		t.Errorf("a small nozzle lost %v against %v", small, big)
	}
	if losses.Trimmer(0.005, 100000, hot) <= losses.Trimmer(0.005, 100000, calm) {
		t.Error("hot dry wind lost less")
	}
	if losses.Trimmer(0.005, 400000, calm) <= losses.Trimmer(0.005, 100000, calm) {
		t.Error("more pressure lost less")
	}
	if losses.Trimmer(0, 1e5, calm) != 0 || losses.Trimmer(0.005, 0, calm) != 0 {
		t.Error("no nozzle or no pressure loses nothing")
	}
	// a tiny nozzle in a gale cannot lose more than everything
	if e := losses.Trimmer(0.0003, 600000, losses.Weather{Temperature: 45, Humidity: 5, Wind: 25}); e != 1 {
		t.Errorf("loss %v", e)
	}
}

func TestWeighted(t *testing.T) {
	w := losses.Weather{Temperature: 28, Humidity: 35, Wind: 4}
	a := losses.Nozzle{Bore: 0.002, Pressure: 1e5, Flow: 1}
	b := losses.Nozzle{Bore: 0.007, Pressure: 1e5, Flow: 3}
	got := losses.Weighted([]losses.Nozzle{a, b}, w)
	want := (losses.Trimmer(a.Bore, a.Pressure, w) + 3*losses.Trimmer(b.Bore, b.Pressure, w)) / 4
	if math.Abs(got-want) > 1e-15 {
		t.Errorf("%v %v", got, want)
	}
	if losses.Weighted(nil, w) != 0 {
		t.Error("no nozzles")
	}
}

func TestWeatherValidate(t *testing.T) {
	for _, w := range []losses.Weather{{Temperature: 70}, {Temperature: 20, Humidity: 120}, {Temperature: 20, Wind: -1}} {
		if w.Validate() == nil {
			t.Errorf("%+v was taken", w)
		}
	}
	if err := (losses.Weather{Temperature: 20, Humidity: 50, Wind: 3}).Validate(); err != nil {
		t.Error(err)
	}
}

func TestDeviceHeight(t *testing.T) {
	w := losses.Weather{Temperature: 30, Humidity: 30, Wind: 4}
	full := losses.Trimmer(0.004, 1e5, w)
	if losses.For("impact sprinkler", 0.004, 1e5, w) != full {
		t.Error("an impact sprinkler is what the nomograph is for")
	}
	if got := losses.For("spray plate", 0.004, 1e5, w); math.Abs(got-full/2) > 1e-15 {
		t.Errorf("spray %v of %v", got, full)
	}
	if got := losses.For("LEPA bubbler", 0.004, 1e5, w); got >= losses.For("rotator", 0.004, 1e5, w) {
		t.Errorf("a bubbler lost %v", got)
	}
	if losses.For("hand line", 0.004, 1e5, w) != full {
		t.Error("an unknown device is taken at the nomograph's figure")
	}
}

// Every kind of sprinkler a machine file can name has a height factor.
func TestEveryDeviceHasAHeight(t *testing.T) {
	for name, d := range pattern.Devices {
		if _, ok := losses.Height[d.Name]; !ok {
			t.Errorf("%s (%s) has no height factor", name, d.Name)
		}
	}
}

func TestPackageLoss(t *testing.T) {
	w := losses.Weather{Temperature: 30, Humidity: 30, Wind: 4}
	ns := []losses.Nozzle{{Bore: 0.003, Pressure: 1e5, Flow: 1}, {Bore: 0.006, Pressure: 1e5, Flow: 2}}
	if got, want := losses.Package("rotator", ns, w), 0.6*losses.Weighted(ns, w); math.Abs(got-want) > 1e-15 {
		t.Errorf("%v %v", got, want)
	}
	if losses.Package("garden hose", ns, w) != losses.Weighted(ns, w) {
		t.Error("an unknown device")
	}
}
