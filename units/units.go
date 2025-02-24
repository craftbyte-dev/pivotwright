// Package units reads and writes the quantities a centre pivot is described in.
//
// Values are held in SI base units: metres, pascals, cubic metres a second, square
// metres, metres a second, seconds, and metres a second for rates of application. A
// machine file can be written in either metric or US units, or a mix, and every reader
// goes through Parse so a missing or wrong unit is reported the same way everywhere.
package units

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Kind is what a quantity measures.
type Kind int

const (
	Length Kind = iota
	Depth
	Pressure
	Flow
	Area
	Speed
	Duration
	Rate
)

var kindNames = [...]string{"length", "depth", "pressure", "flow", "area", "speed", "duration", "rate"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// Conversion factors to SI.
const (
	Inch   = 0.0254
	Foot   = 0.3048
	PSI    = 6894.757293168361
	Gallon = 3.785411784e-3
	Acre   = 4046.8564224
	Minute = 60.0
	Hour   = 3600.0
	Day    = 86400.0
	// Head is one metre of water at 20 C.
	Head = 9789.0
)

var lengths = map[string]float64{
	"m": 1, "metre": 1, "metres": 1, "meter": 1, "meters": 1,
	"cm": 0.01, "mm": 0.001, "km": 1000,
	"ft": Foot, "foot": Foot, "feet": Foot,
	"in": Inch, "inch": Inch, "inches": Inch,
	"yd": 0.9144, "mi": 1609.344,
}

var factors = map[Kind]map[string]float64{
	Length: lengths,
	Depth:  lengths,
	Pressure: {
		"pa": 1, "kpa": 1000, "mpa": 1e6, "bar": 1e5, "psi": PSI,
		"m head": Head, "mh2o": Head, "ft head": Head * Foot,
	},
	Flow: {
		"m3/s": 1, "m3/h": 1 / Hour, "l/s": 1e-3, "l/min": 1e-3 / Minute, "l/h": 1e-3 / Hour,
		"gpm": Gallon / Minute, "gal/min": Gallon / Minute,
	},
	Area: {
		"m2": 1, "ha": 1e4, "km2": 1e6, "ac": Acre, "acre": Acre, "acres": Acre,
		"ft2": Foot * Foot,
	},
	Speed: {
		"m/s": 1, "m/min": 1 / Minute, "m/h": 1 / Hour, "km/h": 1000 / Hour,
		"ft/s": Foot, "ft/min": Foot / Minute, "ft/h": Foot / Hour, "mph": 1609.344 / Hour,
	},
	Duration: {
		"s": 1, "sec": 1, "min": Minute, "h": Hour, "hr": Hour, "hrs": Hour, "hours": Hour,
		"d": Day, "day": Day, "days": Day,
	},
	Rate: {
		"m/s": 1, "mm/h": 1e-3 / Hour, "mm/hr": 1e-3 / Hour, "mm/d": 1e-3 / Day,
		"mm/day": 1e-3 / Day, "in/h": Inch / Hour, "in/hr": Inch / Hour, "in/d": Inch / Day,
		"in/day": Inch / Day,
	},
}

// examples are named in the message for a quantity written without a unit.
var examples = map[Kind]string{
	Length: "m or ft", Depth: "mm or in", Pressure: "psi or kPa", Flow: "L/s or gpm",
	Area: "ha or ac", Speed: "m/min or ft/min", Duration: "h or min", Rate: "mm/h or in/h",
}

var number = regexp.MustCompile(`^[-+]?(\d+(\.\d*)?|\.\d+)([eE][-+]?\d+)?(/\d+)?`)

// Parse reads a quantity such as "55 psi", "12.5m" or "3/8 in" and returns it in SI.
func Parse(text string, kind Kind) (float64, error) {
	table, ok := factors[kind]
	if !ok {
		return 0, fmt.Errorf("no quantity of kind %v", kind)
	}
	s := strings.TrimSpace(text)
	num := number.FindString(s)
	if num == "" {
		return 0, fmt.Errorf("%q is not a %v: it does not start with a number", text, kind)
	}
	v, err := readNumber(num)
	if err != nil {
		return 0, fmt.Errorf("%q is not a %v: %v", text, kind, err)
	}
	unit := strings.ToLower(strings.Join(strings.Fields(s[len(num):]), " "))
	if unit == "" {
		return 0, fmt.Errorf("%q needs a unit of %v, such as %s", text, kind, examples[kind])
	}
	f, ok := table[unit]
	if !ok {
		return 0, fmt.Errorf("%q is not a %v: %q is not a unit of %v (%s)", text, kind, unit, kind, strings.Join(Names(kind), ", "))
	}
	return v * f, nil
}

func readNumber(num string) (float64, error) {
	top, bottom, frac := strings.Cut(num, "/")
	v, err := strconv.ParseFloat(top, 64)
	if err != nil {
		return 0, err
	}
	if frac {
		d, err := strconv.ParseFloat(bottom, 64)
		if err != nil || d == 0 {
			return 0, fmt.Errorf("%s is not a fraction", num)
		}
		v /= d
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%s is out of range", num)
	}
	return v, nil
}

// Names lists the units of a kind in order.
func Names(kind Kind) []string {
	out := make([]string, 0, len(factors[kind]))
	for n := range factors[kind] {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Factor is the SI value of one unit of a kind, and whether the unit is known.
func Factor(kind Kind, unit string) (float64, bool) {
	f, ok := factors[kind][strings.ToLower(unit)]
	return f, ok
}

// In converts an SI value to the named unit. It panics on a unit it does not know, since
// the units it is called with are written in the program, not read.
func In(v float64, kind Kind, unit string) float64 {
	f, ok := Factor(kind, unit)
	if !ok {
		panic(fmt.Sprintf("units: no %v unit %q", kind, unit))
	}
	return v / f
}

// Format writes an SI value in the named unit to the given decimals, never as -0.
func Format(v float64, kind Kind, unit string, decimals int) string {
	x := In(v, kind, unit)
	s := strconv.FormatFloat(x, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s + " " + unit
}
