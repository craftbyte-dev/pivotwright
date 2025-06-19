package config_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/units"
)

const north = `{
  "name": "North quarter",
  "units": "us",
  "spans": [
    {"count": 5, "length": "180 ft", "pipe": "6 5/8", "spacing": "114 in"},
    {"count": 2, "length": "180 ft", "pipe": "6 in"}
  ],
  "overhang": {"length": "82 ft", "pipe": "4 1/2", "spacing": "57 in"},
  "flow": "800 gpm",
  "endPressure": "25 psi",
  "regulator": "15 psi",
  "drop": "8 ft"
}`

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-12*math.Abs(b) }

func TestParse(t *testing.T) {
	f, err := config.Parse([]byte(north))
	if err != nil {
		t.Fatal(err)
	}
	m := f.Machine
	if f.Name != "North quarter" || f.Units != "us" || len(m.Spans) != 7 || m.Name != f.Name {
		t.Fatalf("%+v", f)
	}
	if math.Abs(m.Spans[0].Pipe-6.407*units.Inch) > 1e-12 || math.Abs(m.Spans[6].Pipe-5.782*units.Inch) > 1e-12 {
		t.Errorf("pipes %v and %v", m.Spans[0].Pipe, m.Spans[6].Pipe)
	}
	if m.Spans[6].Spacing != config.DefaultSpacing || m.Overhang.Spacing != 57*units.Inch {
		t.Errorf("spacings %v %v", m.Spans[6].Spacing, m.Overhang.Spacing)
	}
	if math.Abs(m.Length()-(7*180+82)*units.Foot) > 1e-9 {
		t.Errorf("length %v", m.Length())
	}
	s := f.Spec
	if !near(s.Flow, 800*units.Gallon/60) || !near(s.End, 25*units.PSI) || !near(s.Regulator, 15*units.PSI) || !near(s.Drop, 8*units.Foot) {
		t.Errorf("spec %+v", s)
	}
	if hw, ok := s.Conditions.Friction.(hydraulics.HazenWilliams); !ok || hw.C != 130 {
		t.Errorf("friction %v", s.Conditions.Friction)
	}
	if s.Catalog.Name != "plain orifice" {
		t.Errorf("catalog %v", s.Catalog.Name)
	}
}

func TestDefaultsAndFriction(t *testing.T) {
	f, err := config.Parse([]byte(`{"spans": [{"length": "50 m", "pipe": "150 mm", "spacing": "80 m"}],
		"flow": "20 L/s", "endPressure": "140 kPa",
		"friction": {"formula": "darcy-weisbach", "roughness": "0.05 mm"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if f.Units != "metric" || f.Machine.Spans[0].Spacing != 50 || f.Spec.Regulator != 0 {
		t.Errorf("%+v", f)
	}
	if dw, ok := f.Spec.Conditions.Friction.(hydraulics.DarcyWeisbach); !ok || math.Abs(dw.Roughness-5e-5) > 1e-15 {
		t.Errorf("friction %v", f.Spec.Conditions.Friction)
	}
	f, err = config.Parse([]byte(`{"spans": [{"length": "50 m", "pipe": "8 5/8 in"}], "flow": "20 L/s",
		"endPressure": "140 kPa", "friction": {"c": 145}, "catalog": "Plain"}`))
	if err != nil {
		t.Fatal(err)
	}
	if hw := f.Spec.Conditions.Friction.(hydraulics.HazenWilliams); hw.C != 145 {
		t.Errorf("c %v", hw.C)
	}
	f, _ = config.Parse([]byte(`{"spans": [{"length": "50 m", "pipe": "10"}], "flow": "20 L/s",
		"endPressure": "140 kPa", "friction": {"formula": "darcy-weisbach"}}`))
	if dw := f.Spec.Conditions.Friction.(hydraulics.DarcyWeisbach); dw.Roughness != 0.00015 {
		t.Errorf("default roughness %v", dw.Roughness)
	}
}

func TestMistakes(t *testing.T) {
	base := `{"spans": [{"length": "50 m", "pipe": "6 5/8"}], "flow": "20 L/s", "endPressure": "140 kPa"`
	cases := map[string]string{
		``:                                "the file is empty",
		`{"spans": [`:                     "ends before its JSON does",
		"{\n\"spans\": [}":                "line 2:",
		`{"spam": 1}`:                     `unknown key "spam"`,
		`{"spans": 3}`:                    "spans: wanted a []config.rawSpan, found a JSON number",
		`{"spans": []}`:                   "spans: a machine needs at least one span",
		base + `, "units": "imperial"}`:   `units: "imperial" is neither`,
		`{"spans": [{"pipe": "6"}]}`:      "spans[0].length: is needed",
		`{"spans": [{"length": "50 m"}]}`: "spans[0].pipe: is needed",
		`{"spans": [{"length": "50 m", "pipe": "7 1/4"}]}`:                                                     `"7 1/4" is neither a pipe size (10, 8 5/8, 8, 6 5/8, 6, 5 9/16, 4 1/2) nor`,
		`{"spans": [{"length": "50", "pipe": "6"}]}`:                                                           "spans[0].length: \"50\" needs a unit of length",
		`{"spans": [{"length": "-50 m", "pipe": "6"}]}`:                                                        "spans[0].length: -50 m is below zero",
		`{"spans": [{"length": "50 m", "pipe": "6", "count": -2}]}`:                                            "spans[0].count: -2 is not a number",
		`{"spans": [{"length": "50 m", "pipe": "6", "spacing": "0 m"}]}`:                                       "span 1: the outlet spacing must be above zero",
		`{"spans": [{"length": "50 m", "pipe": "6"}], "overhang": {"count": 2, "length": "5 m", "pipe": "6"}}`: "a machine has one overhang",
		`{"spans": [{"length": "50 m", "pipe": "6"}], "overhang": {"pipe": "6"}}`:                              "overhang.length: is needed",
		`{"spans": [{"length": "50 m", "pipe": "6"}]}`:                                                         "flow: is needed",
		`{"spans": [{"length": "50 m", "pipe": "6"}], "flow": "20 L/s"}`:                                       "endPressure: is needed",
		base + `, "regulator": "15"}`:                                                                          "regulator: \"15\" needs a unit",
		base + `, "drop": "tall"}`:                                                                             "drop: \"tall\" is not a length",
		base + `, "catalog": "brass"}`:                                                                         `catalog: no nozzle catalog "brass"`,
		base + `, "friction": {"formula": "manning"}}`:                                                         `friction.formula: "manning" is neither`,
		base + `, "friction": {"c": 300}}`:                                                                     "friction.c: 300 is outside",
		base + `, "friction": {"roughness": "1 mm"}}`:                                                          "Hazen-Williams takes c",
		base + `, "friction": {"formula": "darcy-weisbach", "c": 130}}`:                                        "Darcy-Weisbach takes a roughness",
		base + `, "friction": {"formula": "darcy-weisbach", "roughness": "2 cm"}}`:                             "is not a pipe roughness",
		base + `, "friction": {"formula": "darcy-weisbach", "roughness": "2"}}`:                                "friction.roughness: \"2\" needs a unit",
		base + `} {}`: "more than one JSON value",
	}
	for text, want := range cases {
		_, err := config.Parse([]byte(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  got %v\n  want %q", text, err, want)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "north.json")
	if err := os.WriteFile(path, []byte(north), 0o644); err != nil {
		t.Fatal(err)
	}
	if f, err := config.Load(path); err != nil || f.Name != "North quarter" {
		t.Errorf("%v %v", f.Name, err)
	}
	if _, err := config.Load(filepath.Join(dir, "none.json")); err == nil {
		t.Error("a missing file was read")
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte(`{"spans": []}`), 0o644)
	if _, err := config.Load(bad); err == nil || !strings.HasPrefix(err.Error(), bad+": ") {
		t.Errorf("the error does not name the file: %v", err)
	}
	if names := config.PipeNames(); names[0] != "10" || names[len(names)-1] != "4 1/2" {
		t.Errorf("pipe names %v", names)
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte(north))
	f.Add([]byte(`{"spans": [{"length": "50 m", "pipe": "6"}], "flow": "1 L/s", "endPressure": "1 psi"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := config.Parse(data)
		if err == nil {
			if err := file.Machine.Validate(); err != nil {
				t.Fatalf("a file read without error does not validate: %v", err)
			}
		}
	})
}

func TestJoints(t *testing.T) {
	f, err := config.Parse([]byte(strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "friction": {"c": 135, "joints": 0.4}`, 1)))
	if err != nil || f.Spec.Conditions.Joint != 0.4 {
		t.Errorf("%v %v", f.Spec.Conditions.Joint, err)
	}
	if _, err := config.Parse([]byte(strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "friction": {"joints": 9}`, 1))); err == nil || !strings.Contains(err.Error(), "friction.joints: 9") {
		t.Errorf("%v", err)
	}
}
