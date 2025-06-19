package hydraulics_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/machine"
	"github.com/craftbyte-dev/pivotwright/units"
)

func uniform(pipe float64) machine.Machine {
	m := machine.Machine{}
	for i := 0; i < 7; i++ {
		m.Spans = append(m.Spans, machine.Span{Length: 54.864, Pipe: pipe, Spacing: 2.9})
	}
	return m
}

// flowsFor shares a system flow so every outlet waters its ring to the same depth.
func flowsFor(outs []machine.Outlet, total, area float64) []float64 {
	q := make([]float64, len(outs))
	for i, o := range outs {
		q[i] = total * o.Area() / area
	}
	return q
}

func TestHazenWilliams(t *testing.T) {
	hw := hydraulics.HazenWilliams{C: 130}
	// 50 L/s through 150 mm pipe loses about 5.2 m of head per 100 m
	g := hw.Gradient(0.05, 0.15) * 100
	if g < 5.0 || g > 5.4 {
		t.Errorf("gradient %v m per 100 m", g)
	}
	if hw.Gradient(0, 0.15) != 0 || !strings.Contains(hw.Name(), "130") {
		t.Error("no flow loses head, or the name is wrong")
	}
	// doubling the flow multiplies the loss by 2^1.852
	if r := hw.Gradient(0.1, 0.15) / hw.Gradient(0.05, 0.15); math.Abs(r-math.Pow(2, 1.852)) > 1e-9 {
		t.Errorf("ratio %v", r)
	}
	if d := hydraulics.PipeLoss(hw, 0.05, 0.15, 200); math.Abs(d-2*g) > 1e-9 {
		t.Errorf("pipe loss %v", d)
	}
}

// A pivot lateral sharing its flow by ring area loses about 8/15 of what the whole flow
// would lose over the same length of pipe.
func TestLossIsAboutEightFifteenths(t *testing.T) {
	m := uniform(0.1617)
	outs := m.Outlets()
	q := flowsFor(outs, 0.05, m.Area())
	hw := hydraulics.HazenWilliams{C: 130}
	points, err := hydraulics.Lateral(m, outs, q, 400000, hydraulics.Conditions{Friction: hw})
	if err != nil {
		t.Fatal(err)
	}
	full := hydraulics.PipeLoss(hw, 0.05, 0.1617, m.Length())
	last := points[len(points)-1]
	if f := last.Loss / full; f < 0.52 || f > 0.56 {
		t.Errorf("factor %v of the whole flow's loss", f)
	}
	if math.Abs(points[0].Flow-0.05) > 1e-12 {
		t.Errorf("the pipe carries %v at the first outlet", points[0].Flow)
	}
	for i := 1; i < len(points); i++ {
		if points[i].Pressure > points[i-1].Pressure || points[i].Flow >= points[i-1].Flow {
			t.Fatalf("pressure or flow rose at outlet %d", i+1)
		}
	}
	if units.In(last.Pressure, units.Pressure, "kPa") > 400 {
		t.Error("no pressure was lost")
	}
}

func TestInletForGivesTheEndPressure(t *testing.T) {
	m := uniform(0.1617)
	m.Spans[5].Pipe, m.Spans[6].Pipe = 0.1365, 0.1365
	m.Overhang = machine.Span{Length: 20, Pipe: 0.1, Spacing: 2.9}
	outs := m.Outlets()
	q := flowsFor(outs, 0.045, m.Area())
	hw := hydraulics.HazenWilliams{C: 130}
	end := 140000.0
	c := hydraulics.Conditions{Friction: hw, EndFlow: 0.004}
	inlet, err := hydraulics.InletFor(m, outs, q, end, c)
	if err != nil {
		t.Fatal(err)
	}
	points, _ := hydraulics.Lateral(m, outs, q, inlet, c)
	if got := points[len(points)-1].Pressure; math.Abs(got-end) > 1e-6 {
		t.Errorf("end pressure %v", got)
	}
	// the end gun's flow still runs through the last outlet
	if f := points[len(points)-1].Flow; math.Abs(f-(0.004+q[len(q)-1])) > 1e-12 {
		t.Errorf("flow at the last outlet %v", f)
	}
	// the smaller pipe on the outer spans loses more per metre than the same flow would
	// in the big pipe
	small := uniform(0.1617)
	small.Overhang = m.Overhang
	again, _ := hydraulics.InletFor(small, outs, q, end, c)
	if again >= inlet {
		t.Errorf("big pipe needs %v, smaller %v", again, inlet)
	}
}

func TestLateralRefuses(t *testing.T) {
	m := uniform(0.15)
	outs := m.Outlets()
	c := hydraulics.Conditions{Friction: hydraulics.HazenWilliams{C: 130}}
	if _, err := hydraulics.Lateral(m, outs, []float64{1}, 0, c); err == nil {
		t.Error("a short flow list was taken")
	}
	q := make([]float64, len(outs))
	q[3] = -1
	if _, err := hydraulics.Lateral(m, outs, q, 0, c); err == nil {
		t.Error("a negative flow was taken")
	}
	if _, err := hydraulics.InletFor(m, outs, q, 0, c); err == nil {
		t.Error("InletFor took a negative flow")
	}
	if p, err := hydraulics.InletFor(m, nil, nil, 1000, c); err != nil || p != 1000 {
		t.Errorf("no outlets: %v %v", p, err)
	}
	if _, err := hydraulics.Lateral(m, nil, nil, 0, hydraulics.Conditions{}); err == nil {
		t.Error("a lateral was worked out with no friction formula")
	}
}

// Each tower's joint costs k v^2 / 2g at the flow it carries.
func TestJointLosses(t *testing.T) {
	m := uniform(0.1617)
	outs := m.Outlets()
	q := flowsFor(outs, 0.05, m.Area())
	hw := hydraulics.HazenWilliams{C: 130}
	plain, _ := hydraulics.Lateral(m, outs, q, 400000, hydraulics.Conditions{Friction: hw})
	joints, _ := hydraulics.Lateral(m, outs, q, 400000, hydraulics.Conditions{Friction: hw, Joint: 0.5})
	// work the joints out by hand from the flow left at each tower
	want := 0.0
	for _, tr := range m.Towers()[:6] {
		left := 0.05 * (1 - tr*tr/(m.Length()*m.Length()))
		v := left / (math.Pi * 0.1617 * 0.1617 / 4)
		want += 0.5 * v * v / (2 * 9.80665)
	}
	last := len(outs) - 1
	got := joints[last].Loss - plain[last].Loss
	// the flow at a tower is the flow past the last outlet before it, a little more
	// than the even share leaves
	if math.Abs(got-want)/want > 0.05 {
		t.Errorf("joints cost %v m, by hand %v m", got, want)
	}
	if joints[0].Loss != plain[0].Loss {
		t.Error("a joint before the first tower")
	}
}
