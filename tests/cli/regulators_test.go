package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestRegulators(t *testing.T) {
	r := run("regulators", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 11 {
		t.Fatalf("%q", lines)
	}
	// 25 psi at the end plus 8 ft of drop is 28.5 psi: a 20 psi regulator wants 25 and
	// holds, a 25 psi one wants 30 and does not
	if !strings.Contains(r.out, "the highest setting that regulates everywhere is 20.0 psi") {
		t.Errorf("%s", r.out)
	}
	// the largest nozzle is on the last span, not the overhang's closer outlets
	if !strings.Contains(lines[3], "#5 to #39.5") {
		t.Errorf("15 psi row %q", lines[3])
	}
	for _, l := range lines[1:9] {
		f := strings.Fields(l)
		if len(f) < 4 {
			continue
		}
		if (f[0] == "25.0" || f[0] == "30.0") && f[3] == "0" {
			t.Errorf("%q: a setting above 28.5 psi regulates everywhere", l)
		}
	}
}

func TestNoSettingRegulates(t *testing.T) {
	r := run("regulators", machineFile(t, strings.Replace(with("endPressure", `"5 psi"`), `"drop": "8 ft"`, `"drop": "0 ft"`, 1)))
	if r.code != cli.Findings || !strings.Contains(r.out, "no setting regulates all the way out at 5.0 psi") {
		t.Errorf("%+v", r)
	}
	if r := run("regulators", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
