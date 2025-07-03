package cli

import (
	"fmt"

	"github.com/craftbyte-dev/pivotwright/application"
	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("depth", command{
		summary: "the timer chart: hours a turn and depth put on at each setting",
		usage:   "pivotwright depth [--depth D] [--net [--temperature T] [--humidity RH] [--wind U]] [--units metric|us] <machine.json>",
		run:     runDepth,
	})
}

// applicationOf is the timer model of a machine file with its package's flow.
func applicationOf(f config.File) (application.Machine, design.Package, error) {
	if f.Speed == 0 {
		return application.Machine{}, design.Package{}, missing("speed", "for the last tower")
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return application.Machine{}, p, err
	}
	return application.Machine{Flow: p.Flow, Area: f.Watered(), LastTower: f.Machine.LastTower(), Speed: f.Speed, Sweep: f.Arc.Sweep()}, p, nil
}

func runDepth(e env, args []string) error {
	fs := flags("depth")
	override := unitsFlag(fs)
	want := fs.String("depth", "", "the gross depth wanted in one turn, such as 1 in or 20 mm")
	net := fs.Bool("net", false, "add what reaches the ground after drift and evaporation in the weather given")
	wf := addWeatherFlags(fs)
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
	app, p, err := applicationOf(f)
	if err != nil {
		return err
	}
	lost := 0.0
	if *net {
		w, err := wf.weather()
		if err != nil {
			return err
		}
		lost = packageLoss(f, p, w)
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
	w := table(e.stdout)
	turn := "turn"
	if f.Arc.Partial {
		turn = "pass"
	}
	if *net {
		fmt.Fprintf(w, "timer\t%s\tdepth\treaches the ground\t\n", turn)
	} else {
		fmt.Fprintf(w, "timer\t%s\tdepth\t\n", turn)
	}
	for _, r := range rows {
		if *net {
			fmt.Fprintf(w, "%s%%\t%s\t%s\t%s\t\n", number(r.Timer, 0), hours(r.Turn), d.depth(r.Depth), d.depth(r.Depth*(1-lost)))
			continue
		}
		fmt.Fprintf(w, "%s%%\t%s\t%s\t\n", number(r.Timer, 0), hours(r.Turn), d.depth(r.Depth))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "\n%s through the nozzles; running all day puts on %s\n", d.flow(app.Flow), d.depth(app.Daily()))
	if *net {
		fmt.Fprintf(e.stdout, "%s%% is lost to drift and evaporation in that weather\n", number(lost*100, 1))
	}
	return nil
}
