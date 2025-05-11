package cli_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestCompare(t *testing.T) {
	a := machineFile(t, north)
	rot := strings.Replace(strings.Replace(north, `"North quarter"`, `"North quarter rotators"`, 1), `"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "rotator"}`, 1)
	b := machineFile(t, strings.Replace(rot, `"regulator": "15 psi",`, "", 1))
	r := run("compare", a, b)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 13 || !strings.Contains(lines[0], "North quarter rotators") {
		t.Fatalf("%q", lines)
	}
	for _, want := range []string{"regulators", "15.0 psi", "none", "predicted CU", "peak rate at the end"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	// a rotator's 14 m band lands water more gently than a spray's 8 m: the same flow at
	// the same radius over 8/14 of the width
	peaks := strings.Fields(lines[12])
	spray, err1 := strconv.ParseFloat(peaks[len(peaks)-4], 64)
	rotator, err2 := strconv.ParseFloat(peaks[len(peaks)-2], 64)
	if err1 != nil || err2 != nil || math.Abs(rotator/spray-8.0/14) > 0.01 {
		t.Errorf("%q", lines[12])
	}
}

func TestCompareMistakes(t *testing.T) {
	a := machineFile(t, north)
	if r := run("compare", a); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("compare", a, "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("compare", a, machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed || !strings.Contains(r.err, "machine.json:") {
		t.Errorf("%+v", r)
	}
	unnamed := run("compare", "--units", "metric", a, machineFile(t, with("name", `""`)))
	if unnamed.code != cli.OK || !strings.Contains(unnamed.out, "machine.json") {
		t.Errorf("%+v", unnamed)
	}
}
