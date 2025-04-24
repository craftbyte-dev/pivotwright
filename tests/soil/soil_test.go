package soil_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/soil"
	"github.com/craftbyte-dev/pivotwright/units"
)

func mmh(v float64) float64 { return units.In(v, units.Rate, "mm/h") }

func TestTextures(t *testing.T) {
	names := soil.TextureNames()
	if len(names) != 11 || names[0] != "sand" || names[10] != "clay" {
		t.Errorf("%v", names)
	}
	s, err := soil.Find("  Silt   Loam ")
	if err != nil || math.Abs(mmh(s.Ks)-6.5) > 1e-9 {
		t.Errorf("%+v %v", s, err)
	}
	if _, err := soil.Find("peat"); err == nil || !strings.Contains(err.Error(), "sand, loamy sand") {
		t.Errorf("%v", err)
	}
	for _, n := range names {
		if err := soil.Textures[n].Validate(); err != nil {
			t.Error(err)
		}
	}
	if err := (soil.Soil{Name: "x", Ks: 1, Psi: 0.1, Porosity: 1.2}).Validate(); err == nil {
		t.Error("a porosity over one")
	}
}

func TestCapacityAndDeficit(t *testing.T) {
	s := soil.Textures["loam"]
	d := s.Deficit(0.4)
	if math.Abs(d-0.434*0.6) > 1e-12 || s.Deficit(2) != 0 || s.Deficit(-1) != s.Porosity {
		t.Errorf("deficit %v", d)
	}
	if !math.IsInf(s.Capacity(0, d), 1) {
		t.Error("a dry surface takes water without limit")
	}
	// with 10 mm in, a loam takes 3.4 (1 + 88.9 x 0.2604 / 10) mm/h, about 11.3 mm/h
	if c := mmh(s.Capacity(0.01, d)); math.Abs(c-11.27) > 0.01 {
		t.Errorf("capacity %v mm/h", c)
	}
}

func steady(r float64) func(float64) float64 { return func(float64) float64 { return r } }

func TestSandTakesEverything(t *testing.T) {
	s := soil.Textures["sand"]
	res, err := s.Pass(steady(100e-3/3600), 1800, s.Deficit(0.3), 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Runoff != 0 || res.Ponding != -1 || math.Abs(res.Infiltrated-res.Applied) > 1e-12 || math.Abs(res.Applied-0.05) > 1e-9 {
		t.Errorf("%+v", res)
	}
	if res.Share() != 0 || (soil.Result{}).Share() != 0 {
		t.Error("share")
	}
}

func TestClayRunsOff(t *testing.T) {
	s := soil.Textures["clay loam"]
	// a rotator's pass at the end of a heavily loaded lateral: 25 mm at 60 mm/h average
	p, _ := pattern.PassAt(pattern.Elliptical, 0.05/(math.Pi*409*409), 405, 14, 0.025)
	res, err := s.Pass(p.Rate, p.Duration, s.Deficit(0.4), 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Share() < 0.2 || res.Ponding <= 0 || res.Ponding > p.Duration/2 {
		t.Errorf("%+v share %v", res, res.Share())
	}
	if math.Abs(res.Applied-0.025) > 1e-6 || math.Abs(res.Infiltrated+res.Runoff-res.Applied) > 1e-12 {
		t.Errorf("water lost or made: %+v", res)
	}
	// hollows hold some back, and a wetter soil takes less
	stored, _ := s.Pass(p.Rate, p.Duration, s.Deficit(0.4), 0.005)
	wet, _ := s.Pass(p.Rate, p.Duration, s.Deficit(0.9), 0)
	if stored.Runoff >= res.Runoff || wet.Runoff <= res.Runoff {
		t.Errorf("runoff %v, with storage %v, wet %v", res.Runoff, stored.Runoff, wet.Runoff)
	}
	// the same depth from a wider band, at a lower rate, runs off less
	wide, _ := pattern.PassAt(pattern.Elliptical, 0.05/(math.Pi*409*409), 405, 24, 0.025)
	gentle, _ := s.Pass(wide.Rate, wide.Duration, s.Deficit(0.4), 0)
	if gentle.Runoff >= res.Runoff {
		t.Errorf("a wider band ran off %v against %v", gentle.Runoff, res.Runoff)
	}
}

// Over a long steady pass the soil's take falls toward its conductivity.
func TestTakeFallsToConductivity(t *testing.T) {
	s := soil.Textures["silt loam"]
	res, _ := s.Pass(steady(50e-3/3600), 20*3600, s.Deficit(0.2), 0)
	late, _ := s.Pass(steady(50e-3/3600), 21*3600, s.Deficit(0.2), 0)
	// by then about 260 mm is in against a suction term of 65 mm, so the soil still
	// takes a quarter more than Ks; the first hour took several times more
	took := (late.Infiltrated - res.Infiltrated) / 3600
	if r := took / s.Ks; r < 1.2 || r > 1.35 {
		t.Errorf("the 21st hour took %v times Ks", r)
	}
	first, _ := s.Pass(steady(50e-3/3600), 3600, s.Deficit(0.2), 0)
	if first.Infiltrated/3600 < 3*s.Ks {
		t.Errorf("the first hour took only %v", first.Infiltrated)
	}
	// no suction: the soil takes Ks from the start
	flat := soil.Soil{Name: "flat", Ks: 1e-6, Psi: 0, Porosity: 0.4}
	r, _ := flat.Pass(steady(2e-6), 1000, 0.3, 0)
	if math.Abs(r.Infiltrated-1e-3) > 1e-12 || math.Abs(r.Runoff-1e-3) > 1e-12 {
		t.Errorf("%+v", r)
	}
}

func TestPassRefuses(t *testing.T) {
	s := soil.Textures["loam"]
	if _, err := s.Pass(steady(1e-5), 0, 0.2, 0); err == nil {
		t.Error("a pass of no time")
	}
	if _, err := s.Pass(steady(1e-5), 10, -0.2, 0); err == nil {
		t.Error("a negative deficit")
	}
	if _, err := (soil.Soil{}).Pass(steady(1e-5), 10, 0.2, 0); err == nil {
		t.Error("an empty soil")
	}
}

func TestTrace(t *testing.T) {
	s := soil.Textures["silt loam"]
	p, _ := pattern.PassAt(pattern.Elliptical, 0.05/(math.Pi*409*409), 405, 8, 0.025)
	res, trace, err := s.Trace(p.Rate, p.Duration, s.Deficit(0.4), 0.002)
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := s.Pass(p.Rate, p.Duration, s.Deficit(0.4), 0.002)
	if res != plain || len(trace) != soil.Steps {
		t.Fatalf("trace %d steps, %+v against %+v", len(trace), res, plain)
	}
	// the soil's capacity only falls, and water stands once the rate passes it
	for i := 1; i < len(trace); i++ {
		if trace[i].Capacity > trace[i-1].Capacity*(1+1e-9) || trace[i].T <= trace[i-1].T {
			t.Fatalf("step %d: %+v after %+v", i, trace[i], trace[i-1])
		}
	}
	if res.Ponding < 0 {
		t.Fatal("an 8 m spray at the end of the lateral never ponded on silt loam")
	}
	for _, x := range trace {
		if x.T < res.Ponding && x.Ponded > 0 {
			t.Fatalf("water stood at %v before ponding at %v", x.T, res.Ponding)
		}
		if x.Ponded > 0.002+1e-15 {
			t.Fatalf("more stood than the hollows hold: %v", x.Ponded)
		}
	}
	if _, _, err := s.Trace(p.Rate, 0, 0.1, 0); err == nil {
		t.Error("a trace of no time")
	}
}
