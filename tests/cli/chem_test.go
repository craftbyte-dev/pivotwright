package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestChem(t *testing.T) {
	path := machineFile(t, withSpeed)
	r := run("chem", "--rate", "30 lb/ac", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"UAN 32: 8.51 gal an acre", "a turn of 14.7 h at 100% timer", "ppm of nutrient"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	m := run("chem", "--units", "metric", "--rate", "35 kg/ha", "--product", "uan28", "--timer", "50", path)
	if m.code != cli.OK || !strings.Contains(m.out, "UAN 28:") || !strings.Contains(m.out, "L an hour") || !strings.Contains(m.out, "at 50% timer") {
		t.Errorf("%+v", m)
	}
}

func TestChemMistakes(t *testing.T) {
	path := machineFile(t, withSpeed)
	for _, args := range [][]string{
		{"chem", path},
		{"chem", "--rate", "lots", path},
		{"chem", "--rate", "30 lb/ac", "--product", "manure", path},
		{"chem", "--rate", "30 lb/ac", "--timer", "0", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("chem", "--rate", "30 lb/ac", machineFile(t, north)); r.code != cli.Failed || !strings.Contains(r.err, `"speed"`) {
		t.Errorf("%+v", r)
	}
	if r := run("chem", "--rate", "9000 lb/ac", path); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
