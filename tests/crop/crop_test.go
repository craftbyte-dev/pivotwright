package crop_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/crop"
)

func TestTable(t *testing.T) {
	names := crop.Names()
	if len(names) != 10 || names[0] != "cotton" {
		t.Errorf("%v", names)
	}
	for _, n := range names {
		c := crop.Crops[n]
		if err := c.Validate(); err != nil || c.Name != n {
			t.Errorf("%s: %v", n, err)
		}
	}
	c, err := crop.Find(" Sugar  Beet")
	if err != nil || c.Season() != 180 {
		t.Errorf("%+v %v", c, err)
	}
	if _, err := crop.Find("hops"); err == nil || !strings.Contains(err.Error(), "cotton, dry bean") {
		t.Errorf("%v", err)
	}
}

func TestCurve(t *testing.T) {
	m := crop.Crops["maize"]
	if m.Kc(-1) != 0 || m.Kc(0) != 0.30 || m.Kc(29) != 0.30 {
		t.Error("initial stage")
	}
	// half way through development: day 49.5 of the 30 to 70 climb
	if k := m.Kc(49); math.Abs(k-(0.30+0.4875*0.90)) > 1e-12 {
		t.Errorf("development %v", k)
	}
	if m.Kc(70) != 1.20 || m.Kc(119) != 1.20 {
		t.Error("mid season")
	}
	if k := m.Kc(149); math.Abs(k-(1.20+(29.5/30)*(0.35-1.20))) > 1e-12 {
		t.Errorf("end of the late season %v", k)
	}
	if m.Kc(150) != 0 || m.Stage(150) != "harvested" || m.Stage(-3) != "not planted" || m.Stage(75) != "mid season" {
		t.Error("after harvest")
	}
	for d := 1; d < m.Season(); d++ {
		if m.Root(d) < m.Root(d-1) {
			t.Fatal("roots shrank")
		}
	}
	if m.Root(0) != 0.15 || m.Root(70) != 1.2 || math.Abs(m.Root(35)-(0.15+1.05/2)) > 1e-12 {
		t.Errorf("roots %v %v %v", m.Root(0), m.Root(35), m.Root(70))
	}
}

func TestDepletionAndClimate(t *testing.T) {
	m := crop.Crops["maize"]
	if p := m.Depletion(8); math.Abs(p-0.43) > 1e-12 {
		t.Errorf("p at 8 mm %v", p)
	}
	if m.Depletion(-20) != 0.8 || crop.Crops["potato"].Depletion(15) != 0.1 {
		t.Error("p bounds")
	}
	// windy and dry: maize mid season rises; 3 m/s and 30 percent: (0.04 + 0.06)(2/3)^0.3
	a := m.Adjusted(3, 30)
	if want := 1.20 + 0.10*math.Pow(2.0/3, 0.3); math.Abs(a.Mid-want) > 1e-12 {
		t.Errorf("mid %v want %v", a.Mid, want)
	}
	if a.End != m.End {
		t.Error("a low end coefficient was adjusted")
	}
	s := crop.Crops["soybean"].Adjusted(3, 30)
	if s.End == crop.Crops["soybean"].End {
		t.Error("soybean's end coefficient was not adjusted")
	}
	same := m.Adjusted(2, 45)
	if same.Mid != m.Mid {
		t.Error("the table's own climate changed it")
	}
}

func TestValidate(t *testing.T) {
	cases := map[string]func(*crop.Crop){
		"crop coefficient": func(c *crop.Crop) { c.Mid = 2 },
		"stage 3 lasts 0":  func(c *crop.Crop) { c.Stages[2] = 0 },
		"roots from":       func(c *crop.Crop) { c.RootMax = 0.1 },
		"depletion":        func(c *crop.Crop) { c.P = 1 },
	}
	for want, change := range cases {
		c := crop.Crops["wheat"]
		change(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
