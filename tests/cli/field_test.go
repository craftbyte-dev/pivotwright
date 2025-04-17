package cli_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

// a quarter section, half a mile square, the pivot in the middle
const quarterField = `"field": {"unit": "ft", "pivot": [1320, 1320], "boundary": [[0, 0], [2640, 0], [2640, 2640], [0, 2640]]}`

func withField(extra string) string {
	return strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", `+extra, 1)
}

func TestFieldWithoutAGun(t *testing.T) {
	r := run("field", machineFile(t, withField(quarterField)))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// 160 acres, of which the 1342 ft circle is 129.9; it reaches past the 1320 ft edge
	for _, want := range []string{"the field is 160.0 ac", "lies outside the boundary", "is left dry beyond the circle"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	if strings.Contains(r.out, "end gun") {
		t.Error("an end gun without one")
	}
}

func TestFieldWithAGun(t *testing.T) {
	text := withField(quarterField + `, "endGun": {"nozzle": "0.6 in", "booster": "25 psi"}`)
	r := run("field", machineFile(t, text))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"end gun:", "at 50.0 psi throws", "runs from", "degrees,", "waters", "thrown past the boundary"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	// one arc to each corner
	runs := r.out[strings.Index(r.out, "runs from"):]
	if n := strings.Count(runs[:strings.Index(runs, "\n")], " to "); n != 4 {
		t.Errorf("%d arcs in\n%s", n, r.out)
	}
	p := run("package", machineFile(t, text))
	if !strings.Contains(p.out, "with the end gun running:") {
		t.Errorf("%s", p.out)
	}
	// the gun's flow runs down the lateral, so the pivot needs more pressure
	plain := run("package", machineFile(t, north))
	if pivotPressure(t, p.out) <= pivotPressure(t, plain.out) {
		t.Errorf("the gun cost no pressure")
	}
}

func pivotPressure(t *testing.T, out string) string {
	t.Helper()
	i := strings.Index(out, "pivot pressure ")
	if i < 0 {
		t.Fatal(out)
	}
	return strings.Fields(out[i+len("pivot pressure "):])[0]
}

func TestFieldTooSmallForTheGun(t *testing.T) {
	// a field near enough round, 18 ft past the circle: the gun's 77 ft strip is never
	// half field
	var corners []string
	for i := 0; i < 36; i++ {
		a := float64(i) * math.Pi / 18
		corners = append(corners, fmt.Sprintf("[%.1f, %.1f]", 1360*math.Cos(a), 1360*math.Sin(a)))
	}
	round := `"field": {"unit": "ft", "pivot": [0, 0], "boundary": [` + strings.Join(corners, ", ") + `]}`
	r := run("field", machineFile(t, withField(round+`, "endGun": {"nozzle": "0.6 in"}`)))
	if r.code != cli.OK || !strings.Contains(r.out, "nowhere reaches far enough") {
		t.Errorf("%+v", r)
	}
}

func TestFieldMistakes(t *testing.T) {
	if r := run("field", machineFile(t, north)); r.code != cli.Failed || !strings.Contains(r.err, `gives no "field"`) {
		t.Errorf("%+v", r)
	}
	cases := map[string]string{
		`"field": {"pivot": [0, 0]}`:                                                         "field.unit: is needed",
		`"field": {"unit": "chain", "pivot": [0, 0]}`:                                        `"chain" is not a unit`,
		`"field": {"unit": "m", "pivot": [0]}`:                                               "field.pivot: give the pivot point",
		`"field": {"unit": "m", "pivot": [0, 0], "boundary": [[0, 0]]}`:                      "field.boundary: a boundary needs",
		`"field": {"unit": "m", "pivot": [50, 50], "boundary": [[0, 0], [10, 0], [10, 10]]}`: "outside the boundary",
		quarterField + `, "endGun": {}`:                                                      "endGun.nozzle: is needed",
		quarterField + `, "endGun": {"nozzle": "3 in"}`:                                      "is not an end gun nozzle",
		quarterField + `, "endGun": {"nozzle": "0.6 in", "booster": "lots"}`:                 "endGun.booster",
		quarterField + `, "endGun": {"nozzle": "0.6 in", "cover": 2}`:                        "endGun.cover",
	}
	for extra, want := range cases {
		if r := run("field", machineFile(t, withField(extra))); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", want, r)
		}
	}
}
