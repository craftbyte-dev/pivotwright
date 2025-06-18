package config

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/craftbyte-dev/pivotwright/crop"
	"github.com/craftbyte-dev/pivotwright/et"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Season is the crop the machine waters and how it is run through the season.
type Season struct {
	Given      bool
	Crop       crop.Crop
	Planted    time.Time
	Site       et.Site
	Depth      float64 // gross depth a pass puts on, m
	Hours      float64 // hours a day the machine may run
	Efficiency float64 // share of the gross depth reaching the roots
	Sectors    int
	// Start is the depletion of the root zone on the weather file's first day.
	Start float64
}

type rawSite struct {
	Latitude  *float64 `json:"latitude"`
	Elevation string   `json:"elevation"`
	WindAt    string   `json:"windAt"`
}

type rawSeason struct {
	Crop       string   `json:"crop"`
	Stages     []int    `json:"stages"`
	Planted    string   `json:"planted"`
	Site       *rawSite `json:"site"`
	Depth      string   `json:"depth"`
	Hours      *float64 `json:"hours"`
	Efficiency *float64 `json:"efficiency"`
	Sectors    int      `json:"sectors"`
	Start      string   `json:"start"`
}

func season(r *rawSeason) (Season, error) {
	s := Season{Hours: 24, Efficiency: 0.85, Sectors: 36}
	if r == nil {
		return s, nil
	}
	s.Given = true
	if r.Crop == "" {
		return s, errors.New("season.crop: is needed")
	}
	c, err := crop.Find(r.Crop)
	if err != nil {
		return s, fmt.Errorf("season.crop: %v", err)
	}
	if r.Stages != nil {
		if len(r.Stages) != 4 {
			return s, fmt.Errorf("season.stages: give the days of the four stages, not %d", len(r.Stages))
		}
		copy(c.Stages[:], r.Stages)
	}
	if err := c.Validate(); err != nil {
		return s, fmt.Errorf("season.stages: %v", err)
	}
	s.Crop = c
	if s.Planted, err = time.Parse("2006-01-02", r.Planted); err != nil {
		return s, fmt.Errorf("season.planted: %q is not a date such as 2025-05-01", r.Planted)
	}
	if r.Site == nil || r.Site.Latitude == nil {
		return s, errors.New("season.site.latitude: is needed for the radiation")
	}
	s.Site.Latitude = *r.Site.Latitude
	if math.Abs(s.Site.Latitude) > 66.5 {
		return s, fmt.Errorf("season.site.latitude: %g is not a latitude pivots are farmed at", s.Site.Latitude)
	}
	if r.Site.Elevation != "" {
		if s.Site.Elevation, err = units.Parse(r.Site.Elevation, units.Length); err != nil {
			return s, fmt.Errorf("season.site.elevation: %v", err)
		}
	}
	if s.Site.WindAt, err = quantity("season.site.windAt", r.Site.WindAt, units.Length, false); err != nil {
		return s, err
	}
	if s.Depth, err = quantity("season.depth", r.Depth, units.Depth, true); err != nil {
		return s, err
	}
	if !(s.Depth > 0) {
		return s, errors.New("season.depth: a pass must put some water on")
	}
	if r.Hours != nil {
		if !(*r.Hours > 0 && *r.Hours <= 24) {
			return s, fmt.Errorf("season.hours: %g is not hours in a day", *r.Hours)
		}
		s.Hours = *r.Hours
	}
	if r.Efficiency != nil {
		if !(*r.Efficiency > 0 && *r.Efficiency <= 1) {
			return s, fmt.Errorf("season.efficiency: %g is not a share", *r.Efficiency)
		}
		s.Efficiency = *r.Efficiency
	}
	if s.Start, err = quantity("season.start", r.Start, units.Depth, false); err != nil {
		return s, err
	}
	if s.Start > 0.5 {
		return s, fmt.Errorf("season.start: %s is more water than a root zone holds", r.Start)
	}
	if r.Sectors != 0 {
		if r.Sectors < 4 || r.Sectors > 720 {
			return s, fmt.Errorf("season.sectors: %d; use 4 to 720", r.Sectors)
		}
		s.Sectors = r.Sectors
	}
	return s, nil
}

// waterHeld reads water held by a soil written as one depth over another, such as
// "1.8 in/ft" or "150 mm/m", and returns metres a metre.
func waterHeld(text string) (float64, error) {
	top, bottom, ok := strings.Cut(text, "/")
	if !ok {
		return 0, fmt.Errorf("%q is not a depth of water a depth of soil, such as 1.8 in/ft", text)
	}
	w, err := units.Parse(top, units.Depth)
	if err != nil {
		return 0, err
	}
	perUnit, ok := units.Factor(units.Length, strings.TrimSpace(bottom))
	if !ok {
		return 0, fmt.Errorf("%q is not a unit of soil depth", bottom)
	}
	v := w / perUnit
	if !(v > 0 && v < 0.4) {
		return 0, fmt.Errorf("%s is more water than soil holds", text)
	}
	return v, nil
}
