package cli

import (
	"fmt"

	"github.com/craftbyte-dev/pivotwright/application"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/uniformity"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("uniformity", command{
		summary: "the catch can test the package should give, span by span",
		usage:   "pivotwright uniformity [--timer PERCENT] [--from R] [--least CU] [--units metric|us] <machine.json>",
		run:     runUniformity,
	})
}

func runUniformity(e env, args []string) error {
	fs := flags("uniformity")
	override := unitsFlag(fs)
	timer := fs.Float64("timer", 50, "the timer setting the depths are worked out at")
	fromText := fs.String("from", "", "start the line of cans here; a tenth of the lateral if not given")
	least := fs.Float64("least", 85, "the CU below which the package is a finding")
	chart := fs.String("svg", "", "also draw the catch against radius, to this file")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*timer > 0 && *timer <= 100) {
		return usagef("--timer takes a percentage, not %g", *timer)
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	from := f.Machine.Length() / 10
	if *fromText != "" {
		if from, err = units.Parse(*fromText, units.Length); err != nil || !(from > 0) {
			return usagef("--from: %q is not a radius", *fromText)
		}
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	var src []uniformity.Source
	for _, sp := range p.Sprinklers {
		if !sp.Plugged {
			src = append(src, uniformity.Source{Radius: sp.Radius, Flow: sp.Flow})
		}
	}
	// without a speed the depths are shown for a turn of a day; the scores are the same
	turn := 86400.0
	if f.Speed > 0 {
		turn = application.Machine{Flow: p.Flow, Area: f.Machine.Area(), LastTower: f.Machine.LastTower(), Speed: f.Speed}.Turn(*timer)
	}
	l := f.Landing
	end := p.Sprinklers[len(p.Sprinklers)-1].Radius
	step := d.pick("1", "3")
	stepLen, _ := units.Parse(step+d.pick(" m", " ft"), units.Length)
	cans, err := uniformity.Predict(src, l.Device.Shape, l.Device.Throw, turn, from, end, stepLen)
	if err != nil {
		return err
	}
	res, err := uniformity.Score(cans, 0)
	if err != nil {
		return err
	}
	w := e.stdout
	fmt.Fprintf(w, "%s with %s wetted, cans every %s from %s to %s\n", l.Device.Name, d.length(l.Device.Throw), step+d.pick(" m", " ft"), d.length(from), d.length(end))
	if f.Speed > 0 {
		fmt.Fprintf(w, "at %s%% timer the mean catch is %s\n", number(*timer, 0), d.depth(res.Mean))
	}
	fmt.Fprintf(w, "CU %s%%, DU %s%%\n\n", number(res.CU, 1), number(res.DU, 1))
	tw := table(w)
	fmt.Fprintln(tw, "\tfrom\tto\tmean\tCU\t")
	start := 0.0
	ends := append(f.Machine.Towers(), f.Machine.Length())
	for i, r := range ends {
		var part []uniformity.Can
		for _, c := range cans {
			if c.Radius >= start && c.Radius < r {
				part = append(part, c)
			}
		}
		name := fmt.Sprintf("span %d", i+1)
		if i == len(ends)-1 {
			name = "overhang"
		}
		if s, err := uniformity.Score(part, 0); err == nil {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s%%\t%s%%\t\n", name, d.length(max(start, from)), d.length(r), number(100*s.Mean/res.Mean, 0), number(s.CU, 1))
		}
		start = r
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if *chart != "" {
		if err := catchChart(e, d, *chart, "predicted catch", cans, res); err != nil {
			return err
		}
	}
	if res.CU < *least {
		fmt.Fprintf(w, "\nthe package should score below the %s%% it is held to\n", number(*least, 0))
		return errFindings
	}
	return nil
}
