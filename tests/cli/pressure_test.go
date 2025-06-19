package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestPressureOnLevelGround(t *testing.T) {
	r := run("pressure", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	// a header, the pivot, seven towers and the last outlet
	if len(lines) != 10 || !strings.HasPrefix(strings.TrimSpace(lines[1]), "pivot") || !strings.Contains(lines[9], "last outlet") {
		t.Fatalf("%q", lines)
	}
	if !strings.Contains(lines[1], "36.9 psi") || !strings.Contains(lines[9], "25.0 psi") {
		t.Errorf("pivot %q, end %q", lines[1], lines[9])
	}
	if strings.Contains(r.out, "the field rises") {
		t.Error("level ground has a slope")
	}
}

const sloped = `"drop": "8 ft", "ground": {"slope": "1.5%", "toward": 90}`

func TestPressureOnASlope(t *testing.T) {
	path := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, sloped, 1))
	r := run("pressure", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// 1.5 percent over 1339.6 ft to the last outlet is 20.1 ft, 8.7 psi; pointing downhill
	// the end gains twice that over the uphill design: 25 + 17.4 psi
	for _, want := range []string{
		"the field rises 1.5% toward 90 degrees",
		"pointing uphill: 25.0 psi at the last outlet",
		"pointing downhill: 42.4 psi at the last outlet",
		"20.1 ft",
	} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	// regulators hold the flow the same all the way round
	if strings.Count(r.out, "799.6 gpm through the nozzles") != 3 {
		t.Errorf("flows moved:\n%s", r.out)
	}
	down := run("pressure", "--bearing", "270", path)
	if down.code != cli.OK || !strings.Contains(down.out, "-20.1 ft") {
		t.Errorf("%+v", down)
	}
	if r := run("pressure", "--bearing", "400", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}

func TestUnregulatedOnASlope(t *testing.T) {
	text := strings.Replace(strings.Replace(north, `"drop": "8 ft"`, sloped, 1), `"regulator": "15 psi",`, "", 1)
	r := run("pressure", machineFile(t, text))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// without regulators the downhill position throws more water than the uphill one
	if strings.Count(r.out, "through the nozzles") != 3 || strings.Count(r.out, "799.6 gpm through") > 1 {
		t.Errorf("%s", r.out)
	}
}

func TestStarvedOnASlope(t *testing.T) {
	text := strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "ground": {"slope": "3%"}`, 1)
	r := run("pressure", machineFile(t, text))
	if r.code != cli.OK || strings.Contains(r.out, "regulate") {
		t.Fatalf("designed uphill, a 15 psi package regulates everywhere: %+v", r)
	}
	// a 25 psi regulator wants 30 psi; uphill the end has 25 psi and the 8 ft drop adds
	// 3.5, so the outer regulators fall short there and nowhere else
	text = strings.Replace(text, `"regulator": "15 psi"`, `"regulator": "25 psi"`, 1)
	r = run("pressure", machineFile(t, text))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	for _, line := range strings.Split(r.out, "\n") {
		if strings.HasPrefix(line, "  pointing") && strings.Contains(line, "regulate") != strings.Contains(line, "uphill") {
			t.Errorf("%q", line)
		}
	}
	// a profile is one position, not a slope round the field
	profile := strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "ground": {"profile": [{"at": "0 ft", "height": "0 ft"}, {"at": "1342 ft", "height": "40 ft"}]}`, 1)
	r = run("pressure", machineFile(t, profile))
	if r.code != cli.OK || strings.Contains(r.out, "the field rises") || !strings.Contains(r.out, "39.9 ft") {
		t.Errorf("%+v", r)
	}
}

func TestGroundMistakes(t *testing.T) {
	cases := map[string]string{
		`{"slope": "2%", "profile": []}`:              "a slope or a profile, not both",
		`{"slope": "2"}`:                              `"2" is not a percentage`,
		`{"slope": "-2%"}`:                            "is not a percentage",
		`{"slope": "40%"}`:                            "steeper than a pivot can climb",
		`{"slope": "2%", "toward": 360}`:              "not a compass bearing",
		`{"toward": 90}`:                              "ground.toward: is for a slope",
		`{"profile": [{"height": "1 m"}]}`:            "ground.profile[0].at: is needed",
		`{"profile": [{"at": "1 m"}]}`:                "ground.profile[0].height: is needed",
		`{"profile": [{"at": "1 m", "height": "x"}]}`: "ground.profile[0].height:",
		`{"profile": [{"at": "1 m", "height": "1 m"}, {"at": "1 m", "height": "2 m"}]}`: "radii must rise",
	}
	for g, want := range cases {
		path := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "ground": `+g, 1))
		if r := run("pressure", path); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", g, r)
		}
	}
	if r := run("pressure", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestPressureAround(t *testing.T) {
	path := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, sloped, 1))
	r := run("pressure", "--around", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 13 {
		t.Fatalf("%q", lines)
	}
	// uphill at 90 the end stands 20.1 ft up at 25 psi; downhill at 270, 20.1 ft down
	for _, l := range lines {
		f := strings.Fields(l)
		switch f[0] {
		case "90":
			if f[1] != "20.1" || f[3] != "25.0" {
				t.Errorf("%q", l)
			}
		case "270":
			if f[1] != "-20.1" || f[3] != "42.4" {
				t.Errorf("%q", l)
			}
		}
	}
	// a wiper only shows the bearings on its arc
	wiper := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, sloped+`, "arc": {"from": 0, "to": 180}`, 1))
	if w := run("pressure", "--around", wiper); strings.Count(w.out, "\n") != 8 {
		t.Errorf("%s", w.out)
	}
	if r := run("pressure", "--around", machineFile(t, north)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	starved := strings.Replace(strings.Replace(north, `"drop": "8 ft"`, sloped, 1), `"regulator": "15 psi"`, `"regulator": "25 psi"`, 1)
	if r := run("pressure", "--around", machineFile(t, starved)); r.code != cli.Findings {
		t.Errorf("%+v", r)
	}
}

func TestPressureAroundMetric(t *testing.T) {
	path := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, sloped, 1))
	r := run("pressure", "--around", "--units", "metric", path)
	if r.code != cli.OK || !strings.Contains(r.out, " kPa") || !strings.Contains(r.out, "6.1 m") || !strings.Contains(r.out, "0 regulators") {
		t.Errorf("%+v", r)
	}
	if h := run("help", "pressure"); !strings.Contains(h.out, "--around") {
		t.Errorf("%s", h.out)
	}
}

// Joints at the towers cost pressure, so the package asks more of the pivot.
func TestJointsRaiseThePivotPressure(t *testing.T) {
	plain := run("package", machineFile(t, north))
	joints := run("package", machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "friction": {"joints": 1}`, 1)))
	if joints.code != cli.OK || pivotPressure(t, joints.out) <= pivotPressure(t, plain.out) {
		t.Errorf("%s against %s", pivotPressure(t, joints.out), pivotPressure(t, plain.out))
	}
}
