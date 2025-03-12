package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

var withSpeed = strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "speed": "9 ft/min"`, 1)

func TestDepthChart(t *testing.T) {
	r := run("depth", machineFile(t, withSpeed))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(r.out, "\n")
	// the last tower at 1260 ft takes 14.7 hours at 9 ft/min, and puts on 0.20 in; the
	// package passes 799.6 gpm, so an inch wants 19.9 percent
	if !strings.Contains(lines[1], "100%") || !strings.Contains(lines[1], "14.7 h") || !strings.Contains(lines[1], "0.20 in") {
		t.Errorf("full speed row %q", lines[1])
	}
	if !strings.Contains(r.out, "50%") || !strings.Contains(r.out, "29.3 h") || !strings.Contains(r.out, "running all day puts on 0.33 in") {
		t.Errorf("%s", r.out)
	}
}

func TestDepthWanted(t *testing.T) {
	path := machineFile(t, withSpeed)
	r := run("depth", "--depth", "1 in", path)
	if r.code != cli.OK || !strings.Contains(r.out, "1.00 in in a turn: set the timer to 19.9 percent; a turn takes 73.5 h") {
		t.Errorf("%+v", r)
	}
	r = run("depth", "--units", "metric", "--depth", "25.4 mm", path)
	if r.code != cli.OK || !strings.Contains(r.out, "25.4 mm in a turn") {
		t.Errorf("%+v", r)
	}
	if r := run("depth", "--depth", "0.1 in", path); r.code != cli.Failed || !strings.Contains(r.err, "cannot be applied in one turn") {
		t.Errorf("%+v", r)
	}
	if r := run("depth", "--depth", "lots", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}

func TestDepthNeedsASpeed(t *testing.T) {
	if r := run("depth", machineFile(t, north)); r.code != cli.Failed || !strings.Contains(r.err, `gives no "speed"`) {
		t.Errorf("%+v", r)
	}
	fast := strings.Replace(withSpeed, "9 ft/min", "40 ft/min", 1)
	if r := run("depth", machineFile(t, fast)); r.code != cli.Failed || !strings.Contains(r.err, "faster than any pivot tower") {
		t.Errorf("%+v", r)
	}
	if r := run("depth", machineFile(t, strings.Replace(withSpeed, "9 ft/min", "9", 1))); r.code != cli.Failed || !strings.Contains(r.err, "speed:") {
		t.Errorf("%+v", r)
	}
	if r := run("depth", machineFile(t, strings.Replace(withSpeed, "800 gpm", "90000 gpm", 1))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
