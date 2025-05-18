package cli_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestNozzleChart(t *testing.T) {
	r := run("nozzles", "--at", "20 psi", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	// a title, a gap, a header and the 48 whole sizes from #3 to #50
	if len(lines) != 51 || !strings.Contains(lines[0], "plain orifice nozzles, discharge coefficient 0.96") || !strings.Contains(lines[2], "at 15.0 psi") || !strings.Contains(lines[2], "at 20.0 psi") {
		t.Fatalf("%q", lines[:4])
	}
	if !strings.Contains(lines[3], "#3") || !strings.Contains(lines[3], "0.023 in") || !strings.Contains(lines[50], "#50") {
		t.Errorf("%q %q", lines[3], lines[50])
	}
}

func TestOwnCatalog(t *testing.T) {
	text := strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "catalog": {"name": "brass", "cd": 0.94, "min": 10, "max": 40, "step": 2}`, 1)
	r := run("nozzles", "--units", "metric", machineFile(t, text))
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if r.code != cli.OK || len(lines) != 19 || !strings.Contains(lines[0], "brass nozzles, discharge coefficient 0.94") || !strings.Contains(lines[3], "#10") || !strings.Contains(lines[3], " mm") {
		t.Errorf("%+v", r)
	}
	// the package is designed from it: every nozzle an even number
	p := run("package", machineFile(t, text))
	if p.code != cli.OK || regexp.MustCompile(`#\d*[13579](\.\d+)? `).MatchString(p.out) || !strings.Contains(p.out, "#") {
		t.Errorf("%s", p.out)
	}
	unregulated := run("nozzles", machineFile(t, strings.Replace(north, `"regulator": "15 psi",`, "", 1)))
	if !strings.Contains(unregulated.out, "at 25.0 psi") {
		t.Errorf("%s", unregulated.out)
	}
}

func TestCatalogMistakes(t *testing.T) {
	cases := map[string]string{
		`"brass"`:                         `no nozzle catalog "brass"`,
		`{"cd": 2, "min": 3, "max": 9}`:   "catalog.cd: 2",
		`{"min": 9, "max": 3}`:            "sizes from #9 to #3",
		`{"min": 3, "max": 9, "step": 3}`: "catalog.step: 3",
		`{"min": 3, "max": 9, "size": 3}`: "catalog: a name or",
		`7`:                               "catalog: a name or",
	}
	for cat, want := range cases {
		text := strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "catalog": `+cat, 1)
		if r := run("nozzles", machineFile(t, text)); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", want, r)
		}
	}
	if r := run("nozzles", "--at", "x", machineFile(t, north)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("nozzles", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
