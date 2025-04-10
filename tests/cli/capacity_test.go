package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestCapacityShort(t *testing.T) {
	r := run("capacity", "--peak", "8 mm", "--hours", "22", "--store", "3 in", machineFile(t, north))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"799.6 gpm over 129.9 ac is 6.16 gpm/ac, 0.33 in a day", "85% efficiency and 22 h a day", "it falls 0.06 in a day behind", "3.00 in of readily available water lasts"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
}

func TestCapacityKeepsUp(t *testing.T) {
	r := run("capacity", "--peak", "5 mm", "--units", "metric", machineFile(t, north))
	if r.code != cli.OK || !strings.Contains(r.out, "keeps up with") || !strings.Contains(r.out, "L/s per ha") {
		t.Errorf("%+v", r)
	}
	if r := run("capacity", "--peak", "5 mm", "--efficiency", "0.5", "--hours", "12", machineFile(t, north)); r.code != cli.Findings {
		t.Errorf("%+v", r)
	}
}

func TestCapacityMistakes(t *testing.T) {
	path := machineFile(t, north)
	for _, args := range [][]string{
		{"capacity", path},
		{"capacity", "--peak", "lots", path},
		{"capacity", "--peak", "8 mm", "--store", "x", path},
		{"capacity", "--peak", "8 mm", "--hours", "30", path},
		{"capacity", "--peak", "80 mm", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("capacity", "--peak", "8 mm", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("capacity", "--peak", "8 mm", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
