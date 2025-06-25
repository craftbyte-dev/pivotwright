package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestReportOfAPlainMachine(t *testing.T) {
	r := run("report", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"# North quarter", "Worked out by pivotwright", "## The machine", "## Sprinkler package", "## Pressure along the lateral", "## Predicted uniformity", "## Towers", "## Regulator settings", "## Sensitivity", "## Slips", "nothing found"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, absent := range []string{"## Timer chart", "## Runoff", "## The field", "## Pump", "## Findings"} {
		if strings.Contains(r.out, absent) {
			t.Errorf("%q without the file asking for it", absent)
		}
	}
	if strings.Count(r.out, "```") != 16 {
		t.Errorf("%d fences", strings.Count(r.out, "```"))
	}
}

func TestReportOfEverything(t *testing.T) {
	text := strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "soil": {"texture": "clay loam"}, "supply": `+wellSupply+`, `+quarterField, 1)
	out := filepath.Join(t.TempDir(), "report.md")
	r := run("report", "--units", "metric", "--depth", "25 mm", "--out", out, machineFile(t, text))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(out)
	doc := string(data)
	for _, want := range []string{"## Timer chart", "## Runoff", "## The field", "## Pump", "## Findings", "- Runoff: see above", " mm"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q in\n%s", want, doc)
		}
	}
}

func TestReportMistakes(t *testing.T) {
	if r := run("report", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("report", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed || !strings.Contains(r.err, "sprinkler package:") {
		t.Errorf("%+v", r)
	}
	unnamed := run("report", machineFile(t, with("name", `""`)))
	if !strings.HasPrefix(unnamed.out, "# Machine report") {
		t.Errorf("%q", unnamed.out[:40])
	}
}

func TestReportOnly(t *testing.T) {
	r := run("report", "--only", "package, lint", machineFile(t, north))
	if r.code != cli.OK || !strings.Contains(r.out, "## Sprinkler package") || !strings.Contains(r.out, "## Slips") || strings.Contains(r.out, "## The machine") || strings.Count(r.out, "## ") != 2 {
		t.Errorf("%+v", r)
	}
	if r := run("report", "--only", "weather", machineFile(t, north)); r.code != cli.Usage || !strings.Contains(r.err, `no section "weather"`) {
		t.Errorf("%+v", r)
	}
	// a slip the lint finds makes the report a finding
	slip := run("report", "--only", "lint", machineFile(t, with("regulator", `"25 psi"`)))
	if slip.code != cli.Findings || !strings.Contains(slip.out, "- Slips: see above") {
		t.Errorf("%+v", slip)
	}
	// an open package has no regulator section
	open := run("report", machineFile(t, strings.Replace(north, `"regulator": "15 psi",`, "", 1)))
	if strings.Contains(open.out, "## Regulator settings") {
		t.Error("regulator settings for an open package")
	}
}

func TestReportSummary(t *testing.T) {
	r := run("report", "--only", "info", machineFile(t, north))
	for _, want := range []string{"| | |\n|---|---|\n", "| length | 1342.0 ft |", "| flow | 799.6 gpm, 6.16 gpm/ac |", "| pivot pressure | 36.9 psi for 25.0 psi at the end |", "| predicted CU | 95.9% |",
		"| nozzles | 149, #5 to #39.5, 1 plugged |"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	m := run("report", "--only", "info", "--units", "metric", machineFile(t, north))
	if !strings.Contains(m.out, "| length | 409.0 m |") {
		t.Errorf("%s", m.out)
	}
}
