package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestFlowtestRight(t *testing.T) {
	r := run("flowtest", "--flow", "805 gpm", "--pressure", "36.9 psi", machineFile(t, north))
	if r.code != cli.OK || !strings.Contains(r.out, "should pass 799.6 gpm; the meter reads 805.0 gpm, 0.7% over") || !strings.Contains(r.out, "passes what it should") {
		t.Errorf("%+v", r)
	}
}

func TestFlowtestWorn(t *testing.T) {
	r := run("flowtest", "--flow", "900 gpm", "--pressure", "37 psi", machineFile(t, north))
	// 900 over 799.6 is 12.6 percent, a bore 6.1 percent wider
	if r.code != cli.Findings || !strings.Contains(r.out, "12.6% over") || !strings.Contains(r.out, "6.1% bigger in the bore") {
		t.Errorf("%+v", r)
	}
}

func TestFlowtestShortAndStarved(t *testing.T) {
	r := run("flowtest", "--flow", "600 gpm", "--pressure", "24 psi", machineFile(t, north))
	if r.code != cli.Findings || !strings.Contains(r.out, "under") || !strings.Contains(r.out, "the gauge reads 24.0 psi against the 36.9 psi") || !strings.Contains(r.out, "cannot regulate") || !strings.Contains(r.out, "blocked nozzles") {
		t.Errorf("%+v", r)
	}
	// with the end gun on, its flow is part of what the meter should read
	gun := withField(quarterField + `, "endGun": {"nozzle": "0.6 in", "booster": "25 psi"}`)
	g := run("flowtest", "--flow", "875 gpm", "--pressure", "40 psi", machineFile(t, gun))
	if g.code != cli.OK {
		t.Errorf("%+v", g)
	}
}

func TestFlowtestMistakes(t *testing.T) {
	path := machineFile(t, north)
	for _, args := range [][]string{
		{"flowtest", path},
		{"flowtest", "--flow", "800 gpm", path},
		{"flowtest", "--flow", "lots", "--pressure", "30 psi", path},
		{"flowtest", "--flow", "800 gpm", "--pressure", "high", path},
		{"flowtest", "--flow", "800 gpm", "--pressure", "30 psi", "--tolerance", "0", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("flowtest", "--flow", "800 gpm", "--pressure", "30 psi", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
