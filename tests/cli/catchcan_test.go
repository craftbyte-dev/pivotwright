package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func csvFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cans.csv")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const evenCans = "radius (ft),depth (in)\n100,0.50\n200,0.52\n300,0.49\n400,0.51\n500,0.50\n600,0.48\n"

func TestCatchcanEven(t *testing.T) {
	r := run("catchcan", "--units", "us", csvFile(t, evenCans))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"6 cans scored", "CU (Heermann and Hein) 97.", "DU (low quarter)", "wettest can 0.52 in at 200.0 ft"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	if strings.Contains(r.out, "in a row") {
		t.Error("an even test has a dry stretch")
	}
}

func TestCatchcanExample(t *testing.T) {
	r := run("catchcan", "--can", "4 in", "--units", "us", filepath.Join("..", "..", "examples", "north-quarter-cans.csv"))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "51 cans scored") || !strings.Contains(r.out, "driest") {
		t.Errorf("%s", r.out)
	}
}

func TestCatchcanDryStretchIsAFinding(t *testing.T) {
	text := "radius (m),depth (mm)\n10,20\n20,21\n30,8\n40,9\n50,7\n60,20\n70,21\n80,19\n"
	r := run("catchcan", csvFile(t, text))
	if r.code != cli.Findings || !strings.Contains(r.out, "3 cans in a row from 30.0 m to 50.0 m") || !strings.Contains(r.out, "below the 85%") {
		t.Errorf("%+v", r)
	}
	if r := run("catchcan", "--least", "40", csvFile(t, text)); r.code != cli.OK {
		t.Errorf("%+v", r)
	}
	if r := run("catchcan", "--from", "35 m", "--least", "40", csvFile(t, text)); r.code != cli.OK || !strings.Contains(r.out, "3 nearer the pivot than 35.0 m left out") {
		t.Errorf("%+v", r)
	}
}

func TestCatchcanMistakes(t *testing.T) {
	good := csvFile(t, evenCans)
	for _, args := range [][]string{
		{"catchcan", "--can", "wide", good},
		{"catchcan", "--can", "0 in", good},
		{"catchcan", "--from", "near", good},
		{"catchcan", "--least", "120", good},
		{"catchcan", "--units", "imperial", good},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("catchcan", "/no/such/cans.csv"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("catchcan", csvFile(t, "radius (m),volume (mL)\n1,2\n")); r.code != cli.Failed || !strings.Contains(r.err, "need the diameter") {
		t.Errorf("%+v", r)
	}
	if r := run("catchcan", csvFile(t, "radius (m),depth (mm)\n1,2\n")); r.code != cli.Failed || !strings.Contains(r.err, "at least 4") {
		t.Errorf("%+v", r)
	}
}

func TestCatchCharts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "cans.svg")
	r := run("catchcan", "--svg", out, "--units", "us", csvFile(t, evenCans))
	if r.code != cli.OK || !strings.Contains(r.err, "wrote "+out) {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "catch can test, CU 97.") || !strings.Contains(string(data), "radius, ft") || strings.Count(string(data), "<polyline") != 2 {
		t.Errorf("%s", data)
	}
	pred := filepath.Join(dir, "predicted.svg")
	if r := run("uniformity", "--svg", pred, machineFile(t, north)); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	data, _ = os.ReadFile(pred)
	if !strings.Contains(string(data), "predicted catch, CU 9") {
		t.Errorf("%s", data[:200])
	}
	if r := run("catchcan", "--svg", filepath.Join(dir, "no", "x.svg"), csvFile(t, evenCans)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("uniformity", "--svg", filepath.Join(dir, "no", "x.svg"), machineFile(t, north)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
