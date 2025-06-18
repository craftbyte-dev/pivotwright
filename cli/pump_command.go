package cli

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/pump"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("pump", command{
		summary: "the head the pump must give, where it runs and the energy it takes",
		usage:   "pivotwright pump [--units metric|us] <machine.json>",
		run:     runPump,
	})
}

func (d display) head(m float64) string { return d.write(m, units.Length, "m", "ft", 1) }

func (d display) power(w float64) string {
	if d.us {
		return number(w/745.7, 1) + " hp"
	}
	return number(w/1000, 1) + " kW"
}

func runPump(e env, args []string) error {
	fs := flags("pump")
	override := unitsFlag(fs)
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	if !f.Supply.Given {
		return missing("supply", "for the pump")
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	s := f.Supply.System
	s.Flow, s.Inlet = p.Flow, p.Inlet
	s.Holds = f.Spec.Regulator > 0
	w := e.stdout
	fmt.Fprintf(w, "total dynamic head at %s: %s\n", d.flow(s.Flow), d.head(s.TDH()))
	fmt.Fprintf(w, "  pivot pressure %s, %s of head\n", d.pressure(s.Inlet), d.head(s.Inlet/hydraulics.Gamma))
	fmt.Fprintf(w, "  riser %s, rise to the pivot %s, lift %s\n", d.head(s.Riser), d.head(s.Rise), d.head(s.Lift))
	if s.Pivot > 0 {
		fmt.Fprintf(w, "  pivot fittings %s\n", d.head(s.Pivot))
	}
	if s.Main.Length > 0 {
		fmt.Fprintf(w, "  main line %s of %s bore: %s with fittings\n", d.length(s.Main.Length), d.bore(s.Main.Pipe), d.head(s.Main.Loss(s.Flow)))
	}
	water := hydraulics.Gamma * s.Flow * s.TDH()
	fmt.Fprintf(w, "water power %s\n", d.power(water))
	if f.Supply.Curve.Flow == 0 {
		return nil
	}
	op, err := pump.Operating(f.Supply.Curve, s)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nthe pump runs at %s and %s, %s%% efficient\n", d.flow(op.Flow), d.head(op.Head), number(op.Efficiency*100, 0))
	if op.Efficiency == 0 {
		fmt.Fprintln(w, "that is past the end of the pump's curve")
		return errFindings
	}
	input := op.Power / f.Supply.Motor
	fmt.Fprintf(w, "shaft %s, from the supply %s with a %s%% motor, %s kWh an hour of running\n", d.power(op.Power), d.power(input), number(f.Supply.Motor*100, 0), number(input/1000, 1))
	if spare := op.Head - s.TDH(); s.Holds && spare > 0.05*s.TDH() {
		fmt.Fprintf(w, "%s of head more than the pivot needs is burnt in the regulators\n", d.head(spare))
	}
	kwh := input / 1000 / (op.Flow * 3600) // kW over the cubic metres an hour
	if d.us {
		perAcreInch := kwh * units.Acre * units.Inch
		fmt.Fprintf(w, "%s kWh an acre inch", number(perAcreInch, 1))
		if f.Supply.Price > 0 {
			fmt.Fprintf(w, ", %s an acre inch at %s a kWh", number(perAcreInch*f.Supply.Price, 2), number(f.Supply.Price, 3))
		}
	} else {
		perHaMM := kwh * 1e4 * 1e-3
		fmt.Fprintf(w, "%s kWh a hectare millimetre", number(perHaMM, 2))
		if f.Supply.Price > 0 {
			fmt.Fprintf(w, ", %s a hectare millimetre at %s a kWh", number(perHaMM*f.Supply.Price, 2), number(f.Supply.Price, 3))
		}
	}
	fmt.Fprintln(w)
	if off := op.Flow/s.Flow - 1; math.Abs(off) > 0.05 {
		more := "more"
		if off < 0 {
			more = "less"
		}
		fmt.Fprintf(w, "the pump gives %s%% %s than the package was designed for\n", number(math.Abs(off)*100, 0), more)
		return errFindings
	}
	return nil
}

func (d display) bore(m float64) string {
	if d.us {
		return units.Format(m, units.Length, "in", 3)
	}
	if m < 0.02 {
		return units.Format(m, units.Length, "mm", 2)
	}
	return units.Format(m, units.Length, "mm", 0)
}

// supplyPower is what the supply draws, kW, with the package running as designed.
func supplyPower(f config.File) (float64, error) {
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return 0, err
	}
	s := f.Supply.System
	s.Flow, s.Inlet, s.Holds = p.Flow, p.Inlet, f.Spec.Regulator > 0
	op, err := pump.Operating(f.Supply.Curve, s)
	if err != nil {
		return 0, err
	}
	if op.Efficiency == 0 {
		return 0, errors.New("the pump runs past the end of its curve")
	}
	return op.Power / f.Supply.Motor / 1000, nil
}
