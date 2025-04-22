package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestMapToTheScreen(t *testing.T) {
	r := run("map", machineFile(t, north))
	if r.code != cli.OK || !strings.HasPrefix(r.out, "<svg") || !strings.Contains(r.out, "North quarter") || strings.Contains(r.out, "<polygon points=\"40") {
		t.Errorf("%+v", r)
	}
	// a quarter of 1342 ft is 335 ft, so the bar is 200 ft
	if !strings.Contains(r.out, ">200 ft<") {
		t.Errorf("scale bar in\n%s", r.out)
	}
	if m := run("map", "--units", "metric", machineFile(t, north)); !strings.Contains(m.out, ">100 m<") {
		t.Errorf("metric bar in\n%s", m.out)
	}
}

func TestMapToAFile(t *testing.T) {
	text := withField(quarterField + `, "endGun": {"nozzle": "0.6 in", "booster": "25 psi"}`)
	out := filepath.Join(t.TempDir(), "plan.svg")
	r := run("map", "--out", out, machineFile(t, text))
	if r.code != cli.OK || r.out != "" || !strings.Contains(r.err, "wrote "+out) {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	// the field, the arrow head, four gun arcs
	if strings.Count(string(data), "<polygon") != 2 || strings.Count(string(data), "<path") != 4 {
		t.Errorf("%s", data)
	}
	if r := run("map", "--out", filepath.Join(t.TempDir(), "no", "such", "plan.svg"), machineFile(t, text)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("map", "/no/file.json"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
