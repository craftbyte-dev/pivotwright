package cli_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func onSoil(soil, sprinkler string) string {
	extra := `"drop": "8 ft", "soil": ` + soil
	if sprinkler != "" {
		extra += `, "sprinkler": ` + sprinkler
	}
	return strings.Replace(north, `"drop": "8 ft"`, extra, 1)
}

func TestRunoffOnSand(t *testing.T) {
	r := run("runoff", "--depth", "1 in", machineFile(t, onSoil(`{"texture": "sand"}`, `{"type": "rotator"}`)))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "1.00 in of rotator on sand, 45.9 ft wetted, the soil 40% of the way") {
		t.Errorf("%s", r.out)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 11 || !strings.Contains(lines[10], "last outlet") || !strings.Contains(lines[10], "never") || !strings.HasSuffix(strings.TrimSpace(lines[10]), "0.0%") {
		t.Errorf("%q", lines)
	}
}

func TestRunoffOnClayLoam(t *testing.T) {
	path := machineFile(t, onSoil(`{"texture": "clay loam", "wetness": 0.5}`, `{"type": "spray"}`))
	r := run("runoff", "--depth", "1 in", path)
	if r.code != cli.Findings || !strings.Contains(r.out, "runs off, more than the 2.0% allowed") {
		t.Fatalf("%+v", r)
	}
	// the rate rises with radius, and the runoff with it
	shares := runoffShares(t, r.out)
	for i := 1; i < len(shares); i++ {
		if shares[i] < shares[i-1] {
			t.Errorf("runoff falls going out: %v", shares)
		}
	}
	if shares[len(shares)-1] <= shares[0] {
		t.Errorf("%v", shares)
	}
	if r := run("runoff", "--depth", "1 in", "--allow", "100", path); r.code != cli.OK {
		t.Errorf("%+v", r)
	}
	// hollows hold water while it soaks in, and a wide throw lowers the rate
	stored := machineFile(t, onSoil(`{"texture": "clay loam", "wetness": 0.5, "storage": "0.5 in"}`, `{"type": "impact", "throw": "90 ft"}`))
	m := run("runoff", "--allow", "100", "--units", "metric", "--depth", "25.4 mm", stored)
	if m.code != cli.OK || !strings.Contains(m.out, "mm/h") || !strings.Contains(m.out, "impact sprinkler") {
		t.Fatalf("%+v", m)
	}
	less := runoffShares(t, m.out)
	if less[len(less)-1] >= shares[len(shares)-1] {
		t.Errorf("storage and a wide throw ran off %v against %v", less, shares)
	}
}

// runoffShares reads the runoff column of a runoff table.
func runoffShares(t *testing.T, out string) []float64 {
	t.Helper()
	var shares []float64
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || !strings.HasSuffix(fields[len(fields)-1], "%") || strings.HasPrefix(line, "up to") {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSuffix(fields[len(fields)-1], "%"), 64)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		shares = append(shares, v)
	}
	if len(shares) != 8 {
		t.Fatalf("%d rows in\n%s", len(shares), out)
	}
	return shares
}

func TestRunoffMistakes(t *testing.T) {
	good := machineFile(t, onSoil(`{"texture": "loam"}`, ""))
	usage := [][]string{
		{"runoff", good},
		{"runoff", "--depth", "deep", good},
		{"runoff", "--depth", "0 in", good},
		{"runoff", "--depth", "1 in", "--allow", "150", good},
	}
	for _, args := range usage {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("runoff", "--depth", "1 in", machineFile(t, north)); r.code != cli.Failed || !strings.Contains(r.err, `gives no "soil"`) {
		t.Errorf("%+v", r)
	}
	cases := map[string]string{
		onSoil(`{}`, ""):                                     "soil.texture: is needed",
		onSoil(`{"texture": "peat"}`, ""):                    `no soil texture "peat"`,
		onSoil(`{"texture": "loam", "ks": "fast"}`, ""):      "soil.ks:",
		onSoil(`{"texture": "loam", "ks": "0 in/h"}`, ""):    "soil.ks: must be above zero",
		onSoil(`{"texture": "loam", "wetness": 1}`, ""):      "soil.wetness: 1 is not a share",
		onSoil(`{"texture": "loam", "storage": "1"}`, ""):    "soil.storage:",
		onSoil(`{"texture": "loam"}`, `{"type": "drip"}`):    `sprinkler.type: no sprinkler kind "drip"`,
		onSoil(`{"texture": "loam"}`, `{"throw": "300 ft"}`): "is not a wetted diameter",
		onSoil(`{"texture": "loam"}`, `{"throw": "far"}`):    "sprinkler.throw:",
	}
	for text, want := range cases {
		if r := run("runoff", "--depth", "1 in", machineFile(t, text)); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", want, r)
		}
	}
	ks := machineFile(t, onSoil(`{"texture": "loam", "ks": "8 in/h"}`, ""))
	if r := run("runoff", "--depth", "1 in", ks); r.code != cli.OK {
		t.Errorf("a fast soil: %+v", r)
	}
	if r := run("runoff", "--depth", "1 in", machineFile(t, strings.Replace(onSoil(`{"texture": "loam"}`, ""), "800 gpm", "90000 gpm", 1))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestRunoffChart(t *testing.T) {
	out := filepath.Join(t.TempDir(), "pass.svg")
	path := machineFile(t, onSoil(`{"texture": "silt loam"}`, `{"type": "spray"}`))
	r := run("runoff", "--depth", "1 in", "--allow", "100", "--svg", out, path)
	if r.code != cli.OK || !strings.Contains(r.err, "wrote "+out) {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "North quarter: a pass at the last outlet") || !strings.Contains(string(data), "in/h") || strings.Count(string(data), "<polyline") != 2 {
		t.Errorf("%s", data)
	}
	if r := run("runoff", "--depth", "1 in", "--svg", filepath.Join(t.TempDir(), "x", "y.svg"), path); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
