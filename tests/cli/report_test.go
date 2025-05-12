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
	for _, want := range []string{"# North quarter", "Worked out by pivotwright", "## The machine", "## Sprinkler package", "## Pressure along the lateral", "## Predicted uniformity", "## Towers"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, absent := range []string{"## Timer chart", "## Runoff", "## The field", "## Pump", "## Findings"} {
		if strings.Contains(r.out, absent) {
			t.Errorf("%q without the file asking for it", absent)
		}
	}
	if strings.Count(r.out, "```") != 10 {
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
