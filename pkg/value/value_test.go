package value

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestLength(t *testing.T) {
	for _, c := range []struct {
		in   string
		ref  float64
		want float64
	}{
		{"120", 800, 120},
		{"12.5", 800, 12.5},
		{"-3", 800, -3},
		{"50%", 800, 400},
		{"12.5%", 400, 50},
	} {
		var l Length
		if err := l.UnmarshalFlag(c.in); err != nil {
			t.Errorf("%s: %v", c.in, err)
			continue
		}
		if got := l.Resolve(c.ref); !near(got, c.want) {
			t.Errorf("%s of %v: %v, want %v", c.in, c.ref, got, c.want)
		}
		if s, _ := l.MarshalFlag(); s != c.in {
			t.Errorf("%s: MarshalFlag %s", c.in, s)
		}
	}
	for _, in := range []string{"", "%", "x", "1px", "50%%", "NaN", "Inf"} {
		var l Length
		if l.UnmarshalFlag(in) == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

func TestPointAndSize(t *testing.T) {
	var p Point
	if err := p.UnmarshalFlag("25%,10"); err != nil {
		t.Fatal(err)
	}
	if x, y := p.Resolve(800, 400); !near(x, 200) || !near(y, 10) {
		t.Errorf("point %v,%v", x, y)
	}
	var s Size
	if err := s.UnmarshalFlag("100,50%"); err != nil {
		t.Fatal(err)
	}
	if w, h := s.Resolve(800, 400); !near(w, 100) || !near(h, 200) {
		t.Errorf("size %v,%v", w, h)
	}
	if !s.Percent() {
		t.Error("size with a percentage says it has none")
	}
	for _, in := range []string{"", "1", "1,2,3", "a,b", "1,"} {
		if (&Point{}).UnmarshalFlag(in) == nil {
			t.Errorf("point %q accepted", in)
		}
	}
	if str, _ := p.MarshalFlag(); str != "25%,10" {
		t.Errorf("MarshalFlag %s", str)
	}
}

func TestRadius(t *testing.T) {
	var r Radius
	if err := r.UnmarshalFlag("10%"); err != nil {
		t.Fatal(err)
	}
	// a single radius is of the shorter side, for both axes
	if x, y := r.Resolve(800, 400); !near(x, 40) || !near(y, 40) {
		t.Errorf("radius %v,%v", x, y)
	}
	if err := r.UnmarshalFlag("10%,5"); err != nil {
		t.Fatal(err)
	}
	if x, y := r.Resolve(800, 400); !near(x, 80) || !near(y, 5) {
		t.Errorf("radii %v,%v", x, y)
	}
	if (&Radius{}).UnmarshalFlag("1,2,3") == nil {
		t.Error("three radii accepted")
	}
}

func TestRange(t *testing.T) {
	var r Range
	if err := r.UnmarshalFlag("0,270"); err != nil || r.Start != 0 || r.End != 270 {
		t.Errorf("%v %v", r, err)
	}
	if (&Range{}).UnmarshalFlag("0") == nil {
		t.Error("one angle accepted")
	}
}

func TestColour(t *testing.T) {
	for _, c := range []struct {
		in         string
		r, g, b, a float64
	}{
		{"#808080", 128, 128, 128, 255},
		{"#F80", 255, 136, 0, 255},
		{"#F808", 255, 136, 0, 136},
		{"#FF880088", 255, 136, 0, 136},
	} {
		var col Colour
		if err := col.UnmarshalFlag(c.in); err != nil {
			t.Errorf("%s: %v", c.in, err)
			continue
		}
		got := []float64{col.R, col.G, col.B, col.A}
		for i, want := range []float64{c.r, c.g, c.b, c.a} {
			if !near(got[i], want/255) {
				t.Errorf("%s: channel %d is %v, want %v", c.in, i, got[i]*255, want)
			}
		}
	}
	for _, in := range []string{"", "FF0000", "#GG0000", "#12345", "#"} {
		if (&Colour{}).UnmarshalFlag(in) == nil {
			t.Errorf("%q accepted", in)
		}
	}
	var col Colour
	_ = col.UnmarshalFlag("#336699CC")
	if s, _ := col.MarshalFlag(); s != "#336699CC" {
		t.Errorf("MarshalFlag %s", s)
	}
}

func TestPaint(t *testing.T) {
	var p Paint
	if p.Set() {
		t.Error("zero paint is set")
	}
	if err := p.UnmarshalFlag("none"); err != nil || !p.Set() || !p.None() {
		t.Errorf("none: %v %v", p, err)
	}
	if err := p.UnmarshalFlag("#FF0000"); err != nil || p.None() || p.Kind != Solid {
		t.Errorf("colour: %v %v", p, err)
	}
	if err := p.UnmarshalFlag("linear 0%,0% 100%,0% #FF8800@0 #8800FF@100%"); err != nil {
		t.Fatal(err)
	}
	if p.Kind != Linear || len(p.Stops) != 2 || !near(p.Stops[1].Offset, 1) {
		t.Errorf("linear: %+v", p)
	}
	if err := p.UnmarshalFlag("radial 50%,50% 40% #FFF@0 #FFF0@1"); err != nil || p.Kind != Radial {
		t.Errorf("radial: %+v %v", p, err)
	}
	if err := p.UnmarshalFlag("conic 50%,50% 90 #F00@0 #00F@0.5 #F00@1"); err != nil || p.Kind != Conic || p.Angle != 90 {
		t.Errorf("conic: %+v %v", p, err)
	}
	for _, in := range []string{
		"", "red", "linear 0,0 1,1 #FFF@0", "linear 0,0 #FFF@0 #000@1",
		"radial 0,0 10 #FFF #000@1", "radial 0,0 10 #FFF@2 #000@1", "spiral 0,0 1 #FFF@0 #000@1",
	} {
		if (&Paint{}).UnmarshalFlag(in) == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

func TestDash(t *testing.T) {
	var d Dash
	if err := d.UnmarshalFlag("10,4,2,4"); err != nil || len(d.Lengths) != 4 || d.Lengths[2].V != 2 {
		t.Errorf("%v %v", d, err)
	}
	for _, in := range []string{"", "1,x", "-1,2", "0,0"} {
		if (&Dash{}).UnmarshalFlag(in) == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	for _, c := range []struct {
		v  interface{ MarshalFlag() (string, error) }
		in string
	}{
		{&Size{}, "100,50%"},
		{&Radius{}, "10%"},
		{&Radius{}, "3,4"},
		{&Range{}, "0,270"},
		{&Paint{}, "linear 0,0 1,1 #FFF@0 #000@1"},
		{&Dash{}, "10,4"},
	} {
		u := c.v.(interface{ UnmarshalFlag(string) error })
		if err := u.UnmarshalFlag(c.in); err != nil {
			t.Fatal(err)
		}
		if s, _ := c.v.MarshalFlag(); s != c.in {
			t.Errorf("%T %q: %q", c.v, c.in, s)
		}
	}
	if (&Range{}).UnmarshalFlag("1%,2") == nil {
		t.Error("a percentage angle was accepted")
	}
}

func TestBrush(t *testing.T) {
	for _, s := range []string{"#F00", "linear 0,0 10,0 #F00@0 #00F@1", "radial 5,5 50% #F00@0 #00F@1", "conic 5,5 0 #F00@0 #00F@1"} {
		var p Paint
		if err := p.UnmarshalFlag(s); err != nil {
			t.Fatal(err)
		}
		if p.Brush(10, 10, 0.5) == nil {
			t.Errorf("%s: no brush", s)
		}
	}
	if (Paint{Kind: NoPaint}).Brush(10, 10, 1) != nil || (Paint{}).Brush(10, 10, 1) != nil {
		t.Error("none or unset gives a brush")
	}
}
