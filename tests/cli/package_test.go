package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestPackageChart(t *testing.T) {
	r := run("package", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if !strings.Contains(lines[0], "outlet") || !strings.Contains(lines[0], "at nozzle") {
		t.Errorf("header %q", lines[0])
	}
	if !strings.Contains(r.out, "plug") || !strings.Contains(r.out, "near the pivot plugged") {
		t.Error("no plugged outlets near the pivot")
	}
	if !strings.Contains(r.out, "for 25.0 psi at the last outlet") || !strings.Contains(r.out, "15.0 psi") {
		t.Errorf("summary:\n%s", r.out[len(r.out)-300:])
	}
}

func TestPackageJSON(t *testing.T) {
	r := run("package", "--json", "--units", "metric", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var doc struct {
		Machine    string  `json:"machine"`
		Inlet      float64 `json:"inlet_kPa"`
		Flow       float64 `json:"flow_L_s"`
		Sprinklers []struct {
			Outlet int     `json:"outlet"`
			Nozzle string  `json:"nozzle"`
			Flow   float64 `json:"flow_L_min"`
		} `json:"sprinklers"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	// 800 gpm is 50.5 L/s
	if doc.Machine != "North quarter" || doc.Flow < 49.5 || doc.Flow > 51.5 || doc.Inlet <= 172 {
		t.Errorf("%+v", doc)
	}
	if doc.Sprinklers[0].Nozzle != "plug" || !strings.HasPrefix(doc.Sprinklers[len(doc.Sprinklers)-1].Nozzle, "#") {
		t.Errorf("first %v, last %v", doc.Sprinklers[0], doc.Sprinklers[len(doc.Sprinklers)-1])
	}
}

func TestStarvedRegulatorsAreFindings(t *testing.T) {
	// a 25 psi regulator under a 25 psi end pressure cannot regulate at the end
	r := run("package", machineFile(t, with("regulator", `"25 psi"`)))
	if r.code != cli.Findings || !strings.Contains(r.out, "regulators with too little pressure to regulate") {
		t.Errorf("%+v", r)
	}
	if r := run("package", machineFile(t, with("flow", `"80000 gpm"`))); r.code != cli.Failed || !strings.Contains(r.err, "beyond the largest") {
		t.Errorf("%+v", r)
	}
	if r := run("package", "--json"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("package", "--units", "x", machineFile(t, north)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
