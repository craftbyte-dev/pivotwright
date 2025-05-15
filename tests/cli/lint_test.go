package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestLint(t *testing.T) {
	good := machineFile(t, withSpeed)
	if r := run("lint", good); r.code != cli.OK || !strings.HasSuffix(r.out, ": nothing found\n") {
		t.Errorf("%+v", r)
	}
	bad := machineFile(t, with("regulator", `"25 psi"`))
	r := run("lint", good, bad)
	if r.code != cli.Findings || !strings.Contains(r.out, "warning: regulator: a 25 psi regulator wants 30 psi") {
		t.Errorf("%+v", r)
	}
	note := machineFile(t, with("regulator", `"12 psi"`))
	if r := run("lint", note); r.code != cli.OK || !strings.Contains(r.out, "note: regulator") {
		t.Errorf("a note alone is not a finding: %+v", r)
	}
	if r := run("lint"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("lint", "/no/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("lint", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
