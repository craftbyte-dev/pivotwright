package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
	"github.com/craftbyte-dev/pivotwright/version"
)

func TestOverviewAndVersion(t *testing.T) {
	r := run()
	if r.code != cli.Usage || !strings.Contains(r.err, "commands:") || !strings.Contains(r.err, "package") {
		t.Errorf("%+v", r)
	}
	for _, v := range []string{"version", "--version"} {
		if r := run(v); r.code != cli.OK || r.out != "pivotwright "+version.Number+"\n" {
			t.Errorf("%s: %+v", v, r)
		}
	}
	if r := run("help"); r.code != cli.OK || !strings.Contains(r.out, "info") {
		t.Errorf("%+v", r)
	}
	if r := run("frobnicate"); r.code != cli.Usage || !strings.Contains(r.err, `no command "frobnicate"`) {
		t.Errorf("%+v", r)
	}
}

func TestHelpForACommand(t *testing.T) {
	r := run("help", "package")
	if r.code != cli.OK || !strings.Contains(r.out, "usage: pivotwright package") || !strings.Contains(r.out, "--json") || !strings.Contains(r.out, "--units") {
		t.Errorf("%+v", r)
	}
	if r := run("help", "nothing"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("info", "-h"); r.code != cli.OK || !strings.HasPrefix(r.out, "usage: pivotwright info") {
		t.Errorf("%+v", r)
	}
}

func TestUsageMistakes(t *testing.T) {
	path := machineFile(t, north)
	cases := [][]string{
		{"info"},
		{"info", path, path},
		{"info", "--bogus", path},
		{"info", "--units", "imperial", path},
	}
	for _, args := range cases {
		if r := run(args...); r.code != cli.Usage || !strings.Contains(r.err, "usage:") {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("info", "/no/such/machine.json"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestInfo(t *testing.T) {
	r := run("info", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{
		"North quarter",
		"7 spans and 82.0 ft of overhang, 1342.0 ft to the end of the lateral",
		"towers at 180.0, 360.0, 540.0, 720.0, 900.0, 1080.0, 1260.0 ft",
		"a full turn waters 129.9 ac",
		"system flow 800.0 gpm, 6.16 gpm/ac",
	} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	m := run("info", "--units", "metric", machineFile(t, with("name", `""`)))
	if !strings.Contains(m.out, "(unnamed machine)") || !strings.Contains(m.out, "409.0 m to the end") || !strings.Contains(m.out, "L/s per ha") {
		t.Errorf("%+v", m)
	}
}

func TestInfoSpeed(t *testing.T) {
	r := run("info", machineFile(t, withSpeed))
	if !strings.Contains(r.out, "the last tower runs 9.0 ft/min, a turn at full speed in 14.7 h") {
		t.Errorf("%s", r.out)
	}
	drive := strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "drive": {"centre": 40, "wheel": 52, "tyre": "11.2-38"}`, 1)
	if r := run("info", "--units", "metric", machineFile(t, drive)); !strings.Contains(r.out, "3.68 m/min") {
		t.Errorf("%s", r.out)
	}
}

func TestHelpFiles(t *testing.T) {
	r := run("help", "files")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// every key the reader takes is in the help
	for _, key := range []string{"name", "units", "spans", "overhang", "flow", "endPressure", "regulator", "drop", "friction", "catalog", "speed", "drive", "ground", "sprinkler", "soil", "season", "supply", "field", "endGun"} {
		if !strings.Contains(r.out, "  "+key+" ") {
			t.Errorf("help files does not describe %q", key)
		}
	}
	if !strings.Contains(run().err, "pivotwright help files") {
		t.Error("the overview does not point to help files")
	}
	if r := run("pump", machineFile(t, north)); !strings.Contains(r.err, "pivotwright help files shows how") {
		t.Errorf("%+v", r)
	}
}

func TestHelpTopics(t *testing.T) {
	u := run("help", "units")
	if u.code != cli.OK || !strings.Contains(u.out, "pressure  bar, ft head, kpa, m head, mh2o, mpa, pa, psi") || strings.Count(u.out, "\n") != 9 {
		t.Errorf("%+v", u)
	}
	c := run("help", "crops")
	if c.code != cli.OK || strings.Count(c.out, "\n") != 11 || !strings.Contains(c.out, "sugar beet") || !strings.Contains(c.out, "30 40 50 30") {
		t.Errorf("%+v", c)
	}
	s := run("help", "soils")
	lines := strings.Split(strings.TrimSpace(s.out), "\n")
	if s.code != cli.OK || len(lines) != 12 || !strings.HasPrefix(strings.TrimSpace(lines[1]), "sand") || !strings.HasPrefix(strings.TrimSpace(lines[11]), "clay") {
		t.Errorf("%+v", s)
	}
	if !strings.Contains(run().err, "help files, units, crops or soils") {
		t.Error("the overview does not name the topics")
	}
}
