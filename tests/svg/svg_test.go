package svg_test

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/geom"
	"github.com/craftbyte-dev/pivotwright/svg"
)

// parses reports whether a drawing is well formed XML, and counts its elements.
func parses(t *testing.T, doc string) map[string]int {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	counts := map[string]int{}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return counts
		}
		if err != nil {
			t.Fatalf("not XML: %v\n%s", err, doc)
		}
		if se, ok := tok.(xml.StartElement); ok {
			counts[se.Name.Local]++
		}
	}
}

func TestDoc(t *testing.T) {
	d := svg.New(100, 50)
	d.Line(0, 0, 10.005, -0.001, svg.Style{Stroke: "black", Width: 1, Dash: "2 2"})
	d.Circle(5, 5, 2, svg.Style{Fill: "red"})
	d.Poly([]float64{0, 1, 2}, []float64{0, 1, 0}, false, svg.Style{Stroke: "blue"})
	d.Arc(50, 25, 10, 350, 20, svg.Style{Stroke: "green"})
	d.Arc(50, 25, 10, 0, 360, svg.Style{Stroke: "green"})
	d.Arc(50, 25, 10, 10, 250, svg.Style{Stroke: "green"})
	d.Text(1, 2, "start", "Tom & Jerry's <field>")
	out := d.String()
	counts := parses(t, out)
	if counts["line"] != 1 || counts["circle"] != 2 || counts["polyline"] != 1 || counts["path"] != 2 || counts["text"] != 1 {
		t.Errorf("%v", counts)
	}
	for _, want := range []string{`x2="10.01"`, `y2="0"`, `stroke-dasharray="2 2"`, "Tom &amp; Jerry&#39;s &lt;field&gt;", " 0 1 1 "} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}

func TestPlan(t *testing.T) {
	p := svg.Plan{
		Title:    "North quarter",
		Boundary: geom.Polygon{{X: 0, Y: 0}, {X: 800, Y: 0}, {X: 800, Y: 800}, {X: 0, Y: 800}},
		Pivot:    geom.Point{X: 400, Y: 400},
		Radius:   409,
		Towers:   []float64{55, 110, 165},
		Gun:      []svg.GunArc{{From: 20, To: 70, Reach: 432}, {From: 340, To: 15, Reach: 432}},
		Scale:    "200 m", ScaleLen: 200,
	}
	out := p.Draw()
	counts := parses(t, out)
	if counts["polygon"] != 2 || counts["path"] != 2 || counts["circle"] != 5 || counts["text"] != 3 {
		t.Errorf("%v", counts)
	}
	if !strings.Contains(out, "North quarter") || !strings.Contains(out, "200 m") {
		t.Error("labels")
	}
	bare := svg.Plan{Pivot: geom.Point{}, Radius: 100}.Draw()
	if c := parses(t, bare); c["text"] != 1 || c["polygon"] != 1 {
		t.Errorf("a bare plan %v", c)
	}
}

func TestChart(t *testing.T) {
	c := svg.Chart{
		Title: "End of the lateral", XLabel: "minutes", YLabel: "mm/h",
		Series: []svg.Series{
			{Name: "landing", Colour: "#2e6da4", X: []float64{0, 5, 10}, Y: []float64{0, 80, 0}, Fill: true},
			{Name: "the soil takes", Colour: "#a0522d", X: []float64{0, 5, 10}, Y: []float64{200, 40, 30}},
		},
	}
	out := c.Draw()
	counts := parses(t, out)
	if counts["polyline"] != 2 || counts["polygon"] != 1 {
		t.Errorf("%v", counts)
	}
	for _, want := range []string{"End of the lateral", "minutes", "the soil takes", ">200<", ">10<"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	empty := svg.Chart{Title: "nothing"}.Draw()
	parses(t, empty)
}
