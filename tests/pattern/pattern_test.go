package pattern_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/units"
)

// capacity is 50 L/s over a 409 m circle.
var capacity = 0.05 / (math.Pi * 409 * 409)

func TestAverageRate(t *testing.T) {
	// at the end of the lateral a 14 m rotator band gets about 62 mm/h on average
	avg := pattern.Average(capacity, 405, 14)
	if mmh := units.In(avg, units.Rate, "mm/h"); math.Abs(mmh-62.3) > 0.5 {
		t.Errorf("average %v mm/h", mmh)
	}
	// it doubles with the radius and halves with the band
	if r := pattern.Average(capacity, 200, 14) / pattern.Average(capacity, 100, 14); math.Abs(r-2) > 1e-12 {
		t.Errorf("ratio %v", r)
	}
	if r := pattern.Average(capacity, 200, 7) / pattern.Average(capacity, 200, 14); math.Abs(r-2) > 1e-12 {
		t.Errorf("ratio %v", r)
	}
}

func TestPassesPutOnTheirDepth(t *testing.T) {
	for _, shape := range []pattern.Shape{pattern.Elliptical, pattern.Triangular, pattern.Rectangular} {
		p, err := pattern.PassAt(shape, capacity, 400, 14, 0.025)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(p.Applied(p.Duration)-0.025) > 1e-12 || p.Applied(-5) != 0 || p.Applied(p.Duration*2) != p.Applied(p.Duration) {
			t.Errorf("%v puts on %v", shape, p.Applied(p.Duration))
		}
		// summing the rate over the pass gives the same depth
		n := 20000
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += p.Rate((float64(i)+0.5)/float64(n)*p.Duration) * p.Duration / float64(n)
		}
		if math.Abs(sum-0.025) > 2e-6 {
			t.Errorf("%v: the rate sums to %v", shape, sum)
		}
		// half the depth is on by half way
		if math.Abs(p.Applied(p.Duration/2)-0.0125) > 1e-12 {
			t.Errorf("%v: half way %v", shape, p.Applied(p.Duration/2))
		}
		if math.Abs(p.Rate(p.Duration/2)-p.Peak) > 1e-12 || p.Rate(-1) != 0 || p.Rate(p.Duration+1) != 0 {
			t.Errorf("%v: peak %v at the middle", shape, p.Rate(p.Duration/2))
		}
		if math.Abs(p.Peak/p.Average-shape.PeakRatio()) > 1e-12 {
			t.Errorf("%v: peak ratio", shape)
		}
	}
}

func TestTheTimerDoesNotChangeTheRate(t *testing.T) {
	a, _ := pattern.PassAt(pattern.Elliptical, capacity, 400, 14, 0.01)
	b, _ := pattern.PassAt(pattern.Elliptical, capacity, 400, 14, 0.04)
	if a.Peak != b.Peak || math.Abs(b.Duration/a.Duration-4) > 1e-12 {
		t.Errorf("peaks %v and %v, durations %v and %v", a.Peak, b.Peak, a.Duration, b.Duration)
	}
	if _, err := pattern.PassAt(pattern.Elliptical, capacity, 0, 14, 0.01); err == nil {
		t.Error("a pass at the pivot point")
	}
}

func TestDevices(t *testing.T) {
	d, err := pattern.Find(" Rotator ")
	if err != nil || d.Shape != pattern.Elliptical || d.Throw != 14 {
		t.Errorf("%+v %v", d, err)
	}
	if _, err := pattern.Find("rain bird"); err == nil || !strings.Contains(err.Error(), "impact, lepa, rotator, spray") {
		t.Errorf("%v", err)
	}
	if pattern.Shape(9).String() != "Shape(9)" || pattern.Triangular.String() != "triangular" || pattern.Rectangular.PeakRatio() != 1 {
		t.Error("shape names")
	}
	if pattern.Elliptical.String() != "elliptical" || pattern.Rectangular.String() != "rectangular" {
		t.Error("shape names")
	}
}
