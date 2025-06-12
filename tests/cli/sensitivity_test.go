package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestSensitivity(t *testing.T) {
	r := run("sensitivity", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 6 || !strings.Contains(lines[1], "as designed") || !strings.Contains(lines[1], "36.9 psi") || !strings.Contains(lines[1], "799.6 gpm") {
		t.Fatalf("%q", lines)
	}
	// a higher end pressure wants a higher pivot pressure, more flow wants bigger nozzles
	if !strings.Contains(lines[2], "end pressure 10% lower") || !strings.Contains(lines[3], "end pressure 10% higher") {
		t.Errorf("%q", lines)
	}
	lo, hi := pivotPressure(t, "pivot pressure "+strings.Fields(lines[2])[4]), pivotPressure(t, "pivot pressure "+strings.Fields(lines[3])[4])
	if lo >= hi {
		t.Errorf("pressures %s and %s", lo, hi)
	}
	if !strings.Contains(lines[5], "880.") {
		t.Errorf("ten percent more flow %q", lines[5])
	}
	m := run("sensitivity", "--by", "20", "--units", "metric", machineFile(t, north))
	if m.code != cli.OK || !strings.Contains(m.out, "flow 20% higher") || !strings.Contains(m.out, " kPa") {
		t.Errorf("%+v", m)
	}
}

func TestSensitivityMistakes(t *testing.T) {
	if r := run("sensitivity", "--by", "0", machineFile(t, north)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("sensitivity", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	// near the top of the catalog, more flow leaves no nozzle big enough
	big := machineFile(t, with("flow", `"1250 gpm"`))
	if r := run("sensitivity", "--by", "40", big); r.code != cli.OK || !strings.Contains(r.out, "no package fits") {
		t.Errorf("%+v", r)
	}
}
