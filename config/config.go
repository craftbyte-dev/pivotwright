// Package config reads a machine file: the pivot's spans and the sprinkler package it
// is to carry, written in JSON with a unit on every quantity.
//
// Every mistake is reported with the path to the key, such as spans[2].length, so a long
// file can be put right without hunting.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/units"
)

// File is a machine file read and checked.
type File struct {
	Name    string
	Units   string // "metric" or "us": how results are written
	Machine machine.Machine
	Spec    design.Spec
	// Speed is the last tower's full speed, m/s; 0 when the file does not give it.
	Speed float64
	// Ground is the land under the machine. On a slope the package is designed with
	// the lateral pointing uphill, the hardest place to hold the end pressure.
	Ground Ground
	// Landing is the sprinkler kind and the soil the water lands on.
	Landing Landing
	// Season is the crop and how the machine is run through its season.
	Season Season
	// Supply is the pump and main line.
	Supply Supply
	// Field is the ground the machine stands in, and EndGun the gun at its end. The
	// package is designed with the gun running.
	Field  Field
	EndGun EndGun
	// Arc is the part of the circle the machine sweeps.
	Arc Arc
}

type rawSpan struct {
	Count   int    `json:"count"`
	Length  string `json:"length"`
	Pipe    string `json:"pipe"`
	Spacing string `json:"spacing"`
}

type rawFriction struct {
	Formula   string  `json:"formula"`
	C         float64 `json:"c"`
	Roughness string  `json:"roughness"`
	Joints    float64 `json:"joints"`
}

type raw struct {
	Name        string          `json:"name"`
	Units       string          `json:"units"`
	Spans       []rawSpan       `json:"spans"`
	Overhang    *rawSpan        `json:"overhang"`
	Flow        string          `json:"flow"`
	EndPressure string          `json:"endPressure"`
	Regulator   string          `json:"regulator"`
	Drop        string          `json:"drop"`
	Friction    *rawFriction    `json:"friction"`
	Catalog     json.RawMessage `json:"catalog"`
	Speed       string          `json:"speed"`
	Drive       *rawDrive       `json:"drive"`
	Ground      *rawGround      `json:"ground"`
	Sprinkler   *rawSprinkler   `json:"sprinkler"`
	Soil        *rawSoil        `json:"soil"`
	Season      *rawSeason      `json:"season"`
	Supply      *rawSupply      `json:"supply"`
	Field       *rawField       `json:"field"`
	EndGun      *rawEndGun      `json:"endGun"`
	Arc         *rawArc         `json:"arc"`
}

// DefaultSpacing is the outlet spacing of a span that does not give one: 114 inches,
// every other outlet of the common 57 inch pattern.
const DefaultSpacing = 114 * units.Inch

func machineOf(f *File, r raw) error {
	f.Machine.Name = r.Name
	if len(r.Spans) == 0 {
		return errors.New("spans: a machine needs at least one span")
	}
	for i, rs := range r.Spans {
		path := fmt.Sprintf("spans[%d]", i)
		s, err := span(path, rs)
		if err != nil {
			return err
		}
		n := rs.Count
		if n == 0 {
			n = 1
		}
		if n < 0 || n > 60 {
			return fmt.Errorf("%s.count: %d is not a number of spans", path, rs.Count)
		}
		for k := 0; k < n; k++ {
			f.Machine.Spans = append(f.Machine.Spans, s)
		}
	}
	if r.Overhang != nil {
		if r.Overhang.Count > 1 {
			return errors.New("overhang.count: a machine has one overhang")
		}
		s, err := span("overhang", *r.Overhang)
		if err != nil {
			return err
		}
		f.Machine.Overhang = s
	}
	return f.Machine.Validate()
}

func groundOf(f *File, r raw) (err error) {
	if f.Ground, err = ground(r.Ground); err != nil {
		return err
	}
	f.Spec.Conditions.Elevation = f.Ground.At(f.Ground.Toward)
	return nil
}

func landingOf(f *File, r raw) (err error) {
	f.Landing, err = landing(r.Sprinkler, r.Soil)
	return err
}

func seasonOf(f *File, r raw) (err error) {
	f.Season, err = season(r.Season)
	return err
}

func supplyOf(f *File, r raw) (err error) {
	f.Supply, err = supply(r.Supply)
	return err
}

func fieldOf(f *File, r raw) (err error) {
	f.Field, err = field(r.Field)
	return err
}

func endGunOf(f *File, r raw) (err error) {
	if f.EndGun, err = endGun(r.EndGun, f.Spec.End); err != nil {
		return err
	}
	if f.EndGun.Given {
		f.Spec.Conditions.EndFlow = f.EndGun.Gun.Flow()
	}
	return nil
}

func arcOf(f *File, r raw) (err error) {
	f.Arc, err = arc(r.Arc)
	return err
}

// speedOf reads the last tower's speed, given outright or worked out from its drive.
func speedOf(f *File, r raw) (err error) {
	if f.Speed, err = quantity("speed", r.Speed, units.Speed, false); err != nil {
		return err
	}
	if f.Speed > 10.0/60 {
		return fmt.Errorf("speed: %s is faster than any pivot tower drives; is it the speed of the last tower?", r.Speed)
	}
	if r.Drive == nil {
		return nil
	}
	if r.Speed != "" {
		return errors.New("drive: give the last tower's speed or its drive, not both")
	}
	f.Speed, err = driveSpeed(*r.Drive)
	return err
}

// Load reads a machine file from disk.
func Load(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	f, err := Parse(data)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// Parse reads a machine file.
func Parse(data []byte) (File, error) {
	var r raw
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return File{}, jsonError(data, err)
	}
	if dec.More() {
		return File{}, errors.New("more than one JSON value in the file")
	}
	f := File{Name: r.Name, Units: strings.ToLower(r.Units)}
	switch f.Units {
	case "":
		f.Units = "metric"
	case "metric", "us":
	default:
		return File{}, fmt.Errorf(`units: %q is neither "metric" nor "us"`, r.Units)
	}
	// each part of the file in turn; later parts lean on earlier ones, the end gun on
	// the end pressure the spec reads
	steps := []func(*File, raw) error{machineOf, spec, groundOf, landingOf, seasonOf, supplyOf, fieldOf, endGunOf, arcOf, speedOf}
	for _, step := range steps {
		if err := step(&f, r); err != nil {
			return File{}, err
		}
	}
	return f, nil
}

func span(path string, rs rawSpan) (machine.Span, error) {
	var s machine.Span
	var err error
	if s.Length, err = quantity(path+".length", rs.Length, units.Length, true); err != nil {
		return s, err
	}
	if rs.Pipe == "" {
		return s, fmt.Errorf("%s.pipe: is needed", path)
	}
	if s.Pipe, err = Pipe(rs.Pipe); err != nil {
		return s, fmt.Errorf("%s.pipe: %v", path, err)
	}
	s.Spacing = DefaultSpacing
	if rs.Spacing != "" {
		if s.Spacing, err = quantity(path+".spacing", rs.Spacing, units.Length, true); err != nil {
			return s, err
		}
	}
	if s.Spacing > s.Length {
		s.Spacing = s.Length
	}
	return s, nil
}

func spec(f *File, r raw) error {
	s := &f.Spec
	var err error
	if s.Flow, err = quantity("flow", r.Flow, units.Flow, true); err != nil {
		return err
	}
	if s.End, err = quantity("endPressure", r.EndPressure, units.Pressure, true); err != nil {
		return err
	}
	if s.Regulator, err = quantity("regulator", r.Regulator, units.Pressure, false); err != nil {
		return err
	}
	if s.Drop, err = quantity("drop", r.Drop, units.Length, false); err != nil {
		return err
	}
	if s.Catalog, err = catalog(r.Catalog); err != nil {
		return err
	}
	if s.Conditions.Friction, err = friction(r.Friction); err != nil {
		return err
	}
	if r.Friction != nil {
		if r.Friction.Joints < 0 || r.Friction.Joints > 5 {
			return fmt.Errorf("friction.joints: %g is not a joint's loss coefficient", r.Friction.Joints)
		}
		s.Conditions.Joint = r.Friction.Joints
	}
	return nil
}

func friction(r *rawFriction) (hydraulics.Friction, error) {
	if r == nil {
		return hydraulics.HazenWilliams{C: 130}, nil
	}
	switch strings.ToLower(r.Formula) {
	case "", "hazen-williams":
		if r.Roughness != "" {
			return nil, errors.New("friction.roughness: Hazen-Williams takes c, not a roughness")
		}
		c := r.C
		if c == 0 {
			c = 130
		}
		if c < 60 || c > 160 {
			return nil, fmt.Errorf("friction.c: %g is outside the 60 to 160 pipes have", c)
		}
		return hydraulics.HazenWilliams{C: c}, nil
	case "darcy-weisbach":
		if r.C != 0 {
			return nil, errors.New("friction.c: Darcy-Weisbach takes a roughness, not c")
		}
		e := 0.00015
		if r.Roughness != "" {
			v, err := quantity("friction.roughness", r.Roughness, units.Length, true)
			if err != nil {
				return nil, err
			}
			e = v
		}
		if e < 0 || e > 0.005 {
			return nil, fmt.Errorf("friction.roughness: %s is not a pipe roughness", r.Roughness)
		}
		return hydraulics.DarcyWeisbach{Roughness: e}, nil
	}
	return nil, fmt.Errorf("friction.formula: %q is neither hazen-williams nor darcy-weisbach", r.Formula)
}

// quantity reads one value, which must not be below zero.
func quantity(path, text string, kind units.Kind, required bool) (float64, error) {
	if text == "" {
		if required {
			return 0, fmt.Errorf("%s: is needed", path)
		}
		return 0, nil
	}
	v, err := units.Parse(text, kind)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", path, err)
	}
	if v < 0 {
		return 0, fmt.Errorf("%s: %s is below zero", path, text)
	}
	return v, nil
}

// jsonError turns a decoding error into one that names a line or a key.
func jsonError(data []byte, err error) error {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syn):
		line := 1 + bytes.Count(data[:syn.Offset], []byte("\n"))
		return fmt.Errorf("line %d: %v", line, syn)
	case errors.As(err, &typ):
		return fmt.Errorf("%s: wanted a %v, found a JSON %s", typ.Field, typ.Type, typ.Value)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return fmt.Errorf("unknown key %s", strings.TrimPrefix(err.Error(), "json: unknown field "))
	case errors.Is(err, io.EOF):
		return errors.New("the file is empty")
	case errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("the file ends before its JSON does")
	}
	return err
}

// Watered is the ground the machine's arc waters out to the end of the lateral.
func (f File) Watered() float64 { return f.Machine.Area() * f.Arc.Share() }
