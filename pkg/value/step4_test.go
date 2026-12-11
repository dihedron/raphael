package value

import (
	"math"
	"strings"
	"testing"
)

func TestPoints(t *testing.T) {
	var p Points
	if err := p.UnmarshalFlag(" 1,2  50%,3\t4,5 "); err != nil || len(p.P) != 3 || !p.P[1].X.Percent {
		t.Fatalf("%v %v", p, err)
	}
	if s, _ := p.MarshalFlag(); s != "1,2 50%,3 4,5" {
		t.Errorf("MarshalFlag %q", s)
	}
	for _, in := range []string{"1", "1,2 x", strings.Repeat("1,1 ", MaxPoints+1)} {
		if (&Points{}).UnmarshalFlag(in) == nil {
			t.Errorf("%.20q accepted", in)
		}
	}
}

func TestPair(t *testing.T) {
	for in, want := range map[string]Pair{"2": {2, 2}, "1.5,-3": {1.5, -3}} {
		var p Pair
		if err := p.UnmarshalFlag(in); err != nil || p != want {
			t.Errorf("%s: %v %v", in, p, err)
		}
	}
	if s, _ := (Pair{1, 2}).MarshalFlag(); s != "1,2" {
		t.Errorf("MarshalFlag %q", s)
	}
	for _, in := range []string{"", "x", "1,2,3", "1,NaN"} {
		if (&Pair{}).UnmarshalFlag(in) == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

func TestBorder(t *testing.T) {
	var b Border
	if err := b.UnmarshalFlag("10%"); err != nil {
		t.Fatal(err)
	}
	if t0, r, b0, l := b.Resolve(200, 100); t0 != 10 || r != 20 || b0 != 10 || l != 20 {
		t.Errorf("10%% of 200x100: %v %v %v %v", t0, r, b0, l)
	}
	if err := b.UnmarshalFlag("1,2,3,4"); err != nil {
		t.Fatal(err)
	}
	if s, _ := b.MarshalFlag(); s != "1,2,3,4" {
		t.Errorf("MarshalFlag %q", s)
	}
	for _, in := range []string{"1,2", "x", "-1"} {
		if (&Border{}).UnmarshalFlag(in) == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// end gives the last point of a path.
func end(segs []Segment) (float64, float64) {
	s := segs[len(segs)-1]
	switch s.Op {
	case 'C':
		return s.Args[4], s.Args[5]
	case 'Q':
		return s.Args[2], s.Args[3]
	}
	return s.Args[0], s.Args[1]
}

func TestPathData(t *testing.T) {
	for _, c := range []struct {
		d      string
		ops    string
		ex, ey float64
	}{
		{"M10 10 L20 20", "ML", 20, 20},
		{"M10,10 20,20 30,10", "MLL", 30, 10},
		{"m10 10 l5 5 h10 v-5", "MLLL", 25, 10},
		{"M0 0 H10 V10 Z", "MLLZ", 0, 0},
		{"M0 0C1 1 2 2 3 3S5 5 6 6", "MCC", 6, 6},
		{"M0 0Q5 5 10 0T20 0", "MQQ", 20, 0},
		{"M0,0q5,5,10,0t10,0", "MQQ", 20, 0},
		{"M-1.5e1.5L1e2,0", "ML", 100, 0},
		{"M0 0A10 10 0 0 1 20 0", "MCC", 20, 0},
		{"M0 0a10 10 0 1020 0", "MCC", 20, 0},
		{"M0 0A0 10 0 0 1 20 0", "ML", 20, 0},
	} {
		var p PathData
		if err := p.UnmarshalFlag(c.d); err != nil {
			t.Errorf("%s: %v", c.d, err)
			continue
		}
		ops := ""
		for _, s := range p.Segments {
			ops += string(s.Op)
		}
		if ops != c.ops {
			t.Errorf("%s: %s, want %s", c.d, ops, c.ops)
		}
		if x, y := end(p.Segments); c.ops[len(c.ops)-1] != 'Z' && (math.Abs(x-c.ex) > 1e-9 || math.Abs(y-c.ey) > 1e-9) {
			t.Errorf("%s: ends at %v,%v, want %v,%v", c.d, x, y, c.ex, c.ey)
		}
		if s, _ := p.MarshalFlag(); s != c.d {
			t.Errorf("MarshalFlag %q", s)
		}
	}
	// sweep 1 runs clockwise on the screen: from left to right over the top
	var p PathData
	_ = p.UnmarshalFlag("M0 0A10 10 0 0 1 20 0")
	if y := p.Segments[1].Args[5]; math.Abs(y+10) > 1e-9 {
		t.Errorf("the half circle's middle at y=%v, want -10", y)
	}
	for _, in := range []string{"", "L1 1", "M1", "M1 1 X", "M0 0A1 1 0 2 0 1 1", "M0 0 Z 1", "M1e999 0", strings.Repeat("M1 1", MaxPoints+1)} {
		if (&PathData{}).UnmarshalFlag(in) == nil {
			t.Errorf("%.20q accepted", in)
		}
	}
}

// FuzzPath checks that no path data crashes the parser or makes more
// segments than the limit (AC-11, T-2).
func FuzzPath(f *testing.F) {
	for _, s := range []string{"M10 10 L20 20", "m0 0a5 5 0 1 0 10 0z", "M0 0C1 1 2 2 3 3s1 1 2 2", "M0 0q1 1 2 2t3 3", "M1e3.5-2h1v1Z"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var p PathData
		if p.UnmarshalFlag(s) == nil && (len(p.Segments) == 0 || len(p.Segments) > MaxPoints) {
			t.Errorf("%q: %d segments", s, len(p.Segments))
		}
	})
}
