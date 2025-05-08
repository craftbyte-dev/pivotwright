package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

// a machine kept off a farmyard, sweeping three quarters of its circle
var partCircle = strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "arc": {"from": 45, "to": 315}`, 1)

func TestPartCircleInfo(t *testing.T) {
	r := run("info", machineFile(t, partCircle))
	for _, want := range []string{"the arc from 45 to 315 degrees, 270 of the circle, waters 97.4 ac", "8.21 gpm/ac", "a pass over the arc at full speed in 11.0 h"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
}

func TestPartCircleDepthAndCapacity(t *testing.T) {
	path := machineFile(t, partCircle)
	r := run("depth", path)
	// the same depth a pass as a full turn, in three quarters of the time
	if !strings.Contains(r.out, "timer") || !strings.Contains(r.out, "pass") || !strings.Contains(r.out, "11.0 h") || !strings.Contains(r.out, "0.20 in") {
		t.Errorf("%s", r.out)
	}
	if !strings.Contains(r.out, "running all day puts on 0.44 in") {
		t.Errorf("%s", r.out)
	}
	c := run("capacity", "--peak", "8 mm", "--hours", "22", path)
	if c.code != cli.OK || !strings.Contains(c.out, "keeps up") {
		t.Errorf("three quarters of the circle keeps up where the whole did not: %+v", c)
	}
}

func TestArcMistakes(t *testing.T) {
	for arc, want := range map[string]string{
		`{"from": 10}`:            "give the bearings",
		`{"from": 10, "to": 400}`: "400 is not a compass bearing",
		`{"from": 10, "to": 15}`:  "too little",
	} {
		text := strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "arc": `+arc, 1)
		if r := run("info", machineFile(t, text)); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", want, r)
		}
	}
}

func TestPartCircleField(t *testing.T) {
	text := strings.Replace(partCircle, `"arc"`, quarterField+`, "endGun": {"nozzle": "0.6 in", "booster": "25 psi"}, "arc"`, 1)
	r := run("field", machineFile(t, text))
	if r.code != cli.OK || !strings.Contains(r.out, "the arc waters") || !strings.Contains(r.out, "beyond the arc") {
		t.Fatalf("%+v", r)
	}
	// the gun keeps to the arc: no arc reaches into the north corner, 315 to 45
	runs := r.out[strings.Index(r.out, "runs from"):]
	if strings.Contains(runs[:strings.Index(runs, "\n")], "343.0") {
		t.Errorf("the gun runs off the arc: %s", runs)
	}
	m := run("map", machineFile(t, text))
	if !strings.Contains(m.out, " Z\"") {
		t.Errorf("no wedge in the plan")
	}
}

func TestPartCircleSchedule(t *testing.T) {
	text := strings.Replace(partCircle, `"arc"`, `"soil": {"texture": "sand"}, "season": `+maizeSeason+`, "hours": 1}, "arc"`, 1)
	r := run("schedule", machineFile(t, text), julyWeather)
	if r.code != cli.Findings || !strings.Contains(r.out, "the worst sector") {
		t.Errorf("%+v", r)
	}
}
