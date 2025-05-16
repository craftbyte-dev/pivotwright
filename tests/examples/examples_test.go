// Package examples runs every example through the command line, as the README shows
// them, and pins what each one reports.
package examples_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func example(name string) string { return filepath.Join("..", "..", "examples", name) }

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := cli.Run(args, strings.NewReader(""), &out, &errb)
	return code, out.String(), errb.String()
}

func TestEveryMachineReads(t *testing.T) {
	files, _ := filepath.Glob(example("*.json"))
	if len(files) < 3 {
		t.Fatalf("%d machine files", len(files))
	}
	for _, f := range files {
		if code, _, errText := run("info", f); code != cli.OK {
			t.Errorf("%s: %d %s", f, code, errText)
		}
		if code, out, errText := run("package", f); code != cli.OK {
			t.Errorf("%s: %d %s %s", f, code, errText, out)
		}
	}
}

func TestExampleCommands(t *testing.T) {
	cases := []struct {
		want int
		args []string
	}{
		{cli.OK, []string{"pressure", example("north-quarter.json")}},
		{cli.OK, []string{"depth", "--depth", "1 in", example("north-quarter.json")}},
		{cli.OK, []string{"uniformity", example("north-quarter.json")}},
		{cli.OK, []string{"catchcan", "--can", "4 in", example("north-quarter-cans.csv")}},
		{cli.OK, []string{"et", "--lat", "41.2", "--elevation", "1200 ft", example("july-weather.csv")}},
		{cli.OK, []string{"field", example("home-circle.json")}},
		{cli.OK, []string{"pump", example("home-circle.json")}},
		{cli.OK, []string{"schedule", example("home-circle.json"), example("july-weather.csv")}},
		{cli.OK, []string{"lint", example("north-quarter.json"), example("home-circle.json")}},
		{cli.OK, []string{"pressure", example("hillside-wiper.json")}},
		{cli.Findings, []string{"runoff", "--depth", "0.75 in", example("hillside-wiper.json")}},
		{cli.OK, []string{"compare", example("north-quarter.json"), example("home-circle.json")}},
		{cli.OK, []string{"chem", "--rate", "35 kg/ha", example("home-circle.json")}},
	}
	for _, c := range cases {
		code, out, errText := run(c.args...)
		if code != c.want {
			t.Errorf("%v: exit %d, wanted %d\n%s%s", c.args, code, c.want, out, errText)
		}
	}
}

func TestExampleDrawings(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"north-quarter.json", "home-circle.json", "hillside-wiper.json"} {
		out := filepath.Join(dir, strings.TrimSuffix(f, ".json")+".svg")
		if code, _, errText := run("map", "--out", out, example(f)); code != cli.OK {
			t.Errorf("%s: %s", f, errText)
		}
		data, err := os.ReadFile(out)
		if err != nil || !bytes.HasPrefix(data, []byte("<svg")) {
			t.Errorf("%s: %v", f, err)
		}
	}
	if code, out, _ := run("report", example("home-circle.json")); code != cli.OK || !strings.Contains(out, "## The field") || !strings.Contains(out, "## Pump") {
		t.Errorf("report exit %d\n%s", code, out)
	}
}

func TestHomeCircleGunRunsAllRound(t *testing.T) {
	_, out, _ := run("field", example("home-circle.json"))
	if !strings.Contains(out, "runs all the way round") {
		t.Errorf("%s", out)
	}
	if _, out, _ := run("lint", example("home-circle.json")); !strings.Contains(out, "nothing found") {
		t.Errorf("%s", out)
	}
}
