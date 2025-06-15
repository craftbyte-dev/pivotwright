package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestTowers(t *testing.T) {
	r := run("towers", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if strings.Count(r.out, "tower ") != 7 || !strings.Contains(r.out, "25.3 psi moderate") || !strings.Contains(r.out, "100%") || !strings.Contains(r.out, " lbf") {
		t.Errorf("%s", r.out)
	}
	m := run("towers", "--units", "metric", "--inflation", "100 kPa", machineFile(t, north))
	if m.code != cli.OK || !strings.Contains(m.out, " kN") || !strings.Contains(m.out, "cm2") || !strings.Contains(m.out, "light") {
		t.Errorf("%+v", m)
	}
}

func TestTowersHardTyres(t *testing.T) {
	r := run("towers", "--inflation", "35 psi", machineFile(t, north))
	if r.code != cli.Findings || !strings.Contains(r.out, "heavy") || !strings.Contains(r.out, "rut a wet track") {
		t.Errorf("%+v", r)
	}
}

func TestTowersMistakes(t *testing.T) {
	path := machineFile(t, north)
	for _, args := range [][]string{
		{"towers", "--inflation", "firm", path},
		{"towers", "--inflation", "0 psi", path},
		{"towers", "--wheels", "6", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("towers", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestTowersOnAWiper(t *testing.T) {
	// a half circle: each tower runs half its circle a pass
	half := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "arc": {"from": 90, "to": 270}`, 1))
	r := run("towers", half)
	if r.code != cli.OK || !strings.Contains(r.out, "track a pass") {
		t.Fatalf("%+v", r)
	}
	// the first tower at 180 ft runs pi x 180 = 565.5 ft
	if !strings.Contains(r.out, "565.5 ft") {
		t.Errorf("%s", r.out)
	}
	if whole := run("towers", machineFile(t, north)); !strings.Contains(whole.out, "1131.0 ft") || !strings.Contains(whole.out, "track a turn") {
		t.Errorf("%s", whole.out)
	}
}
