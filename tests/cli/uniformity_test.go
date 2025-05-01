package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestUniformity(t *testing.T) {
	path := machineFile(t, strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "sprinkler": {"type": "rotator"}`, 1))
	r := run("uniformity", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"rotator with 45.9 ft wetted, cans every 3 ft from 134.2 ft", "at 50% timer the mean catch is 0.40 in", "CU 9", "span 1   134.2 ft", "span 7", "overhang"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	m := run("uniformity", "--units", "metric", "--timer", "25", "--from", "50 m", path)
	if m.code != cli.OK || !strings.Contains(m.out, "cans every 1 m from 50.0 m") || !strings.Contains(m.out, "at 25% timer") {
		t.Errorf("%+v", m)
	}
}

func TestUniformityNarrowThrow(t *testing.T) {
	// LEPA bubblers a metre across, on outlets 9.5 ft apart, water in bands
	path := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "lepa"}`, 1))
	r := run("uniformity", path)
	if r.code != cli.Findings || !strings.Contains(r.out, "should score below the 85%") || strings.Contains(r.out, "mean catch") {
		t.Errorf("%+v", r)
	}
}

func TestUniformityMistakes(t *testing.T) {
	path := machineFile(t, north)
	for _, args := range [][]string{
		{"uniformity", "--timer", "0", path},
		{"uniformity", "--from", "near", path},
		{"uniformity", "--from", "0 m", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("uniformity", "--from", "2000 m", path); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("uniformity", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("uniformity", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
