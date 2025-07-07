package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/balance"
	"github.com/craftbyte-dev/pivotwright/crop"
	"github.com/craftbyte-dev/pivotwright/et"
	"github.com/craftbyte-dev/pivotwright/schedule"
	"github.com/craftbyte-dev/pivotwright/svg"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("schedule", command{
		summary: "run the machine through a weather file and see if it keeps up",
		usage:   "pivotwright schedule [--daily] [--units metric|us] <machine.json> <weather.csv>",
		run:     runSchedule,
	})
}

func runSchedule(e env, args []string) error {
	fs := flags("schedule")
	override := unitsFlag(fs)
	win := addWindow(fs)
	daily := fs.Bool("daily", false, "a line for every day rather than every week")
	chart := fs.String("svg", "", "also draw the depletion through the days, to this file")
	asJSON := fs.Bool("json", false, "write every day as JSON, in SI units")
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
		return missing("season", "to run")
	}
	if !f.Landing.HasSoil {
		return missing("soil", "to hold the water")
	}
	app, _, err := applicationOf(f)
	if err != nil {
		return err
	}
	timer, err := app.TimerFor(f.Season.Depth)
	if err != nil {
		return fmt.Errorf("season.depth: %v", err)
	}
	recs, err := win.read(files[1])
	if err != nil {
		return err
	}
	first := int(math.Round(recs[0].Date.Sub(f.Season.Planted).Hours() / 24))
	if first < 0 {
		return fmt.Errorf("the weather starts on %s, before the crop was planted on %s", recs[0].Date.Format("2006-01-02"), f.Season.Planted.Format("2006-01-02"))
	}
	days := make([]balance.Day, len(recs))
	for i, r := range recs {
		res, err := et.PenmanMonteith(f.Season.Site, r.Day)
		if err != nil {
			return fmt.Errorf("%s: %v", r.Date.Format("2006-01-02"), err)
		}
		days[i] = balance.Day{ET0: res.ET0 / 1000}
		if !math.IsNaN(r.Rain) {
			days[i].Rain = r.Rain
		}
	}
	field := balance.Field{Crop: f.Season.Crop, Available: f.Landing.Soil.Available, Start: f.Season.Start}
	pivot := schedule.Pivot{
		Turn: app.Turn(timer), Depth: f.Season.Depth, Efficiency: f.Season.Efficiency,
		Hours: f.Season.Hours, Sectors: f.Season.Sectors, Wiper: f.Arc.Partial,
	}
	res, err := schedule.Simulate(field, pivot, first, days)
	if err != nil {
		return err
	}
	if *asJSON {
		return scheduleJSON(e, recs, f.Season.Crop, res)
	}
	fmt.Fprintf(e.stdout, "%s planted %s on %s; %s a pass at %s%% timer, a turn in %s, up to %s h a day\n\n",
		f.Season.Crop.Name, f.Season.Planted.Format("2 January"), f.Landing.Soil.Name, d.depth(pivot.Depth), number(timer, 0), hours(pivot.Turn), number(pivot.Hours, 0))
	w := table(e.stdout)
	fmt.Fprintln(w, "date\tstage\tET0\train\tran\tdepletion\tworst\treadily available\tshort\t")
	step := 7
	if *daily {
		step = 1
	}
	for i := 0; i < len(res.Days); i += step {
		end := min(i+step, len(res.Days))
		var et0, rain, ran float64
		short := 0
		last := res.Days[end-1]
		for _, day := range res.Days[i:end] {
			et0 += day.ET0
			rain += day.Rain
			ran += day.Ran
			short = max(short, day.Stressed)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t\n", recs[i].Date.Format("2006-01-02"), f.Season.Crop.Stage(last.Day), d.depth(et0), d.depth(rain), hours(ran*3600), d.depth(last.Mean), d.depth(last.Worst), d.depth(last.RAW), count(short, "sector"))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if *chart != "" {
		if err := depletionChart(e, d, *chart, f.Season.Crop.Name, res); err != nil {
			return err
		}
	}
	fmt.Fprintf(e.stdout, "\n%s turns in %s, %s gross over the field\n", number(res.Turns, 1), hours(res.Hours*3600), d.depth(res.Gross))
	if f.Supply.Given && f.Supply.Curve.Flow > 0 {
		kw, err := supplyPower(f)
		if err != nil {
			return err
		}
		energy := kw * res.Hours
		fmt.Fprintf(e.stdout, "the pump draws %s for that: %s kWh", d.power(kw*1000), number(energy, 0))
		if f.Supply.Price > 0 {
			fmt.Fprintf(e.stdout, ", %s at %s a kWh", number(energy*f.Supply.Price, 2), number(f.Supply.Price, 3))
		}
		fmt.Fprintln(e.stdout)
	}
	if res.Stressed > 0 {
		k, worst := res.WorstSector()
		width := f.Arc.Sweep() / float64(pivot.Sectors)
		from := math.Mod(f.Arc.From+float64(k)*width, 360)
		fmt.Fprintf(e.stdout, "the crop went short on %s; the worst sector, %s to %s degrees, on %s\n",
			count(res.Stressed, "sector day"), number(from, 0), number(from+width, 0), count(worst.Stressed, "day"))
		return errFindings
	}
	fmt.Fprintln(e.stdout, "the crop never went short of water")
	return nil
}

// depletionChart draws the field's mean and worst depletion through the days against
// the readily available water.
func depletionChart(e env, d display, out, crop string, res schedule.Result) error {
	unit := d.pick("mm", "in")
	mean := svg.Series{Name: "mean depletion", Colour: "#2e6da4", Fill: true}
	worst := svg.Series{Name: "worst sector", Colour: "#a0522d"}
	raw := svg.Series{Name: "readily available", Colour: "#4a8a3a"}
	for i, day := range res.Days {
		x := float64(i)
		mean.X, mean.Y = append(mean.X, x), append(mean.Y, units.In(day.Mean, units.Depth, unit))
		worst.X, worst.Y = append(worst.X, x), append(worst.Y, units.In(day.Worst, units.Depth, unit))
		raw.X, raw.Y = append(raw.X, x), append(raw.Y, units.In(day.RAW, units.Depth, unit))
	}
	c := svg.Chart{Title: crop + ": the root zone through the days", XLabel: "days", YLabel: unit, Series: []svg.Series{mean, worst, raw}}
	return writeOut(e, out, c.Draw())
}

type dayJSON struct {
	Date     string  `json:"date"`
	Stage    string  `json:"stage"`
	ET0      float64 `json:"et0_mm"`
	Rain     float64 `json:"rain_mm"`
	Ran      float64 `json:"ran_h"`
	Mean     float64 `json:"mean_depletion_mm"`
	Worst    float64 `json:"worst_depletion_mm"`
	RAW      float64 `json:"readily_available_mm"`
	Stressed int     `json:"sectors_short"`
}

func scheduleJSON(e env, recs []et.Record, c crop.Crop, res schedule.Result) error {
	days := make([]dayJSON, len(res.Days))
	for i, d := range res.Days {
		days[i] = dayJSON{recs[i].Date.Format("2006-01-02"), c.Stage(d.Day), round(d.ET0*1000, 2), round(d.Rain*1000, 2), round(d.Ran, 2), round(d.Mean*1000, 2), round(d.Worst*1000, 2), round(d.RAW*1000, 2), d.Stressed}
	}
	err := writeJSON(e, map[string]any{"days": days, "turns": round(res.Turns, 3), "hours": round(res.Hours, 2), "gross_mm": round(res.Gross*1000, 2), "sector_days_short": res.Stressed})
	if err == nil && res.Stressed > 0 {
		return errFindings
	}
	return err
}
