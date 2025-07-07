package cli

import (
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/craftbyte-dev/pivotwright/et"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("et", command{
		summary: "reference ET a day from a weather file by FAO 56 Penman-Monteith",
		usage:   "pivotwright et --lat DEG [--elevation Z] [--wind-at H] [--units metric|us] <weather.csv>",
		run:     runET,
	})
}

// window are the --from and --to options that keep part of a weather file.
type window struct{ from, to *string }

func addWindow(fs *flag.FlagSet) window {
	return window{
		from: fs.String("from", "", "start on this day of the weather file, such as 2025-07-01"),
		to:   fs.String("to", "", "end on this day of the weather file"),
	}
}

// read reads a weather file and keeps the days from --from to --to.
func (w window) read(path string) ([]et.Record, error) {
	recs, err := readWeather(path)
	if err != nil {
		return nil, err
	}
	bound := func(name, text string) (time.Time, bool, error) {
		if text == "" {
			return time.Time{}, false, nil
		}
		t, err := time.Parse("2006-01-02", text)
		if err != nil {
			return t, false, usagef("--%s: %q is not a date such as 2025-07-01", name, text)
		}
		return t, true, nil
	}
	from, hasFrom, err := bound("from", *w.from)
	if err != nil {
		return nil, err
	}
	to, hasTo, err := bound("to", *w.to)
	if err != nil {
		return nil, err
	}
	var out []et.Record
	for _, r := range recs {
		if hasFrom && r.Date.Before(from) || hasTo && r.Date.After(to) {
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s has no days from %s to %s", path, or(*w.from, "its start"), or(*w.to, "its end"))
	}
	return out, nil
}

func or(s, otherwise string) string {
	if s == "" {
		return otherwise
	}
	return s
}

// readWeather opens and reads a weather file.
func readWeather(path string) ([]et.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	recs, err := et.ReadWeather(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return recs, nil
}

// siteFlags are the options that place a weather station.
type siteFlags struct{ lat, elevation, windAt *string }

func (s siteFlags) site() (et.Site, error) {
	var site et.Site
	if *s.lat == "" {
		return site, usagef("give the station's latitude with --lat, north positive")
	}
	if _, err := fmt.Sscanf(*s.lat, "%g", &site.Latitude); err != nil || math.Abs(site.Latitude) > 66.5 {
		return site, usagef("--lat: %q is not a latitude pivots are farmed at", *s.lat)
	}
	var err error
	if site.Elevation, err = units.Parse(*s.elevation, units.Length); err != nil {
		return site, usagef("--elevation: %v", err)
	}
	if site.WindAt, err = units.Parse(*s.windAt, units.Length); err != nil || !(site.WindAt > 0.5) {
		return site, usagef("--wind-at: %q is not an anemometer height", *s.windAt)
	}
	return site, nil
}

func addSiteFlags(fs interface {
	String(name, value, usage string) *string
}) siteFlags {
	return siteFlags{
		lat:       fs.String("lat", "", "the station's latitude in degrees, north positive"),
		elevation: fs.String("elevation", "0 m", "the station's height above sea level"),
		windAt:    fs.String("wind-at", "2 m", "the height the wind was measured at"),
	}
}

func runET(e env, args []string) error {
	fs := flags("et")
	override := unitsFlag(fs)
	sf := addSiteFlags(fs)
	asJSON := fs.Bool("json", false, "write every day as JSON, in SI units")
	win := addWindow(fs)
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	site, err := sf.site()
	if err != nil {
		return err
	}
	d, err := plainDisplay(*override)
	if err != nil {
		return err
	}
	recs, err := win.read(path)
	if err != nil {
		return err
	}
	if *asJSON {
		return etJSON(e, site, recs)
	}
	w := table(e.stdout)
	fmt.Fprintln(w, "date\ttmax\ttmin\tradiation\tET0\train\t")
	var total, rain float64
	week := make([]float64, 0, len(recs))
	estimated := 0
	for _, r := range recs {
		res, err := et.PenmanMonteith(site, r.Day)
		if err != nil {
			return fmt.Errorf("%s: %v", r.Date.Format("2006-01-02"), err)
		}
		et0 := res.ET0 / 1000
		total += et0
		week = append(week, et0)
		mark := ""
		if res.Estimated {
			mark = " *"
			estimated++
		}
		rainText := ""
		if !math.IsNaN(r.Rain) {
			rain += r.Rain
			rainText = d.depth(r.Rain)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s%s\t%s\t%s\t\n", r.Date.Format("2006-01-02"), d.temperature(r.Day.Tmax), d.temperature(r.Day.Tmin), number(res.Rs, 1), mark, d.depth(et0), rainText)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "\n%s over %s, %s a day on average; rain %s\n", d.depth(total), count(len(recs), "day"), d.depth(total/float64(len(recs))), d.depth(rain))
	if len(week) >= 7 {
		peak, at := 0.0, 0
		for i := 0; i+7 <= len(week); i++ {
			s := 0.0
			for _, v := range week[i : i+7] {
				s += v
			}
			if s > peak {
				peak, at = s, i
			}
		}
		fmt.Fprintf(e.stdout, "the hottest week, from %s, used %s a day\n", recs[at].Date.Format("2 January"), d.depth(peak/7))
	}
	if estimated > 0 {
		fmt.Fprintf(e.stdout, "* radiation estimated from the temperature spread on %s\n", count(estimated, "day"))
	}
	return nil
}

type etDayJSON struct {
	Date      string   `json:"date"`
	ET0       float64  `json:"et0_mm"`
	Radiation float64  `json:"radiation_MJ_m2"`
	Estimated bool     `json:"radiation_estimated"`
	Rain      *float64 `json:"rain_mm,omitempty"`
}

func etJSON(e env, site et.Site, recs []et.Record) error {
	days := make([]etDayJSON, len(recs))
	for i, r := range recs {
		res, err := et.PenmanMonteith(site, r.Day)
		if err != nil {
			return fmt.Errorf("%s: %v", r.Date.Format("2006-01-02"), err)
		}
		days[i] = etDayJSON{Date: r.Date.Format("2006-01-02"), ET0: round(res.ET0, 2), Radiation: round(res.Rs, 2), Estimated: res.Estimated}
		if !math.IsNaN(r.Rain) {
			mm := round(r.Rain*1000, 2)
			days[i].Rain = &mm
		}
	}
	return writeJSON(e, days)
}
