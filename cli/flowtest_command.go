package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("flowtest", command{
		summary: "a flowmeter and pivot gauge reading against what the package should pass",
		usage:   "pivotwright flowtest --flow Q --pressure P [--tolerance PERCENT] [--units metric|us] <machine.json>",
		run:     runFlowtest,
	})
}

func runFlowtest(e env, args []string) error {
	fs := flags("flowtest")
	override := unitsFlag(fs)
	flowText := fs.String("flow", "", "the flowmeter's reading, such as 845 gpm")
	pressureText := fs.String("pressure", "", "the pivot gauge's reading, such as 36 psi")
	tolerance := fs.Float64("tolerance", 5, "percent either way that counts as right")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *flowText == "" || *pressureText == "" {
		return usagef("give the readings with --flow and --pressure")
	}
	measured, err := units.Parse(*flowText, units.Flow)
	if err != nil || !(measured > 0) {
		return usagef("--flow: %q is not a flow", *flowText)
	}
	gauge, err := units.Parse(*pressureText, units.Pressure)
	if err != nil || !(gauge > 0) {
		return usagef("--pressure: %q is not a pressure", *pressureText)
	}
	if !(*tolerance > 0 && *tolerance < 50) {
		return usagef("--tolerance takes a percentage, not %g", *tolerance)
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	run, err := p.Run(f.Machine, gauge, f.Spec.Conditions)
	if err != nil {
		return err
	}
	want := run.Flow + f.Spec.Conditions.EndFlow
	off := measured/want - 1
	w := e.stdout
	fmt.Fprintf(w, "at %s the package should pass %s; the meter reads %s, %s%% %s\n", d.pressure(gauge), d.flow(want), d.flow(measured), number(math.Abs(off)*100, 1), map[bool]string{true: "over", false: "under"}[off >= 0])
	if dp := gauge/p.Inlet - 1; math.Abs(dp)*100 > *tolerance {
		fmt.Fprintf(w, "the gauge reads %s against the %s the package was designed for\n", d.pressure(gauge), d.pressure(p.Inlet))
	}
	starved := 0
	for _, sp := range run.Sprinklers {
		if f.Spec.Regulator > 0 && !sp.Plugged && !sp.Regulating {
			starved++
		}
	}
	if starved > 0 {
		fmt.Fprintf(w, "at that pressure %s cannot regulate\n", count(starved, "regulator"))
	}
	switch {
	case math.Abs(off)*100 <= *tolerance:
		fmt.Fprintln(w, "the machine passes what it should")
		return nil
	case off > 0:
		// a nozzle's flow goes as its bore squared at a held pressure
		wear := math.Sqrt(1+off) - 1
		fmt.Fprintf(w, "more water than the nozzles should pass: worn nozzles, %s%% bigger in the bore on average, or a leak or a missing nozzle\n", number(wear*100, 1))
	default:
		fmt.Fprintln(w, "less water than the nozzles should pass: blocked nozzles or screens, sticking regulators, or a gauge reading high")
	}
	return errFindings
}
