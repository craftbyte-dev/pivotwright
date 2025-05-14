package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
	"github.com/craftbyte-dev/pivotwright/config"
)

func TestNewReadsBack(t *testing.T) {
	r := run("new", "--units", "us", "--name", "Home quarter")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	f, err := config.Parse([]byte(r.out))
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "Home quarter" || len(f.Machine.Spans) != 7 || f.Units != "us" || f.Speed == 0 {
		t.Errorf("%+v", f)
	}
	// the pipe steps down outward as the flow it carries falls
	first, last := f.Machine.Spans[0].Pipe, f.Machine.Spans[6].Pipe
	if !(first > last) || f.Machine.Overhang.Pipe > last {
		t.Errorf("pipes %v to %v, overhang %v", first, last, f.Machine.Overhang.Pipe)
	}
	// and the new machine designs, and keeps the water under 2.4 m/s
	if p := run("package", machineFile(t, r.out)); p.code != cli.OK {
		t.Errorf("%+v", p)
	}
	q := f.Spec.Flow
	if v := q / (3.14159 * first * first / 4); v > 2.4 {
		t.Errorf("%v m/s in the first span", v)
	}
}

func TestNewMetricToAFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "machine.json")
	r := run("new", "--towers", "4", "--span", "50 m", "--overhang", "0 m", "--flow", "30 L/s", "--out", out)
	if r.code != cli.OK || !strings.Contains(r.err, "wrote") {
		t.Fatalf("%+v", r)
	}
	f, err := config.Load(out)
	if err != nil {
		t.Fatal(err)
	}
	if f.Units != "metric" || f.Machine.Length() != 200 || f.Machine.Overhang.Length != 0 {
		t.Errorf("%+v", f.Machine)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), `"flow": "30.0 L/s"`) {
		t.Errorf("%s", data)
	}
}

func TestNewMistakes(t *testing.T) {
	for _, args := range [][]string{
		{"new", "--towers", "0"},
		{"new", "--span", "5 m"},
		{"new", "--span", "long"},
		{"new", "--overhang", "90 m"},
		{"new", "--flow", "plenty"},
		{"new", "--units", "si"},
		{"new", "machine.json"},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
}
