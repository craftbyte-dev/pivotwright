package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/capacity"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("capacity", command{
		summary: "the machine's flow against the crop's peak use",
		usage:   "pivotwright capacity --peak ET [--hours H] [--efficiency E] [--store D] [--units metric|us] <machine.json>",
		run:     runCapacity,
	})
}

func runCapacity(e env, args []string) error {
	fs := flags("capacity")
	override := unitsFlag(fs)
	peakText := fs.String("peak", "", "the crop's peak use a day, such as 0.32 in or 8 mm")
	hoursFlag := fs.Float64("hours", 0, "hours a day the machine may run; the season's, or 24")
	eff := fs.Float64("efficiency", 0, "share of the water reaching the roots; the season's, or 0.85")
	storeText := fs.String("store", "", "readily available water in the soil, to see how long it lasts")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *peakText == "" {
		return usagef("give the crop's peak use a day with --peak")
	}
	peak, err := units.Parse(*peakText, units.Depth)
	if err != nil {
		return usagef("--peak: %v", err)
	}
	var store float64
	if *storeText != "" {
		if store, err = units.Parse(*storeText, units.Depth); err != nil {
			return usagef("--store: %v", err)
		}
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	c := capacity.Check{Area: f.Machine.Area(), Efficiency: f.Season.Efficiency, Hours: f.Season.Hours, Peak: peak}
	if *hoursFlag != 0 {
		c.Hours = *hoursFlag
	}
	if *eff != 0 {
		c.Efficiency = *eff
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	c.Flow = p.Flow
	if err := c.Validate(); err != nil {
		return usagef("%v", err)
	}
	w := e.stdout
	fmt.Fprintf(w, "%s over %s is %s, %s a day round the clock\n", d.flow(c.Flow), d.area(c.Area), d.capacity(c.Flow/c.Area), d.depth(c.Gross()))
	fmt.Fprintf(w, "at %s%% efficiency and %s h a day, %s a day reaches the roots against a peak use of %s\n", number(c.Efficiency*100, 0), number(c.Hours, 0), d.depth(c.Net()), d.depth(c.Peak))
	if c.Margin() >= 0 {
		fmt.Fprintf(w, "the machine keeps up with %s a day to spare; it needs %s h a day at the peak\n", d.depth(c.Margin()), number(c.HoursNeeded(), 1))
		return nil
	}
	fmt.Fprintf(w, "it falls %s a day behind: keeping up takes %s, or %s h a day at this flow\n", d.depth(-c.Margin()), d.flow(c.FlowNeeded()), number(c.HoursNeeded(), 1))
	fmt.Fprintf(w, "after a week at the peak the soil is %s down, after two weeks %s\n", d.depth(c.Spell(7)), d.depth(c.Spell(14)))
	if store > 0 {
		fmt.Fprintf(w, "%s of readily available water lasts %s days\n", d.depth(store), number(math.Floor(c.Lasts(store)), 0))
	}
	return errFindings
}
