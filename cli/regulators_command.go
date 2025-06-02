package cli

import (
	"fmt"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("regulators", command{
		summary: "each regulator setting tried: which regulate, and the nozzles each wants",
		usage:   "pivotwright regulators [--units metric|us] <machine.json>",
		run:     runRegulators,
	})
}

func runRegulators(e env, args []string) error {
	fs := flags("regulators")
	override := unitsFlag(fs)
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	w := table(e.stdout)
	fmt.Fprintln(w, "setting\tregulating\tshort\tnozzles\tpasses\t")
	best := 0.0
	for _, psi := range nozzle.Settings {
		s := f.Spec
		s.Regulator = psi * units.PSI
		p, err := design.Design(f.Machine, s)
		if err != nil {
			fmt.Fprintf(w, "%s\t\t\t%s\t\t\n", d.pressure(s.Regulator), "no nozzle fits")
			continue
		}
		on, short := 0, 0
		var lo, hi nozzle.Size
		for _, sp := range p.Sprinklers {
			if sp.Plugged {
				continue
			}
			// the overhang's closer outlets take smaller nozzles, so the last is not the
			// largest
			if lo.Number == 0 || sp.Size.Number < lo.Number {
				lo = sp.Size
			}
			if sp.Size.Number > hi.Number {
				hi = sp.Size
			}
			if sp.Regulating {
				on++
			} else {
				short++
			}
		}
		// on a slope a setting must hold with the lateral uphill, which is where the
		// package is designed, so the design position is the test
		if short == 0 {
			best = s.Regulator
		}
		fmt.Fprintf(w, "%s\t%d\t%d\t%s to %s\t%s\t\n", d.pressure(s.Regulator), on, short, lo, hi, d.flow(p.Flow))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if best == 0 {
		fmt.Fprintf(e.stdout, "\nno setting regulates all the way out at %s; raise the end pressure\n", d.pressure(f.Spec.End))
		return errFindings
	}
	fmt.Fprintf(e.stdout, "\nthe highest setting that regulates everywhere is %s: the higher the setting, the smaller the nozzles and the finer the drops\n", d.pressure(best))
	return nil
}
