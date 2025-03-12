package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/pivotwright/application"
	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("depth", command{
		summary: "the timer chart: hours a turn and depth put on at each setting",
		usage:   "pivotwright depth [--depth D] [--units metric|us] <machine.json>",
		run:     runDepth,
	})
}

// applicationOf is the timer model of a machine file with its package's flow.
func applicationOf(f config.File) (application.Machine, design.Package, error) {
	if f.Speed == 0 {
		return application.Machine{}, design.Package{}, errors.New(`the machine file gives no "speed" for the last tower`)
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return application.Machine{}, p, err
	}
	return application.Machine{Flow: p.Flow, Area: f.Machine.Area(), LastTower: f.Machine.LastTower(), Speed: f.Speed}, p, nil
}

func runDepth(e env, args []string) error {
	fs := flags("depth")
	override := unitsFlag(fs)
	want := fs.String("depth", "", "the gross depth wanted in one turn, such as 1 in or 20 mm")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	var depth float64
	if *want != "" {
		if depth, err = units.Parse(*want, units.Depth); err != nil {
			return usagef("--depth: %v", err)
		}
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	app, _, err := applicationOf(f)
	if err != nil {
		return err
	}
	if *want != "" {
		timer, err := app.TimerFor(depth)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "%s in a turn: set the timer to %s percent; a turn takes %s\n", d.depth(depth), number(timer, 1), hours(app.Turn(timer)))
		return nil
	}
	rows, err := app.Chart(application.Settings)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(e.stdout, 2, 4, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "timer\tturn\tdepth\t")
	for _, r := range rows {
		fmt.Fprintf(w, "%s%%\t%s\t%s\t\n", number(r.Timer, 0), hours(r.Turn), d.depth(r.Depth))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "\n%s through the nozzles; running all day puts on %s\n", d.flow(app.Flow), d.depth(app.Daily()))
	return nil
}
