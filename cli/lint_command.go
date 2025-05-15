package cli

import (
	"fmt"

	"github.com/craftbyte-dev/pivotwright/lint"
)

func init() {
	register("lint", command{
		summary: "slips in a machine file that read without error",
		usage:   "pivotwright lint <machine.json> [more.json ...]",
		run:     runLint,
	})
}

func runLint(e env, args []string) error {
	fs := flags("lint")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return usagef("give at least one machine file")
	}
	warned := false
	for _, path := range files {
		f, _, err := load(path, "")
		if err != nil {
			return err
		}
		found, err := lint.Check(f)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if len(found) == 0 {
			fmt.Fprintf(e.stdout, "%s: nothing found\n", path)
		}
		for _, x := range found {
			fmt.Fprintf(e.stdout, "%s: %s: %s: %s\n", path, x.Level, x.Key, x.Text)
		}
		if worst, any := lint.Worst(found); any && worst == lint.Warning {
			warned = true
		}
	}
	if warned {
		return errFindings
	}
	return nil
}
