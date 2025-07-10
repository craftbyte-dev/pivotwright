package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestBashCompletion(t *testing.T) {
	r := run("completion", "bash")
	if r.code != cli.OK || !strings.Contains(r.out, "complete -o filenames -F _pivotwright pivotwright") {
		t.Fatalf("%+v", r)
	}
	// after help come the commands and the topics
	if !strings.Contains(r.out, `= help ]`) || !strings.Contains(r.out, "uniformity crops files soils units") {
		t.Errorf("no help completion in\n%s", r.out)
	}
	for _, want := range []string{"package)", "schedule)", `depth) opts="--depth --humidity --net --temperature --units --wind"`, "--allow", "--svg"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q", want)
		}
	}
	// on Windows bash may be the WSL launcher, which cannot read this path
	bash, err := exec.LookPath("bash")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("no bash to check the script with")
	}
	path := filepath.Join(t.TempDir(), "pivotwright.bash")
	if err := os.WriteFile(path, []byte(r.out), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bash, "-n", path).CombinedOutput(); err != nil {
		t.Errorf("bash -n: %v\n%s", err, out)
	}
}

func TestZshCompletion(t *testing.T) {
	r := run("completion", "zsh")
	if r.code != cli.OK || !strings.HasPrefix(r.out, "#compdef pivotwright") || !strings.Contains(r.out, `"runoff:application rate against the soil's intake at each tower"`) {
		t.Errorf("%+v", r)
	}
	if strings.Contains(r.out, "'--depth[the gross depth a turn puts on, such as 1 in or 25 mm]'") == false {
		t.Errorf("no described option in\n%s", r.out)
	}
}

func TestCompletionMistakes(t *testing.T) {
	for _, args := range [][]string{{"completion"}, {"completion", "fish"}, {"completion", "bash", "zsh"}} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
}
