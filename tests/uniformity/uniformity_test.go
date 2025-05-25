package uniformity_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/uniformity"
	"github.com/craftbyte-dev/pivotwright/units"
)

func line(depths ...float64) []uniformity.Can {
	out := make([]uniformity.Can, len(depths))
	for i, d := range depths {
		out[i] = uniformity.Can{Radius: float64(i+1) * 10, Depth: d}
	}
	return out
}

func TestPerfectlyEven(t *testing.T) {
	r, err := uniformity.Score(line(20, 20, 20, 20, 20), 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.CU != 100 || r.DU != 100 || r.Mean != 20 || r.Stretch.Cans != 0 {
		t.Errorf("%+v", r)
	}
}

func TestWorkedByHand(t *testing.T) {
	// radii 10..40, depths 10, 20, 30, 20: sum r = 100, sum r d = 2200, mean 22;
	// deviations 10x12 + 20x2 + 30x8 + 40x2 = 480, CU = 100 (1 - 480/2200) = 78.18
	r, err := uniformity.Score(line(10, 20, 30, 20), 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.Mean-22) > 1e-12 || math.Abs(r.CU-78.1818) > 1e-3 {
		t.Errorf("mean %v CU %v", r.Mean, r.CU)
	}
	// the driest quarter of 100 weight is the can at 10 (10 mm) and 15 of the can at 20:
	// (100 + 300) / 25 = 16, DU = 16 / 22
	if math.Abs(r.LowMean-16) > 1e-12 || math.Abs(r.DU-100*16.0/22) > 1e-9 {
		t.Errorf("low mean %v DU %v", r.LowMean, r.DU)
	}
	if r.Wettest.Depth != 30 || r.Driest.Depth != 10 {
		t.Errorf("%+v", r)
	}
}

func TestOrderAndExclusion(t *testing.T) {
	cans := line(5, 18, 21, 19, 20, 22, 9, 8, 21, 20)
	shuffled := append([]uniformity.Can(nil), cans...)
	shuffled[0], shuffled[9] = shuffled[9], shuffled[0]
	a, _ := uniformity.Score(cans, 0)
	b, _ := uniformity.Score(shuffled, 0)
	if a != b {
		t.Errorf("order mattered: %+v %+v", a, b)
	}
	c, _ := uniformity.Score(cans, 15)
	if c.Excluded != 1 || c.Cans != 9 || c.CU <= a.CU {
		t.Errorf("leaving out the first can: %+v", c)
	}
	// the cans at 70 and 80 caught 9 and 8 against a mean near 17
	if a.Stretch.Cans != 2 || a.Stretch.From != 70 || a.Stretch.To != 80 || a.Stretch.Mean != 8.5 {
		t.Errorf("%+v", a.Stretch)
	}
}

func TestCansAtThePivotPointWeighNothing(t *testing.T) {
	cans := []uniformity.Can{{Radius: 0, Depth: 0}, {Radius: 0, Depth: 0}, {Radius: 0, Depth: 0}, {Radius: 1, Depth: 10}}
	r, err := uniformity.Score(cans, 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.DU != 100 || r.CU != 100 || r.LowMean != 10 {
		t.Errorf("%+v", r)
	}
}

func TestScoreRefuses(t *testing.T) {
	cases := map[string][]uniformity.Can{
		"at least 4":        line(1, 2, 3),
		"caught -1":         line(1, 2, -1, 4),
		"no can":            line(0, 0, 0, 0),
		"pivot point":       {{Depth: 1}, {Depth: 2}, {Depth: 3}, {Depth: 4}},
		"is not on a pivot": {{Radius: 1e308}, {Radius: 1e308}, {Radius: 1, Depth: 1}, {Radius: 2}},
	}
	for want, cans := range cases {
		if _, err := uniformity.Score(cans, 0); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestRead(t *testing.T) {
	text := "# north quarter, 3 June\nradius (ft),depth (in)\n100,0.5\n200, 0.55\n\n300,0.6\n"
	cans, err := uniformity.Read(strings.NewReader(text), 0)
	if err != nil || len(cans) != 3 {
		t.Fatal(cans, err)
	}
	if math.Abs(cans[1].Radius-200*units.Foot) > 1e-12 || math.Abs(cans[1].Depth-0.55*units.Inch) > 1e-12 {
		t.Errorf("%+v", cans[1])
	}
	// 100 mL in a can with a 100 mm mouth is 12.73 mm
	vol, err := uniformity.Read(strings.NewReader("radius (m),volume (mL)\n10,100\n"), 0.1)
	if err != nil || math.Abs(vol[0].Depth-0.012732) > 1e-6 {
		t.Errorf("%+v %v", vol, err)
	}
	bad := map[string]string{
		"":                               "no header row",
		"radius (ft),catch (in)\n":       "wanted a radius column",
		"radius (furlong),depth (in)\n":  "not a unit of length",
		"radius (m),depth (gal)\n":       "not a unit of depth",
		"radius (m),volume (pint)\n":     "not a unit of volume",
		"radius (m),volume (mL)\n1,2\n":  "need the diameter",
		"radius (m),depth (mm)\n1\n":     "row 2: too few columns",
		"radius (m),depth (mm)\n1,x\n":   `row 2: "1" and "x"`,
		"radius,depth (mm)\n1,2\n":       `"" is not a unit of length`,
		"radius (m),depth (mm)\n\"1,2\n": "",
	}
	for text, want := range bad {
		_, err := uniformity.Read(strings.NewReader(text), 0)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func FuzzRead(f *testing.F) {
	f.Add("radius (ft),depth (in)\n100,0.5\n200,0.55\n300,0.6\n400,0.5\n", 0.0)
	f.Add("radius (m),volume (mL)\n10,100\n20,90\n30,95\n40,99\n", 0.1)
	f.Add("radius (m),depth (mm)\n-1,2\n0,0\n1e308,1\n5,1e308\n", 0.0)
	// found by the fuzzer: cans a 1e308 m out overflowed the weights
	f.Add("radius (m),depth (m)\n0,0\n1e308,0\n1e308,0\n1,01", 0.0)
	// found by the fuzzer: dry cans at the pivot point once made the low quarter NaN
	f.Add("radius (m),depth (m)\n0,0\n0,0\n0,0\n1,10", -64.0)
	f.Fuzz(func(t *testing.T, text string, can float64) {
		cans, err := uniformity.Read(strings.NewReader(text), can)
		if err != nil {
			return
		}
		res, err := uniformity.Score(cans, 0)
		if err != nil {
			return
		}
		if math.IsNaN(res.CU) || res.CU > 100+1e-9 || math.IsNaN(res.DU) {
			t.Fatalf("CU %v DU %v from %d cans", res.CU, res.DU, res.Cans)
		}
	})
}
