package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/pivotwright/nozzle"
)

type rawCatalog struct {
	Name string  `json:"name"`
	Cd   float64 `json:"cd"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	Step float64 `json:"step"`
}

// catalog reads the nozzle catalog: the name of a known one, or a run of sizes given as
// {"name", "cd", "min", "max", "step"} in 128ths of an inch.
func catalog(raw json.RawMessage) (nozzle.Catalog, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nozzle.Plain, nil
	}
	var name string
	if err := json.Unmarshal(raw, &name); err == nil {
		switch strings.ToLower(name) {
		case "", "plain":
			return nozzle.Plain, nil
		}
		return nozzle.Catalog{}, fmt.Errorf("catalog: no nozzle catalog %q (plain, or give the sizes)", name)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var r rawCatalog
	if err := dec.Decode(&r); err != nil {
		return nozzle.Catalog{}, fmt.Errorf("catalog: a name or {\"name\", \"cd\", \"min\", \"max\", \"step\"}: %v", err)
	}
	c := nozzle.Catalog{Name: r.Name, Cd: r.Cd, Min: r.Min, Max: r.Max, Step: r.Step}
	if c.Name == "" {
		c.Name = "own"
	}
	if c.Cd == 0 {
		c.Cd = nozzle.Plain.Cd
	}
	if c.Step == 0 {
		c.Step = 1
	}
	switch {
	case !(c.Cd > 0.5 && c.Cd <= 1):
		return c, fmt.Errorf("catalog.cd: %g is not a discharge coefficient", c.Cd)
	case !(c.Min > 0) || !(c.Max > c.Min) || c.Max > 128:
		return c, fmt.Errorf("catalog: sizes from #%g to #%g", c.Min, c.Max)
	case !(c.Step == 0.25 || c.Step == 0.5 || c.Step == 1 || c.Step == 2):
		return c, fmt.Errorf("catalog.step: %g; use 0.25, 0.5, 1 or 2", c.Step)
	}
	return c, nil
}
