// Package value holds the types of the parameters of raphael's operations.
// Each one parses itself from a command line flag (go-flags' Unmarshaler), so
// the Drawfile and the command line read values with the same code.
package value

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/gogpu/gg"
)

// Length is a number of pixels, or a percentage of a reference (the canvas
// width, height or shorter side, depending on where it is used).
type Length struct {
	V       float64
	Percent bool
}

// UnmarshalFlag parses "120", "12.5" or "50%".
func (l *Length) UnmarshalFlag(s string) error {
	s = strings.TrimSpace(s)
	pct := strings.HasSuffix(s, "%")
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("invalid length %q: a number, or a percentage like 50%%", s)
	}
	*l = Length{V: v, Percent: pct}
	return nil
}

// MarshalFlag gives the length as written.
func (l Length) MarshalFlag() (string, error) {
	s := strconv.FormatFloat(l.V, 'f', -1, 64)
	if l.Percent {
		s += "%"
	}
	return s, nil
}

// Resolve gives the length in pixels; ref is what a percentage is of.
func (l Length) Resolve(ref float64) float64 {
	if l.Percent {
		return l.V * ref / 100
	}
	return l.V
}

// pair parses "a,b" into two lengths.
func pair(s string) (a, b Length, err error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return a, b, fmt.Errorf("invalid pair %q: two values separated by a comma", s)
	}
	if err = a.UnmarshalFlag(parts[0]); err == nil {
		err = b.UnmarshalFlag(parts[1])
	}
	return a, b, err
}

func marshalPair(a, b Length) (string, error) {
	x, _ := a.MarshalFlag()
	y, _ := b.MarshalFlag()
	return x + "," + y, nil
}

// Point is x,y from the top-left corner; percentages are of the canvas width
// and height.
type Point struct{ X, Y Length }

// UnmarshalFlag parses "x,y".
func (p *Point) UnmarshalFlag(s string) (err error) { p.X, p.Y, err = pair(s); return err }

// MarshalFlag gives "x,y".
func (p Point) MarshalFlag() (string, error) { return marshalPair(p.X, p.Y) }

// Resolve gives the point in pixels on a canvas of w by h.
func (p Point) Resolve(w, h int) (x, y float64) {
	return p.X.Resolve(float64(w)), p.Y.Resolve(float64(h))
}

// Size is width,height; percentages are of the canvas width and height.
type Size struct{ W, H Length }

// UnmarshalFlag parses "width,height".
func (s *Size) UnmarshalFlag(v string) (err error) { s.W, s.H, err = pair(v); return err }

// MarshalFlag gives "width,height".
func (s Size) MarshalFlag() (string, error) { return marshalPair(s.W, s.H) }

// Resolve gives the size in pixels on a canvas of w by h.
func (s Size) Resolve(w, h int) (float64, float64) {
	return s.W.Resolve(float64(w)), s.H.Resolve(float64(h))
}

// Percent says whether a side is a percentage (which needs a canvas).
func (s Size) Percent() bool { return s.W.Percent || s.H.Percent }

// Radius is one length (both axes; a percentage of the shorter side) or
// rx,ry (percentages of the width and the height).
type Radius struct {
	X, Y Length
	Pair bool
}

// UnmarshalFlag parses "r" or "rx,ry".
func (r *Radius) UnmarshalFlag(s string) error {
	if !strings.Contains(s, ",") {
		*r = Radius{}
		err := r.X.UnmarshalFlag(s)
		r.Y = r.X
		return err
	}
	x, y, err := pair(s)
	*r = Radius{X: x, Y: y, Pair: true}
	return err
}

// MarshalFlag gives the radius as written.
func (r Radius) MarshalFlag() (string, error) {
	if r.Pair {
		return marshalPair(r.X, r.Y)
	}
	return r.X.MarshalFlag()
}

// Resolve gives the radii in pixels on a canvas of w by h.
func (r Radius) Resolve(w, h int) (rx, ry float64) {
	if r.Pair {
		return r.X.Resolve(float64(w)), r.Y.Resolve(float64(h))
	}
	v := r.X.Resolve(float64(min(w, h)))
	return v, v
}

// Range is start,end in degrees, clockwise.
type Range struct{ Start, End float64 }

// UnmarshalFlag parses "start,end".
func (r *Range) UnmarshalFlag(s string) error {
	a, b, err := pair(s)
	if err == nil && (a.Percent || b.Percent) {
		err = fmt.Errorf("invalid range %q: angles in degrees", s)
	}
	r.Start, r.End = a.V, b.V
	return err
}

// MarshalFlag gives "start,end".
func (r Range) MarshalFlag() (string, error) {
	return fmt.Sprintf("%g,%g", r.Start, r.End), nil
}

// Colour is #RGB, #RGBA, #RRGGBB or #RRGGBBAA, with channels from 0 to 1.
type Colour gg.RGBA

// UnmarshalFlag parses a colour.
func (c *Colour) UnmarshalFlag(s string) error {
	if len(s) == 0 || s[0] != '#' {
		return fmt.Errorf("invalid colour %q: it must start with #", s)
	}
	parsed, err := gg.ParseHex(s)
	if err != nil {
		return fmt.Errorf("invalid colour %q: %w", s, err)
	}
	*c = Colour(parsed)
	return nil
}

// NRGBA gives the colour in 8 bits, straight alpha.
func (c Colour) NRGBA() color.NRGBA {
	b := func(v float64) uint8 { return uint8(math.Round(v * 255)) }
	return color.NRGBA{b(c.R), b(c.G), b(c.B), b(c.A)}
}

// MarshalFlag gives #RRGGBBAA.
func (c Colour) MarshalFlag() (string, error) {
	b := func(v float64) int { return int(math.Round(v * 255)) }
	return fmt.Sprintf("#%02X%02X%02X%02X", b(c.R), b(c.G), b(c.B), b(c.A)), nil
}

// Dash is a dash pattern: lengths, alternately drawn and skipped. It is a
// struct, not a slice, because go-flags reads a slice as a repeated option.
type Dash struct{ Lengths []Length }

// UnmarshalFlag parses "10,4" or "10,4,2,4".
func (d *Dash) UnmarshalFlag(s string) error {
	var out []Length
	total := 0.0
	for _, part := range strings.Split(s, ",") {
		var l Length
		if err := l.UnmarshalFlag(part); err != nil {
			return err
		}
		if l.V < 0 {
			return fmt.Errorf("invalid dash %q: negative length", s)
		}
		total += l.V
		out = append(out, l)
	}
	if total == 0 {
		return errors.New("invalid dash: all lengths are zero")
	}
	d.Lengths = out
	return nil
}

// MarshalFlag gives the lengths separated by commas.
func (d Dash) MarshalFlag() (string, error) {
	parts := make([]string, len(d.Lengths))
	for i, l := range d.Lengths {
		parts[i], _ = l.MarshalFlag()
	}
	return strings.Join(parts, ","), nil
}

// MaxPoints bounds a list of points, and the commands of a path (T-2).
const MaxPoints = 10_000

// Points is a list of points, "x,y x,y ...". It is a struct, not a slice,
// because go-flags reads a slice as a repeated option.
type Points struct{ P []Point }

// UnmarshalFlag parses points separated by spaces.
func (p *Points) UnmarshalFlag(s string) error {
	fields := strings.Fields(s)
	if len(fields) > MaxPoints {
		return fmt.Errorf("more than %d points", MaxPoints)
	}
	out := make([]Point, len(fields))
	for i, f := range fields {
		if err := out[i].UnmarshalFlag(f); err != nil {
			return err
		}
	}
	p.P = out
	return nil
}

// MarshalFlag gives the points separated by spaces.
func (p Points) MarshalFlag() (string, error) {
	parts := make([]string, len(p.P))
	for i, pt := range p.P {
		parts[i], _ = pt.MarshalFlag()
	}
	return strings.Join(parts, " "), nil
}

// Pair is one number for both axes, or "x,y".
type Pair struct{ X, Y float64 }

// UnmarshalFlag parses "n" or "x,y".
func (p *Pair) UnmarshalFlag(s string) error {
	parts := strings.Split(s, ",")
	if len(parts) > 2 {
		return fmt.Errorf("invalid pair %q: one number, or two separated by a comma", s)
	}
	var v [2]float64
	for i, part := range parts {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("invalid pair %q: one number, or two separated by a comma", s)
		}
		v[i] = n
	}
	if len(parts) == 1 {
		v[1] = v[0]
	}
	p.X, p.Y = v[0], v[1]
	return nil
}

// MarshalFlag gives "x,y".
func (p Pair) MarshalFlag() (string, error) { return fmt.Sprintf("%g,%g", p.X, p.Y), nil }

// Border is the widths of the four sides, "top,right,bottom,left", or one
// length for all; percentages are of the height (top, bottom) or the width.
type Border struct{ Top, Right, Bottom, Left Length }

// UnmarshalFlag parses one length or four.
func (b *Border) UnmarshalFlag(s string) error {
	parts := strings.Split(s, ",")
	if len(parts) != 1 && len(parts) != 4 {
		return fmt.Errorf("invalid border %q: one length, or top,right,bottom,left", s)
	}
	var l [4]Length
	for i, part := range parts {
		if err := l[i].UnmarshalFlag(part); err != nil {
			return err
		}
		if l[i].V < 0 {
			return fmt.Errorf("invalid border %q: a negative width", s)
		}
	}
	if len(parts) == 1 {
		l[1], l[2], l[3] = l[0], l[0], l[0]
	}
	*b = Border{Top: l[0], Right: l[1], Bottom: l[2], Left: l[3]}
	return nil
}

// MarshalFlag gives "top,right,bottom,left".
func (b Border) MarshalFlag() (string, error) {
	parts := make([]string, 4)
	for i, l := range []Length{b.Top, b.Right, b.Bottom, b.Left} {
		parts[i], _ = l.MarshalFlag()
	}
	return strings.Join(parts, ","), nil
}

// Resolve gives the widths in pixels on a canvas of w by h.
func (b Border) Resolve(w, h int) (top, right, bottom, left float64) {
	return b.Top.Resolve(float64(h)), b.Right.Resolve(float64(w)), b.Bottom.Resolve(float64(h)), b.Left.Resolve(float64(w))
}
