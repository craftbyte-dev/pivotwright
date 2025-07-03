package cli

import (
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/losses"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("losses", command{
		summary: "wind drift and evaporation from the nozzles in given weather",
		usage:   "pivotwright losses [--temperature T] [--humidity RH] [--wind U] [--units metric|us] <machine.json>",
		run:     runLosses,
	})
}

// temperature reads "30 C", "86 F" or a bare number of degrees Celsius.
func temperature(text string) (float64, error) {
	s := strings.ToUpper(strings.TrimSpace(text))
	f := false
	switch {
	case strings.HasSuffix(s, "F"):
		f, s = true, strings.TrimSuffix(s, "F")
	case strings.HasSuffix(s, "C"):
		s = strings.TrimSuffix(s, "C")
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a temperature such as 30 C or 86 F", text)
	}
	if f {
		v = (v - 32) * 5 / 9
	}
	return v, nil
}

func runLosses(e env, args []string) error {
	fs := flags("losses")
	override := unitsFlag(fs)
	wf := addWeatherFlags(fs)
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	w, err := wf.weather()
	if err != nil {
		return err
	}
	f, d, p, err := designed(path, *override)
	if err != nil {
		return err
	}
	var all []losses.Nozzle
	for _, sp := range p.Sprinklers {
		if !sp.Plugged {
			all = append(all, losses.Nozzle{Bore: sp.Size.Bore, Pressure: sp.Nozzle, Flow: sp.Flow})
		}
	}
	device := f.Landing.Device.Name
	height, ok := losses.Height[device]
	if !ok {
		height = 1
	}
	fmt.Fprintf(e.stdout, "%s, %s%% humidity, wind %s; %s, %s of the nomograph's loss for the height it throws from\n\n", d.temperature(w.Temperature), number(w.Humidity, 0), d.speedWind(w.Wind), device, number(height*100, 0)+"%")
	tw := table(e.stdout)
	fmt.Fprintln(tw, "\tradius\tnozzle\tat nozzle\tlost\t")
	towers := f.Machine.Towers()
	next := 0
	for _, sp := range p.Sprinklers {
		if next >= len(towers) || sp.Plugged || sp.Radius < towers[next]-sp.Width() {
			continue
		}
		loss := losses.For(device, sp.Size.Bore, sp.Nozzle, w)
		fmt.Fprintf(tw, "tower %d\t%s\t%s\t%s\t%s%%\t\n", next+1, d.length(sp.Radius), sp.Size, d.pressure(sp.Nozzle), number(loss*100, 1))
		next++
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	share := losses.Weighted(all, w) * height
	fmt.Fprintf(e.stdout, "\nacross the package %s%% of the water is lost; of %s through the nozzles %s reaches the ground\n",
		number(share*100, 1), d.flow(p.Flow), d.flow(p.Flow*(1-share)))
	return nil
}

func (d display) speedWind(v float64) string {
	if d.us {
		return units.Format(v, units.Speed, "mph", 1)
	}
	return units.Format(v, units.Speed, "m/s", 1)
}

// weatherFlags are the options that give the air a pass is made in.
type weatherFlags struct {
	temp, wind *string
	rh         *float64
}

func addWeatherFlags(fs *flag.FlagSet) weatherFlags {
	return weatherFlags{
		temp: fs.String("temperature", "30 C", "air temperature, in C or F"),
		rh:   fs.Float64("humidity", 30, "relative humidity, percent"),
		wind: fs.String("wind", "4 m/s", "wind speed, such as 4 m/s or 10 mph"),
	}
}

func (wf weatherFlags) weather() (losses.Weather, error) {
	var w losses.Weather
	var err error
	if w.Temperature, err = temperature(*wf.temp); err != nil {
		return w, usagef("--temperature: %v", err)
	}
	w.Humidity = *wf.rh
	if w.Wind, err = units.Parse(*wf.wind, units.Speed); err != nil {
		return w, usagef("--wind: %v", err)
	}
	if err := w.Validate(); err != nil {
		return w, usagef("%v", err)
	}
	return w, nil
}

// packageLoss is the share of a package's water lost in the weather, each nozzle scaled
// for the height its device throws from.
func packageLoss(f config.File, p design.Package, w losses.Weather) float64 {
	var lost, flow float64
	for _, sp := range p.Sprinklers {
		if !sp.Plugged {
			lost += sp.Flow * losses.For(f.Landing.Device.Name, sp.Size.Bore, sp.Nozzle, w)
			flow += sp.Flow
		}
	}
	if flow == 0 {
		return 0
	}
	return lost / flow
}
