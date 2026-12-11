package base

import (
	"math"
	"testing"
)

func TestColour(t *testing.T) {
	for _, c := range []struct {
		in         string
		r, g, b, a float64
	}{
		{"#808080", 128, 128, 128, 255},
		{"#F80", 255, 136, 0, 255},
		{"#FF8800", 255, 136, 0, 255},
		{"#F808", 255, 136, 0, 136},
		{"#FF880088", 255, 136, 0, 136},
		{"#00000000", 0, 0, 0, 0},
	} {
		var col Colour
		if err := col.UnmarshalFlag(c.in); err != nil {
			t.Errorf("%s: %v", c.in, err)
			continue
		}
		got := []float64{col.R, col.G, col.B, col.A}
		for i, want := range []float64{c.r, c.g, c.b, c.a} {
			if math.Abs(got[i]-want/255) > 1e-9 {
				t.Errorf("%s: channel %d is %v, want %v", c.in, i, got[i]*255, want)
			}
		}
	}
	for _, in := range []string{"", "FF0000", "#GG0000", "#12345", "#"} {
		var col Colour
		if err := col.UnmarshalFlag(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
	var col Colour
	_ = col.UnmarshalFlag("#336699CC")
	if s, _ := col.MarshalFlag(); s != "#336699CC" {
		t.Errorf("MarshalFlag gives %s", s)
	}
}

func TestSizePointRectangle(t *testing.T) {
	var s Size
	if err := s.UnmarshalFlag("4,5"); err != nil || s != (Size{4, 5}) {
		t.Errorf("size %v %v", s, err)
	}
	var p Point
	if err := p.UnmarshalFlag("1.5,-2"); err != nil || p != (Point{1.5, -2}) {
		t.Errorf("point %v %v", p, err)
	}
	var r Rectangle
	if err := r.UnmarshalFlag("1,2,3,4"); err != nil || r != (Rectangle{Size{1, 2}, Size{3, 4}}) {
		t.Errorf("rectangle %v %v", r, err)
	}
	for _, in := range []string{"", "1", "1,2,3", "a,b"} {
		if (&Size{}).UnmarshalFlag(in) == nil || (&Point{}).UnmarshalFlag(in) == nil {
			t.Errorf("size or point %q accepted", in)
		}
	}
	for _, in := range []string{"1,2,3", "1,2,3,x", "1,2,3,4,5"} {
		if (&Rectangle{}).UnmarshalFlag(in) == nil {
			t.Errorf("rectangle %q accepted", in)
		}
	}
}
