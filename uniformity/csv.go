package uniformity

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/pivotwright/units"
)

// Read reads a catch can test written as CSV with a header row naming a radius column and
// either a depth or a volume column, each with its unit in brackets:
//
//	radius (ft),depth (in)
//	radius (m),volume (mL)
//
// A volume is turned into a depth over the mouth of a can of the given diameter. Blank
// lines and lines starting with # are skipped.
func Read(r io.Reader, can float64) ([]Can, error) {
	cr := csv.NewReader(r)
	cr.Comment = '#'
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("the file has no header row")
	}
	ri, di, rf, df := -1, -1, 0.0, 0.0
	volume := false
	for i, h := range rows[0] {
		name, unit := column(h)
		switch name {
		case "radius":
			f, ok := units.Factor(units.Length, unit)
			if !ok {
				return nil, fmt.Errorf("header: %q is not a unit of length", unit)
			}
			ri, rf = i, f
		case "depth":
			f, ok := units.Factor(units.Depth, unit)
			if !ok {
				return nil, fmt.Errorf("header: %q is not a unit of depth", unit)
			}
			di, df = i, f
		case "volume":
			f, ok := volumes[strings.ToLower(unit)]
			if !ok {
				return nil, fmt.Errorf("header: %q is not a unit of volume (mL, L, cm3, floz)", unit)
			}
			di, df, volume = i, f, true
		}
	}
	if ri < 0 || di < 0 {
		return nil, errors.New("header: wanted a radius column and a depth or volume column, such as radius (m),depth (mm)")
	}
	if volume {
		if !(can > 0) {
			return nil, errors.New("volumes need the diameter of the cans' mouths")
		}
		df /= math.Pi * can * can / 4
	}
	var cans []Can
	for n, row := range rows[1:] {
		if len(row) <= ri || len(row) <= di {
			return nil, fmt.Errorf("row %d: too few columns", n+2)
		}
		rv, err1 := strconv.ParseFloat(strings.TrimSpace(row[ri]), 64)
		dv, err2 := strconv.ParseFloat(strings.TrimSpace(row[di]), 64)
		if err1 != nil || err2 != nil || math.IsInf(rv, 0) || math.IsInf(dv, 0) {
			return nil, fmt.Errorf("row %d: %q and %q are not both numbers", n+2, row[ri], row[di])
		}
		cans = append(cans, Can{Radius: rv * rf, Depth: dv * df})
	}
	return cans, nil
}

var volumes = map[string]float64{"ml": 1e-6, "cm3": 1e-6, "l": 1e-3, "floz": 29.5735295625e-6}

// column splits a header such as "radius (ft)" into its name and unit.
func column(h string) (string, string) {
	h = strings.TrimSpace(h)
	name, rest, ok := strings.Cut(h, "(")
	if !ok {
		return strings.ToLower(h), ""
	}
	return strings.ToLower(strings.TrimSpace(name)), strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), ")"))
}
