package value

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gogpu/gg"
)

// Kind is the kind of a paint.
type Kind int

// The kinds of paint; Unset is a paint not given, so that each operation
// picks its own default.
const (
	Unset Kind = iota
	NoPaint
	Solid
	Linear
	Radial
	Conic
)

// Stop is a colour of a gradient at an offset from 0 to 1.
type Stop struct {
	Colour Colour
	Offset float64
}

// Paint is none, a colour, or a gradient:
//
//	linear <point> <point> <stop>...
//	radial <point> <length> <stop>...
//	conic <point> <angle> <stop>...
//
// with stops colour@offset (0 to 1, or a percentage).
type Paint struct {
	Kind   Kind
	Colour Colour
	From   Point  // linear: start; radial, conic: centre
	To     Point  // linear: end
	Radius Length // radial; a percentage of the shorter side
	Angle  float64
	Stops  []Stop
	text   string
}

// Set says whether the paint was given.
func (p Paint) Set() bool { return p.Kind != Unset }

// None says whether the paint is "none".
func (p Paint) None() bool { return p.Kind == NoPaint }

// UnmarshalFlag parses a paint.
func (p *Paint) UnmarshalFlag(s string) error {
	s = strings.TrimSpace(s)
	f := strings.Fields(s)
	if len(f) == 0 {
		return fmt.Errorf("invalid paint %q: none, a colour or a gradient", s)
	}
	out := Paint{text: s}
	switch f[0] {
	case "none":
		if len(f) != 1 {
			return fmt.Errorf("invalid paint %q", s)
		}
		out.Kind = NoPaint
	case "linear", "radial", "conic":
		if len(f) < 5 {
			return fmt.Errorf("invalid gradient %q: %s, its geometry and at least two stops", s, f[0])
		}
		if err := out.From.UnmarshalFlag(f[1]); err != nil {
			return err
		}
		var err error
		switch f[0] {
		case "linear":
			out.Kind, err = Linear, out.To.UnmarshalFlag(f[2])
		case "radial":
			out.Kind, err = Radial, out.Radius.UnmarshalFlag(f[2])
		case "conic":
			out.Kind = Conic
			out.Angle, err = strconv.ParseFloat(f[2], 64)
		}
		if err != nil {
			return fmt.Errorf("invalid gradient %q: %w", s, err)
		}
		for _, st := range f[3:] {
			c, o, ok := strings.Cut(st, "@")
			var stop Stop
			var off Length
			if !ok {
				return fmt.Errorf("invalid gradient stop %q: colour@offset", st)
			}
			if err := stop.Colour.UnmarshalFlag(c); err != nil {
				return err
			}
			if err := off.UnmarshalFlag(o); err != nil {
				return err
			}
			stop.Offset = off.Resolve(1)
			if stop.Offset < 0 || stop.Offset > 1 {
				return fmt.Errorf("invalid gradient stop %q: the offset is from 0 to 1", st)
			}
			out.Stops = append(out.Stops, stop)
		}
	default:
		if len(f) != 1 {
			return fmt.Errorf("invalid paint %q", s)
		}
		if err := out.Colour.UnmarshalFlag(f[0]); err != nil {
			return err
		}
		out.Kind = Solid
	}
	*p = out
	return nil
}

// MarshalFlag gives the paint as written.
func (p Paint) MarshalFlag() (string, error) { return p.text, nil }

// Brush gives the gg brush of the paint on a canvas of w by h, with its
// alpha multiplied by opacity. It is nil for no paint.
func (p Paint) Brush(w, h int, opacity float64) gg.Brush {
	fade := func(c Colour) gg.RGBA { c.A *= opacity; return gg.RGBA(c) }
	x0, y0 := p.From.Resolve(w, h)
	switch p.Kind {
	case Solid:
		return gg.Solid(fade(p.Colour))
	case Linear:
		x1, y1 := p.To.Resolve(w, h)
		b := gg.NewLinearGradientBrush(x0, y0, x1, y1)
		for _, s := range p.Stops {
			b.AddColorStop(s.Offset, fade(s.Colour))
		}
		return b
	case Radial:
		b := gg.NewRadialGradientBrush(x0, y0, 0, p.Radius.Resolve(float64(min(w, h))))
		for _, s := range p.Stops {
			b.AddColorStop(s.Offset, fade(s.Colour))
		}
		return b
	case Conic:
		b := gg.NewSweepGradientBrush(x0, y0, p.Angle*math.Pi/180)
		for _, s := range p.Stops {
			b.AddColorStop(s.Offset, fade(s.Colour))
		}
		return b
	}
	return nil
}
