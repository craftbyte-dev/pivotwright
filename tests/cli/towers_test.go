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
