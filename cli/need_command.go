package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/balance"
	"github.com/craftbyte-dev/pivotwright/et"
)

func init() {
	register("need", command{
		summary: "the crop's water use stage by stage over a weather file",
		usage:   "pivotwright need [--adjust] [--units metric|us] <machine.json> <weather.csv>",
		run:     runNeed,
	})
}

// stageSum adds up one stage of the season.
type stageSum struct {
	days               int
	et0, etc, rain, kc float64
}

func runNeed(e env, args []string) error {
	fs := flags("need")
	override := unitsFlag(fs)
	win := addWindow(fs)
	adjust := fs.Bool("adjust", false, "correct the mid and late coefficients for the weather's wind and dryness")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) != 2 {
		return usagef("give a machine file and a weather file, not %d files", len(files))
	}
	f, d, err := load(files[0], *override)
	if err != nil {
		return err
	}
	if !f.Season.Given {
		return missing("season", "with the crop and its planting")
	}
	recs, err := win.read(files[1])
	if err != nil {
		return err
	}
	c := f.Season.Crop
	et0 := make([]float64, len(recs))
	var u2, rhmin float64
	n := 0
	h := f.Season.Site.WindAt
	if h == 0 {
		h = 2
	}
	for i, r := range recs {
		res, err := et.PenmanMonteith(f.Season.Site, r.Day)
		if err != nil {
			return fmt.Errorf("%s: %v", r.Date.Format("2006-01-02"), err)
		}
		et0[i] = res.ET0 / 1000
		if !math.IsNaN(r.Day.RHmin) {
			u2 += et.WindAt2m(r.Day.Wind, h)
			rhmin += r.Day.RHmin
			n++
		}
	}
	if *adjust {
		if n == 0 {
			return fmt.Errorf("the weather has no minimum humidity to adjust by")
		}
		c = c.Adjusted(u2/float64(n), rhmin/float64(n))
		fmt.Fprintf(e.stdout, "coefficients adjusted for %s m/s of wind and %s%% minimum humidity: mid %s, end %s\n\n", number(u2/float64(n), 1), number(rhmin/float64(n), 0), number(c.Mid, 2), number(c.End, 2))
	}
	sums := map[string]*stageSum{}
	order := []string{}
	var total stageSum
	for i, r := range recs {
		day := int(math.Round(r.Date.Sub(f.Season.Planted).Hours() / 24))
		stage := c.Stage(day)
		if sums[stage] == nil {
			sums[stage] = &stageSum{}
			order = append(order, stage)
		}
		s := sums[stage]
		kc := c.Kc(day)
		rain := 0.0
		if !math.IsNaN(r.Rain) {
			rain = balance.Effective(r.Rain, et0[i])
		}
		for _, x := range []*stageSum{s, &total} {
			x.days++
			x.et0 += et0[i]
			x.etc += kc * et0[i]
			x.kc += kc
			x.rain += rain
		}
	}
	w := table(e.stdout)
	fmt.Fprintln(w, "stage\tdays\tET0\tmean Kc\tcrop use\train that counts\t")
	for _, name := range order {
		s := sums[name]
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t\n", name, s.days, d.depth(s.et0), number(s.kc/float64(s.days), 2), d.depth(s.etc), d.depth(s.rain))
	}
	fmt.Fprintf(w, "all\t%d\t%s\t%s\t%s\t%s\t\n", total.days, d.depth(total.et0), number(total.kc/float64(total.days), 2), d.depth(total.etc), d.depth(total.rain))
	if err := w.Flush(); err != nil {
		return err
	}
	net := math.Max(0, total.etc-total.rain)
	fmt.Fprintf(e.stdout, "\nthe crop wants %s more than the rain gave; at %s%% efficiency that is %s gross, %s a day\n",
		d.depth(net), number(f.Season.Efficiency*100, 0), d.depth(net/f.Season.Efficiency), d.depth(net/f.Season.Efficiency/float64(total.days)))
	return nil
}
