package examples_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

// Every command's help gives an example, and every example runs as written from the
// top of the repository.
func TestEveryHelpExampleRuns(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	here, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(here) }()
	for _, name := range cli.Commands() {
		ex, ok := cli.Example(name)
		if !ok {
			t.Errorf("%s has no example", name)
			continue
		}
		args := strings.Fields(ex)
		if args[0] != "pivotwright" || args[1] != name {
			t.Errorf("%s's example runs %q", name, ex)
			continue
		}
		code, out, errText := run(args[1:]...)
		if code != cli.OK && code != cli.Findings {
			t.Errorf("%s: exit %d\n%s%s", ex, code, out, errText)
		}
		if _, help, _ := run("help", name); !strings.Contains(help, "example: "+ex) {
			t.Errorf("help %s does not show its example", name)
		}
	}
	if _, ok := cli.Example("nothing"); ok {
		t.Error("an example for no command")
	}
}
