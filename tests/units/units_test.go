package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/units"
)

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(b)) }

func TestParse(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"55 psi", units.Pressure, 55 * units.PSI},
		{"379 kPa", units.Pressure, 379000},
		{"2.5 bar", units.Pressure, 250000},
		{"10 m head", units.Pressure, 97890},
		{"12.5m", units.Length, 12.5},
		{"180 ft", units.Length, 54.864},
		{"3/8 in", units.Length, 0.375 * 0.0254},
		{"25 mm", units.Depth, 0.025},
		{"800 gpm", units.Flow, 800 * units.Gallon / 60},
		{"50 L/s", units.Flow, 0.05},
		{"180 m3/h", units.Flow, 0.05},
		{"52.6 ha", units.Area, 526000},
		{"130 ac", units.Area, 130 * units.Acre},
		{"2.7 m/min", units.Speed, 0.045},
		{"20 h", units.Duration, 72000},
		{"7 mm/d", units.Rate, 0.007 / 86400},
		{"1.5 in/h", units.Rate, 1.5 * 0.0254 / 3600},
		{"  -4 ft ", units.Length, -1.2192},
		{"1e2 m", units.Length, 100},
		{"55 PSI", units.Pressure, 55 * units.PSI},
	}
	for _, c := range cases {
		got, err := units.Parse(c.text, c.kind)
		if err != nil || !near(got, c.want) {
			t.Errorf("Parse(%q, %v) = %v, %v; want %v", c.text, c.kind, got, err, c.want)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want string
	}{
		{"55", units.Pressure, "needs a unit of pressure, such as psi or kPa"},
		{"psi", units.Pressure, "does not start with a number"},
		{"55 furlong", units.Length, `"furlong" is not a unit of length`},
		{"55 psi", units.Length, `"psi" is not a unit of length`},
		{"3/0 in", units.Length, "is not a fraction"},
		{"1e999 m", units.Length, "out of range"},
		{"", units.Flow, "does not start with a number"},
	}
	for _, c := range cases {
		_, err := units.Parse(c.text, c.kind)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Parse(%q) error %v, want %q", c.text, err, c.want)
		}
	}
	if _, err := units.Parse("1 m", units.Kind(99)); err == nil {
		t.Error("an unknown kind was read")
	}
}

func TestFormatAndIn(t *testing.T) {
	if got := units.Format(55*units.PSI, units.Pressure, "psi", 1); got != "55.0 psi" {
		t.Errorf("got %q", got)
	}
	if got := units.Format(-0.0001, units.Length, "m", 2); got != "0.00 m" {
		t.Errorf("a small negative printed as %q", got)
	}
	if got := units.In(0.05, units.Flow, "L/s"); !near(got, 50) {
		t.Errorf("got %v", got)
	}
	defer func() {
		if recover() == nil {
			t.Error("an unknown unit did not panic")
		}
	}()
	units.In(1, units.Flow, "barrels")
}

func TestNamesAndKinds(t *testing.T) {
	names := units.Names(units.Area)
	if len(names) == 0 || names[0] != "ac" {
		t.Errorf("names %v", names)
	}
	if units.Rate.String() != "rate" || !strings.HasPrefix(units.Kind(-1).String(), "Kind(") {
		t.Error("kind names")
	}
	if f, ok := units.Factor(units.Length, "FT"); !ok || f != units.Foot {
		t.Error("Factor is not case blind")
	}
}

func TestRoundTrip(t *testing.T) {
	for kind := units.Length; kind <= units.Rate; kind++ {
		for _, u := range units.Names(kind) {
			v, err := units.Parse("2.75 "+u, kind)
			if err != nil {
				t.Fatalf("%v %s: %v", kind, u, err)
			}
			if back := units.In(v, kind, u); !near(back, 2.75) {
				t.Errorf("%v %s came back as %v", kind, u, back)
			}
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"55 psi", "3/8 in", "1e3 m", "-.5 ft", "12", "inft", "4//2 m", "9/ in"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for kind := units.Length; kind <= units.Rate; kind++ {
			v, err := units.Parse(s, kind)
			if err == nil && (math.IsNaN(v) || math.IsInf(v, 0)) {
				t.Fatalf("Parse(%q) = %v without an error", s, v)
			}
		}
	})
}
