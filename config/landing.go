package config

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/soil"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Landing is what happens where the water lands: the kind of sprinkler, so the band it
// wets, and the soil it lands on.
type Landing struct {
	Device  pattern.Device
	Soil    soil.Soil
	HasSoil bool
	Wetness float64 // share of the way from dry to saturated before the pass
	Storage float64 // depth the surface hollows hold, m
}

type rawSprinkler struct {
	Type  string `json:"type"`
	Throw string `json:"throw"`
}

type rawSoil struct {
	Texture   string   `json:"texture"`
	Ks        string   `json:"ks"`
	Available string   `json:"available"`
	Wetness   *float64 `json:"wetness"`
	Storage   string   `json:"storage"`
}

// DefaultWetness is the soil moisture a pass is worked out from when the file gives
// none: four tenths of the way to saturated, a soil due for water.
const DefaultWetness = 0.4

func landing(rs *rawSprinkler, rsoil *rawSoil) (Landing, error) {
	l := Landing{Device: pattern.Devices["spray"], Wetness: DefaultWetness}
	if rs != nil {
		if rs.Type != "" {
			d, err := pattern.Find(rs.Type)
			if err != nil {
				return l, fmt.Errorf("sprinkler.type: %v", err)
			}
			l.Device = d
		}
		if rs.Throw != "" {
			w, err := quantity("sprinkler.throw", rs.Throw, units.Length, true)
			if err != nil {
				return l, err
			}
			if !(w > 0) || w > 60 {
				return l, fmt.Errorf("sprinkler.throw: %s is not a wetted diameter", rs.Throw)
			}
			l.Device.Throw = w
		}
	}
	if rsoil == nil {
		return l, nil
	}
	if rsoil.Texture == "" {
		return l, errors.New("soil.texture: is needed")
	}
	s, err := soil.Find(rsoil.Texture)
	if err != nil {
		return l, fmt.Errorf("soil.texture: %v", err)
	}
	if rsoil.Ks != "" {
		ks, err := quantity("soil.ks", rsoil.Ks, units.Rate, true)
		if err != nil {
			return l, err
		}
		if !(ks > 0) {
			return l, errors.New("soil.ks: must be above zero")
		}
		s.Ks = ks
	}
	if rsoil.Available != "" {
		v, err := waterHeld(rsoil.Available)
		if err != nil {
			return l, fmt.Errorf("soil.available: %v", err)
		}
		s.Available = v
	}
	l.Soil, l.HasSoil = s, true
	if rsoil.Wetness != nil {
		if *rsoil.Wetness < 0 || *rsoil.Wetness >= 1 {
			return l, fmt.Errorf("soil.wetness: %g is not a share from 0 up to 1", *rsoil.Wetness)
		}
		l.Wetness = *rsoil.Wetness
	}
	if l.Storage, err = quantity("soil.storage", rsoil.Storage, units.Depth, false); err != nil {
		return l, err
	}
	return l, nil
}
