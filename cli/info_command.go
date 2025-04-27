package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("info", command{
		summary: "the machine: spans, towers, length, area and outlets",
		usage:   "pivotwright info [--units metric|us] <machine.json>",
		run:     runInfo,
	})
}

func runInfo(e env, args []string) error {
	fs := flags("info")
	override := unitsFlag(fs)
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	m := f.Machine
	name := f.Name
	if name == "" {
		name = "(unnamed machine)"
	}
	w := e.stdout
	fmt.Fprintln(w, name)
	fmt.Fprintf(w, "  %d spans and %s of overhang, %s to the end of the lateral\n", len(m.Spans), d.length(m.Overhang.Length), d.length(m.Length()))
	towers := make([]string, 0, len(m.Spans))
	for _, r := range m.Towers() {
		towers = append(towers, number(r/d.lengthUnit(), 1))
	}
	fmt.Fprintf(w, "  towers at %s %s\n", strings.Join(towers, ", "), d.pick("m", "ft"))
	fmt.Fprintf(w, "  %d outlets; a full turn waters %s\n", len(m.Outlets()), d.area(m.Area()))
	fmt.Fprintf(w, "  system flow %s, %s\n", d.flow(f.Spec.Flow), d.capacity(f.Spec.Flow/m.Area()))
	if f.Speed > 0 {
		turn := 2 * math.Pi * m.LastTower() / f.Speed
		fmt.Fprintf(w, "  the last tower runs %s, a turn at full speed in %s\n", d.speed(f.Speed), hours(turn))
	}
	return nil
}

func (d display) lengthUnit() float64 {
	if d.us {
		return units.Foot
	}
	return 1
}

// capacity writes a flow per area the way each system does: gpm per acre, or L/s per
// hectare.
func (d display) capacity(perArea float64) string {
	if d.us {
		return number(units.In(perArea*units.Acre, units.Flow, "gpm"), 2) + " gpm/ac"
	}
	return number(units.In(perArea*1e4, units.Flow, "L/s"), 2) + " L/s per ha"
}

func (d display) speed(v float64) string {
	if d.us {
		return units.Format(v, units.Speed, "ft/min", 1)
	}
	return units.Format(v, units.Speed, "m/min", 2)
}
