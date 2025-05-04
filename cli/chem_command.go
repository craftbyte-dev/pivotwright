package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/chem"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("chem", command{
		summary: "the injection rate for a fertiliser put through the machine",
		usage:   "pivotwright chem --rate R --product P [--timer PERCENT] [--units metric|us] <machine.json>",
		run:     runChem,
	})
}

func runChem(e env, args []string) error {
	fs := flags("chem")
	override := unitsFlag(fs)
	rateText := fs.String("rate", "", "nutrient a unit of ground, such as 30 lb/ac or 35 kg/ha")
	product := fs.String("product", "uan32", "the product: uan32, uan28, 10-34-0 or ats")
	timer := fs.Float64("timer", 100, "the timer setting the turn runs at")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *rateText == "" {
		return usagef("give the nutrient rate with --rate")
	}
	rate, err := chem.ParseRate(*rateText)
	if err != nil {
		return usagef("--rate: %v", err)
	}
	p, err := chem.FindProduct(*product)
	if err != nil {
		return usagef("--product: %v", err)
	}
	if !(*timer > 0 && *timer <= 100) {
		return usagef("--timer takes a percentage, not %g", *timer)
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	app, _, err := applicationOf(f)
	if err != nil {
		return err
	}
	pl, err := chem.Inject(rate, p, app.Area, app.Turn(*timer), app.Flow)
	if err != nil {
		return err
	}
	w := e.stdout
	if d.us {
		fmt.Fprintf(w, "%s: %s gal an acre, %s gal for the circle\n", p.Name, number(pl.PerArea*units.Acre/units.Gallon, 2), number(math.Ceil(pl.Total/units.Gallon), 0))
		fmt.Fprintf(w, "inject %s gal an hour through a turn of %s at %s%% timer\n", number(pl.Rate*3600/units.Gallon, 2), hours(pl.Turn), number(*timer, 0))
	} else {
		fmt.Fprintf(w, "%s: %s L a hectare, %s L for the circle\n", p.Name, number(pl.PerArea*1e4*1000, 1), number(math.Ceil(pl.Total*1000), 0))
		fmt.Fprintf(w, "inject %s L an hour through a turn of %s at %s%% timer\n", number(pl.Rate*3600*1000, 1), hours(pl.Turn), number(*timer, 0))
	}
	fmt.Fprintf(w, "the water carries %s ppm of nutrient\n", number(pl.Concentration, 0))
	return nil
}
