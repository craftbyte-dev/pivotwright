package cli

import (
	"fmt"
	"os"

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
	var d display
	switch *override {
	case "", "metric":
	case "us":
		d.us = true
	default:
		return usagef(`--units takes "metric" or "us", not %q`, *override)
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
	if res.CU < *least {
		fmt.Fprintf(w, "the CU is below the %s%% the test is held to\n", number(*least, 0))
		return errFindings
	}
	return nil
}
