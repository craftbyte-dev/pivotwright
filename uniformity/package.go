package uniformity

import (
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/pattern"
)

// Sources are a package's working sprinklers, the plugged outlets left out.
func Sources(p design.Package) []Source {
	var out []Source
	for _, sp := range p.Sprinklers {
		if !sp.Plugged {
			out = append(out, Source{Radius: sp.Radius, Flow: sp.Flow})
		}
	}
	return out
}

// Line is a line of cans laid under a package to predict its catch.
type Line struct {
	From float64 // first can; a tenth of the lateral when 0
	Step float64 // between cans; a metre when 0
	Turn float64 // seconds a turn takes; a day when 0, which leaves the scores alone
}

// Package predicts the catch a package gives from the first can out to its last outlet,
// and scores it.
func Package(p design.Package, length float64, d pattern.Device, l Line) ([]Can, Result, error) {
	if l.From == 0 {
		l.From = length / 10
	}
	if l.Step == 0 {
		l.Step = 1
	}
	if l.Turn == 0 {
		l.Turn = 86400
	}
	end := p.Sprinklers[len(p.Sprinklers)-1].Radius
	cans, err := Predict(Sources(p), d.Shape, d.Throw, l.Turn, l.From, end, l.Step)
	if err != nil {
		return nil, Result{}, err
	}
	res, err := Score(cans, 0)
	return cans, res, err
}
