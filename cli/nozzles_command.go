package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("nozzles", command{
		summary: "the nozzle chart: each size's flow at the package's pressures",
		usage:   "pivotwright nozzles [--at P] [--units metric|us] <machine.json>",
		run:     runNozzles,
	})
}

func runNozzles(e env, args []string) error {
	fs := flags("nozzles")
	override := unitsFlag(fs)
	at := fs.String("at", "", "a pressure to list the flows at, besides the package's own")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	c := f.Spec.Catalog
	pressures := []float64{}
	if f.Spec.Regulator > 0 {
		pressures = append(pressures, f.Spec.Regulator)
	} else {
		pressures = append(pressures, f.Spec.End)
	}
	if *at != "" {
		p, err := units.Parse(*at, units.Pressure)
		if err != nil || !(p > 0) {
			return usagef("--at: %q is not a pressure", *at)
		}
		pressures = append(pressures, p)
	}
	fmt.Fprintf(e.stdout, "%s nozzles, discharge coefficient %s\n\n", c.Name, number(c.Cd, 2))
	w := table(e.stdout)
	fmt.Fprint(w, "nozzle\tbore\t")
	for _, p := range pressures {
		fmt.Fprintf(w, "at %s\t", d.pressure(p))
	}
	fmt.Fprintln(w)
	for _, s := range c.Sizes() {
		// whole sizes, and every size of a short run
		if len(c.Sizes()) > 60 && math.Mod(s.Number, 1) != 0 {
			continue
		}
		fmt.Fprintf(w, "%s\t%s\t", s, d.bore(s.Bore))
		for _, p := range pressures {
			fmt.Fprintf(w, "%s\t", d.smallFlow(s.Flow(p)))
		}
		fmt.Fprintln(w)
	}
	return w.Flush()
}
