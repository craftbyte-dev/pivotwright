package cli

// How values are written: in the units the machine file asks for, never as -0.

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/units"
)

// display writes quantities in one system of units.
type display struct{ us bool }

func displayFor(f config.File) display { return display{us: f.Units == "us"} }

func (d display) pick(metric, us string) string {
	if d.us {
		return us
	}
	return metric
}

func (d display) write(v float64, kind units.Kind, metric, us string, decimals int) string {
	return units.Format(v, kind, d.pick(metric, us), decimals)
}

func (d display) length(v float64) string { return d.write(v, units.Length, "m", "ft", 1) }
func (d display) pressure(v float64) string {
	if d.us {
		return units.Format(v, units.Pressure, "psi", 1)
	}
	return units.Format(v, units.Pressure, "kPa", 0)
}
func (d display) flow(v float64) string      { return d.write(v, units.Flow, "L/s", "gpm", 1) }
func (d display) smallFlow(v float64) string { return d.write(v, units.Flow, "L/min", "gpm", 2) }
func (d display) area(v float64) string      { return d.write(v, units.Area, "ha", "ac", 1) }
func (d display) depth(v float64) string {
	if d.us {
		return units.Format(v, units.Depth, "in", 2)
	}
	return units.Format(v, units.Depth, "mm", 1)
}

func (d display) rate(v float64) string {
	if d.us {
		return units.Format(v, units.Rate, "in/h", 2)
	}
	return units.Format(v, units.Rate, "mm/h", 0)
}

// temperature writes degrees Celsius, or Fahrenheit in US units.
func (d display) temperature(c float64) string {
	if d.us {
		return number(c*9/5+32, 0) + " F"
	}
	return number(c, 1) + " C"
}

// hours writes a duration as hours to one decimal.
func hours(seconds float64) string { return number(seconds/3600, 1) + " h" }

// number writes a plain number to the given decimals, never as -0.
func number(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}

// designed reads a machine file, applies a --units override and designs its package,
// which most commands start from.
func designed(path, override string) (config.File, display, design.Package, error) {
	f, d, err := load(path, override)
	if err != nil {
		return f, d, design.Package{}, err
	}
	p, err := design.Design(f.Machine, f.Spec)
	return f, d, p, err
}

// table lines up columns to the right, as every report's tables are.
func table(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 2, 4, 2, ' ', tabwriter.AlignRight)
}

// plainDisplay is the display for a command with no machine file to take units from.
func plainDisplay(override string) (display, error) {
	switch override {
	case "", "metric":
		return display{}, nil
	case "us":
		return display{us: true}, nil
	}
	return display{}, usagef(`--units takes "metric" or "us", not %q`, override)
}

// unitsFlag lets a command override the machine file's choice of units.
func unitsFlag(fs *flag.FlagSet) *string {
	return fs.String("units", "", `write results in "metric" or "us" units, whatever the file says`)
}

// load reads a machine file and applies a --units override.
func load(path, override string) (config.File, display, error) {
	f, err := config.Load(path)
	if err != nil {
		return f, display{}, err
	}
	switch override {
	case "":
	case "metric", "us":
		f.Units = override
	default:
		return f, display{}, usagef(`--units takes "metric" or "us", not %q`, override)
	}
	return f, displayFor(f), nil
}

// count writes a number of things, "1 outlet" or "3 outlets".
func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return strconv.Itoa(n) + " " + thing + "s"
}

// missing is the error for a command that needs a part of the machine file the file
// leaves out.
func missing(key, what string) error {
	return fmt.Errorf("the machine file gives no %q %s; pivotwright help files shows how to write it", key, what)
}
