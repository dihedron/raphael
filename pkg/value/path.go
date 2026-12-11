package value

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// Segment is one command of a path, in absolute coordinates: 'M' and 'L'
// (x, y), 'Q' (control, x, y), 'C' (two controls, x, y) or 'Z'.
type Segment struct {
	Op   byte
	Args [6]float64
}

// PathData is SVG path data (the "d" attribute of SVG 1.1): M L H V C S Q T A
// Z, absolute and relative. It is kept as M, L, Q, C and Z in absolute
// coordinates; arcs become cubic curves.
type PathData struct {
	Segments []Segment
	text     string
}

// MarshalFlag gives the path data as written.
func (p PathData) MarshalFlag() (string, error) { return p.text, nil }

// UnmarshalFlag parses path data.
func (p *PathData) UnmarshalFlag(s string) error {
	segs, err := parsePath(s)
	if err != nil {
		return fmt.Errorf("invalid path data: %w", err)
	}
	*p = PathData{Segments: segs, text: s}
	return nil
}

// args is the number of arguments of each command.
var args = map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'S': 4, 'Q': 4, 'T': 2, 'A': 7, 'Z': 0}

type pathLexer struct {
	s string
	i int
}

func (l *pathLexer) skip() {
	for l.i < len(l.s) && (l.s[l.i] == ' ' || l.s[l.i] == ',' || l.s[l.i] == '\t' || l.s[l.i] == '\n' || l.s[l.i] == '\r') {
		l.i++
	}
}

// number reads a number; flag reads an arc flag, a single 0 or 1 that needs
// no separator after it.
func (l *pathLexer) number(flag bool) (float64, error) {
	l.skip()
	if flag {
		if l.i < len(l.s) && (l.s[l.i] == '0' || l.s[l.i] == '1') {
			l.i++
			return float64(l.s[l.i-1] - '0'), nil
		}
		return 0, fmt.Errorf("an arc flag (0 or 1) at %d", l.i)
	}
	start := l.i
	if l.i < len(l.s) && (l.s[l.i] == '+' || l.s[l.i] == '-') {
		l.i++
	}
	digits, dot := 0, false
	for l.i < len(l.s) {
		c := l.s[l.i]
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c == '.' && !dot:
			dot = true
		default:
			goto exp
		}
		l.i++
	}
exp:
	if digits == 0 {
		return 0, fmt.Errorf("a number at %d", start)
	}
	if l.i < len(l.s) && (l.s[l.i] == 'e' || l.s[l.i] == 'E') {
		j := l.i + 1
		if j < len(l.s) && (l.s[j] == '+' || l.s[j] == '-') {
			j++
		}
		k := j
		for k < len(l.s) && l.s[k] >= '0' && l.s[k] <= '9' {
			k++
		}
		if k > j {
			l.i = k
		}
	}
	v, err := strconv.ParseFloat(l.s[start:l.i], 64)
	if err != nil || math.IsInf(v, 0) {
		return 0, fmt.Errorf("a number at %d", start)
	}
	return v, nil
}

// more tells whether a number follows, for implicit repetition.
func (l *pathLexer) more() bool {
	l.skip()
	if l.i >= len(l.s) {
		return false
	}
	c := l.s[l.i]
	return c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9')
}

func parsePath(s string) ([]Segment, error) {
	l := &pathLexer{s: s}
	var out []Segment
	var cx, cy, sx, sy float64 // the current point, the start of the subpath
	var lastCtrl [2]float64    // the last control point, for S and T
	var prev byte
	add := func(seg Segment) error {
		if len(out) >= MaxPoints {
			return fmt.Errorf("more than %d segments", MaxPoints)
		}
		out = append(out, seg)
		return nil
	}
	for {
		l.skip()
		if l.i >= len(l.s) {
			break
		}
		cmd := l.s[l.i]
		upper := cmd &^ 0x20
		n, ok := args[upper]
		if !ok {
			return nil, fmt.Errorf("unknown command %q at %d", cmd, l.i)
		}
		if len(out) == 0 && upper != 'M' {
			return nil, errors.New("path data starts with M")
		}
		l.i++
		rel := cmd != upper
		for first := true; first || (n > 0 && l.more()); first = false {
			var a [7]float64
			for k := range n {
				v, err := l.number(upper == 'A' && (k == 3 || k == 4))
				if err != nil {
					return nil, err
				}
				a[k] = v
			}
			op := upper
			if op == 'M' && !first {
				op = 'L' // pairs after a moveto are linetos
			}
			ox, oy := 0.0, 0.0
			if rel {
				ox, oy = cx, cy
			}
			var seg Segment
			switch op {
			case 'M':
				cx, cy = a[0]+ox, a[1]+oy
				sx, sy = cx, cy
				seg = Segment{Op: 'M', Args: [6]float64{cx, cy}}
			case 'L':
				cx, cy = a[0]+ox, a[1]+oy
				seg = Segment{Op: 'L', Args: [6]float64{cx, cy}}
			case 'H':
				cx = a[0] + ox
				seg = Segment{Op: 'L', Args: [6]float64{cx, cy}}
			case 'V':
				cy = a[0] + oy
				seg = Segment{Op: 'L', Args: [6]float64{cx, cy}}
			case 'C', 'S':
				var c1x, c1y float64
				k := 0
				if op == 'C' {
					c1x, c1y, k = a[0]+ox, a[1]+oy, 2
				} else {
					c1x, c1y = cx, cy
					if prev == 'C' || prev == 'S' {
						c1x, c1y = 2*cx-lastCtrl[0], 2*cy-lastCtrl[1]
					}
				}
				c2x, c2y := a[k]+ox, a[k+1]+oy
				cx, cy = a[k+2]+ox, a[k+3]+oy
				lastCtrl = [2]float64{c2x, c2y}
				seg = Segment{Op: 'C', Args: [6]float64{c1x, c1y, c2x, c2y, cx, cy}}
			case 'Q', 'T':
				var qx, qy float64
				k := 0
				if op == 'Q' {
					qx, qy, k = a[0]+ox, a[1]+oy, 2
				} else {
					qx, qy = cx, cy
					if prev == 'Q' || prev == 'T' {
						qx, qy = 2*cx-lastCtrl[0], 2*cy-lastCtrl[1]
					}
				}
				cx, cy = a[k]+ox, a[k+1]+oy
				lastCtrl = [2]float64{qx, qy}
				seg = Segment{Op: 'Q', Args: [6]float64{qx, qy, cx, cy}}
			case 'A':
				x, y := a[5]+ox, a[6]+oy
				for _, c := range arcToCubics(cx, cy, a[0], a[1], a[2], a[3] != 0, a[4] != 0, x, y) {
					if err := add(c); err != nil {
						return nil, err
					}
				}
				cx, cy = x, y
				prev = 'A'
				continue
			case 'Z':
				cx, cy = sx, sy
				seg = Segment{Op: 'Z'}
			}
			if err := add(seg); err != nil {
				return nil, err
			}
			prev = op
		}
	}
	if len(out) == 0 {
		return nil, errors.New("empty")
	}
	return out, nil
}

// arcToCubics turns an SVG arc from x0,y0 to x,y into cubic curves (SVG 1.1,
// appendix F.6), at most a quarter turn each.
func arcToCubics(x0, y0, rx, ry, phiDeg float64, large, sweep bool, x, y float64) []Segment {
	if x0 == x && y0 == y {
		return nil
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	if rx == 0 || ry == 0 {
		return []Segment{{Op: 'L', Args: [6]float64{x, y}}}
	}
	phi := phiDeg * math.Pi / 180
	cos, sin := math.Cos(phi), math.Sin(phi)
	dx, dy := (x0-x)/2, (y0-y)/2
	x1p, y1p := cos*dx+sin*dy, -sin*dx+cos*dy
	if l := x1p*x1p/(rx*rx) + y1p*y1p/(ry*ry); l > 1 {
		rx, ry = rx*math.Sqrt(l), ry*math.Sqrt(l)
	}
	num := rx*rx*ry*ry - rx*rx*y1p*y1p - ry*ry*x1p*x1p
	den := rx*rx*y1p*y1p + ry*ry*x1p*x1p
	co := math.Sqrt(math.Max(0, num/den))
	if large == sweep {
		co = -co
	}
	cxp, cyp := co*rx*y1p/ry, -co*ry*x1p/rx
	cx, cy := cos*cxp-sin*cyp+(x0+x)/2, sin*cxp+cos*cyp+(y0+y)/2
	angle := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	t1 := angle(1, 0, (x1p-cxp)/rx, (y1p-cyp)/ry)
	dt := angle((x1p-cxp)/rx, (y1p-cyp)/ry, (-x1p-cxp)/rx, (-y1p-cyp)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 2)))
	step := dt / float64(n)
	k := 4.0 / 3 * math.Tan(step/4)
	pt := func(t float64) (float64, float64) {
		ex, ey := rx*math.Cos(t), ry*math.Sin(t)
		return cos*ex - sin*ey + cx, sin*ex + cos*ey + cy
	}
	deriv := func(t float64) (float64, float64) {
		ex, ey := -rx*math.Sin(t), ry*math.Cos(t)
		return cos*ex - sin*ey, sin*ex + cos*ey
	}
	out := make([]Segment, 0, n)
	for i := range n {
		a, b := t1+float64(i)*step, t1+float64(i+1)*step
		ax, ay := pt(a)
		bx, by := pt(b)
		dax, day := deriv(a)
		dbx, dby := deriv(b)
		if i == n-1 {
			bx, by = x, y
		}
		out = append(out, Segment{Op: 'C', Args: [6]float64{ax + k*dax, ay + k*day, bx - k*dbx, by - k*dby, bx, by}})
	}
	return out
}
