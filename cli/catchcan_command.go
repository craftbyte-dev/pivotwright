package cli

import (
	"fmt"
	"os"
	"sort"

	"github.com/craftbyte-dev/pivotwright/svg"
	"github.com/craftbyte-dev/pivotwright/uniformity"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("catchcan", command{
		summary: "score a catch can test: Heermann and Hein CU and low quarter DU",
		usage:   "pivotwright catchcan [--can D] [--from R] [--least CU] [--units metric|us] <test.csv>",
		run:     runCatchcan,
	})
}

func runCatchcan(e env, args []string) error {
	fs := flags("catchcan")
	override := unitsFlag(fs)
	canText := fs.String("can", "", "diameter of the cans' mouths, for a test recorded as volumes")
	fromText := fs.String("from", "", "leave out cans nearer the pivot than this")
	least := fs.Float64("least", 85, "the CU below which the test is a finding")
	chart := fs.String("svg", "", "also draw the catch against radius, to this file")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	var can, from float64
	if *canText != "" {
		if can, err = units.Parse(*canText, units.Length); err != nil || !(can > 0) {
			return usagef("--can: %q is not a diameter", *canText)
		}
	}
	if *fromText != "" {
		if from, err = units.Parse(*fromText, units.Length); err != nil {
			return usagef("--from: %v", err)
		}
	}
	if *least < 0 || *least > 100 {
		return usagef("--least takes a percentage, not %g", *least)
	}
	d, err := plainDisplay(*override)
	if err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	cans, err := uniformity.Read(file, can)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	res, err := uniformity.Score(cans, from)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	w := e.stdout
	fmt.Fprintf(w, "%s scored", count(res.Cans, "can"))
	if res.Excluded > 0 {
		fmt.Fprintf(w, ", %d nearer the pivot than %s left out", res.Excluded, d.length(from))
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  weighted mean catch %s\n", d.depth(res.Mean))
	fmt.Fprintf(w, "  CU (Heermann and Hein) %s%%\n", number(res.CU, 1))
	fmt.Fprintf(w, "  DU (low quarter) %s%%, the driest quarter averaging %s\n", number(res.DU, 1), d.depth(res.LowMean))
	fmt.Fprintf(w, "  wettest can %s at %s, driest %s at %s\n", d.depth(res.Wettest.Depth), d.length(res.Wettest.Radius), d.depth(res.Driest.Depth), d.length(res.Driest.Radius))
	if s := res.Stretch; s.Cans > 1 {
		fmt.Fprintf(w, "  %d cans in a row from %s to %s caught under %s%% of the mean, %s on average\n",
			s.Cans, d.length(s.From), d.length(s.To), number(uniformity.Dry*100, 0), d.depth(s.Mean))
	}
	if *chart != "" {
		if err := catchChart(e, d, *chart, "catch can test", cans, res); err != nil {
			return err
		}
	}
	if res.CU < *least {
		fmt.Fprintf(w, "the CU is below the %s%% the test is held to\n", number(*least, 0))
		return errFindings
	}
	return nil
}

// catchChart draws each can's catch against its radius with the weighted mean.
func catchChart(e env, d display, out, title string, cans []uniformity.Can, res uniformity.Result) error {
	runit, dunit := d.pick("m", "ft"), d.pick("mm", "in")
	catch := svg.Series{Name: "catch", Colour: "#2e6da4", Fill: true}
	mean := svg.Series{Name: "weighted mean", Colour: "#a0522d"}
	sorted := append([]uniformity.Can(nil), cans...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Radius < sorted[j].Radius })
	for _, c := range sorted {
		x := units.In(c.Radius, units.Length, runit)
		catch.X, catch.Y = append(catch.X, x), append(catch.Y, units.In(c.Depth, units.Depth, dunit))
		mean.X, mean.Y = append(mean.X, x), append(mean.Y, units.In(res.Mean, units.Depth, dunit))
	}
	c := svg.Chart{Title: fmt.Sprintf("%s, CU %s%%", title, number(res.CU, 1)), XLabel: "radius, " + runit, YLabel: dunit, Series: []svg.Series{catch, mean}}
	return writeOut(e, out, c.Draw())
}
