package et

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/pivotwright/units"
)

// Record is one row of a weather file: the day and the rain that fell on it.
type Record struct {
	Date time.Time
	Day  Day
	Rain float64 // m; NaN when not measured
}

// known are the weather columns the reader takes, and where each reading goes.
var known = map[string]func(r *Record, v float64){
	"tmax":   func(r *Record, v float64) { r.Day.Tmax = v },
	"tmin":   func(r *Record, v float64) { r.Day.Tmin = v },
	"tdew":   func(r *Record, v float64) { r.Day.Tdew = v },
	"rhmax":  func(r *Record, v float64) { r.Day.RHmax = v },
	"rhmin":  func(r *Record, v float64) { r.Day.RHmin = v },
	"rhmean": func(r *Record, v float64) { r.Day.RHmean = v },
	"wind":   func(r *Record, v float64) { r.Day.Wind = v },
	"solar":  func(r *Record, v float64) { r.Day.Solar = v },
	"sun":    func(r *Record, v float64) { r.Day.Sun = v },
	"rain":   func(r *Record, v float64) { r.Rain = v },
}

// convert turns a reading in the header's unit into the unit Day holds.
func convert(name, unit string) (func(float64) float64, error) {
	u := strings.ToLower(unit)
	same := func(v float64) float64 { return v }
	switch name {
	case "tmax", "tmin", "tdew":
		switch u {
		case "c", "":
			return same, nil
		case "f":
			return func(v float64) float64 { return (v - 32) * 5 / 9 }, nil
		}
		return nil, fmt.Errorf("%s: %q is not C or F", name, unit)
	case "rhmax", "rhmin", "rhmean":
		if u == "%" || u == "" {
			return same, nil
		}
		return nil, fmt.Errorf("%s: humidity is in %%", name)
	case "wind":
		f, ok := units.Factor(units.Speed, u)
		if !ok {
			return nil, fmt.Errorf("wind: %q is not a speed", unit)
		}
		return func(v float64) float64 { return v * f }, nil
	case "solar":
		switch u {
		case "mj/m2", "":
			return same, nil
		case "w/m2":
			return func(v float64) float64 { return v * 0.0864 }, nil
		case "langley", "ly":
			return func(v float64) float64 { return v * 0.04184 }, nil
		}
		return nil, fmt.Errorf("solar: %q is not MJ/m2, W/m2 or langley", unit)
	case "sun":
		if u == "h" || u == "" {
			return same, nil
		}
		return nil, errors.New("sun: hours of sunshine are in h")
	case "rain":
		f, ok := units.Factor(units.Depth, u)
		if !ok {
			return nil, fmt.Errorf("rain: %q is not a depth", unit)
		}
		return func(v float64) float64 { return v * f }, nil
	}
	return nil, fmt.Errorf("no weather column %q", name)
}

// ReadWeather reads daily weather written as CSV, one row a day, with a date column
// (2025-06-01) and any of tmax, tmin, tdew, rhmax, rhmin, rhmean, wind, solar, sun and
// rain, each with its unit in brackets: tmax (F), wind (mph), rain (in). A blank cell is
// a reading not taken. Rows must run day after day without a gap.
func ReadWeather(r io.Reader) ([]Record, error) {
	cr := csv.NewReader(r)
	cr.Comment = '#'
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, errors.New("the weather file needs a header row and at least one day")
	}
	dateAt := -1
	type col struct {
		at   int
		set  func(*Record, float64)
		conv func(float64) float64
	}
	var cols []col
	for i, h := range rows[0] {
		name, unit, _ := strings.Cut(strings.TrimSpace(h), "(")
		name = strings.ToLower(strings.TrimSpace(name))
		unit = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(unit), ")"))
		if name == "date" {
			dateAt = i
			continue
		}
		set, ok := known[name]
		if !ok {
			return nil, fmt.Errorf("header: no weather column %q", name)
		}
		conv, err := convert(name, unit)
		if err != nil {
			return nil, fmt.Errorf("header: %v", err)
		}
		cols = append(cols, col{i, set, conv})
	}
	if dateAt < 0 {
		return nil, errors.New("header: no date column")
	}
	var out []Record
	for n, row := range rows[1:] {
		line := n + 2
		if len(row) != len(rows[0]) {
			return nil, fmt.Errorf("row %d: %d cells under %d headings", line, len(row), len(rows[0]))
		}
		date, err := time.Parse("2006-01-02", strings.TrimSpace(row[dateAt]))
		if err != nil {
			return nil, fmt.Errorf("row %d: %q is not a date such as 2025-06-01", line, row[dateAt])
		}
		if len(out) > 0 && !date.Equal(out[len(out)-1].Date.AddDate(0, 0, 1)) {
			return nil, fmt.Errorf("row %d: %s does not follow %s", line, date.Format("2006-01-02"), out[len(out)-1].Date.Format("2006-01-02"))
		}
		rec := Record{Date: date, Day: Blank(date.Year(), date.YearDay()), Rain: math.NaN()}
		for _, c := range cols {
			cell := strings.TrimSpace(row[c.at])
			if cell == "" {
				continue
			}
			v, err := strconv.ParseFloat(cell, 64)
			if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
				return nil, fmt.Errorf("row %d: %q is not a number", line, cell)
			}
			c.set(&rec, c.conv(v))
		}
		out = append(out, rec)
	}
	return out, nil
}
