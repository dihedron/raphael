// Package ops holds raphael's operations. Each one is a struct whose fields
// are go-flags options: the command line parses its flags into it, and the
// Drawfile parses an instruction's parameters into the same struct (ADR-1).
package ops

import (
	"math"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
)

// Op changes a document.
type Op interface {
	Apply(d *document.Document) error
}

var black = value.Paint{Kind: value.Solid, Colour: value.Colour{A: 1}}

func radians(deg float64) float64 { return deg * math.Pi / 180 }

// shorter gives the shorter side of the canvas, the reference of a single
// radius or a stroke width given as a percentage.
func shorter(d *document.Document) float64 {
	w, h := d.Size()
	return float64(min(w, h))
}

// Style is how a shape is painted.
type Style struct {
	Fill        value.Paint  `long:"fill" description:"The paint inside the shape: none, a colour or a gradient (default #000000)"`
	Stroke      value.Paint  `long:"stroke" description:"The paint of the outline: none, a colour or a gradient (default none)"`
	StrokeWidth value.Length `long:"stroke-width" description:"The width of the outline" default:"1"`
	Dash        value.Dash   `long:"dash" description:"The dash pattern of the outline, as lengths: 10,4"`
	LineCap     string       `long:"line-cap" description:"The end of the outline" choice:"butt" choice:"round" choice:"square" default:"butt"`
	LineJoin    string       `long:"line-join" description:"The corners of the outline" choice:"miter" choice:"round" choice:"bevel" default:"miter"`
	Opacity     float64      `long:"opacity" description:"The opacity of the shape, from 0 to 1" default:"1"`
	Turn
}

// Turn rotates a shape.
type Turn struct {
	Rotate float64      `long:"rotate" description:"The angle in degrees, clockwise, about the pivot: by default the centre of the shape, or the point of text"`
	Pivot  *value.Point `long:"pivot" description:"The point to rotate about, as x,y (default the centre of the shape)"`
}

// apply rotates dc about the pivot, or cx, cy.
func (t *Turn) apply(dc *gg.Context, w, h int, cx, cy float64) {
	if t.Rotate == 0 {
		return
	}
	if t.Pivot != nil {
		cx, cy = t.Pivot.Resolve(w, h)
	}
	dc.RotateAbout(radians(t.Rotate), cx, cy)
}

// draw paints a shape: a closed shape is filled in black unless told
// otherwise, an open one is stroked in black.
func (s *Style) draw(d *document.Document, sh shape) error {
	w, h := d.Size()
	o, err := sh.outline(w, h)
	if err != nil {
		return err
	}
	closed := o.closed
	fill, stroke := s.Fill, s.Stroke
	if !fill.Set() {
		fill = value.Paint{Kind: value.NoPaint}
		if closed {
			fill = black
		}
	}
	if !closed {
		fill = value.Paint{Kind: value.NoPaint}
	}
	if !stroke.Set() {
		stroke = value.Paint{Kind: value.NoPaint}
		if !closed {
			stroke = black
		}
	}
	return d.Draw(func(dc *gg.Context) error {
		s.apply(dc, w, h, o.cx, o.cy)
		o.path(dc)
		if !fill.None() {
			dc.SetFillBrush(fill.Brush(w, h, s.Opacity))
			if stroke.None() {
				return dc.Fill()
			}
			if err := dc.FillPreserve(); err != nil {
				return err
			}
		}
		if stroke.None() {
			return nil
		}
		ref := shorter(d)
		dc.SetLineWidth(s.StrokeWidth.Resolve(ref))
		if len(s.Dash.Lengths) > 0 {
			dash := make([]float64, len(s.Dash.Lengths))
			for i, l := range s.Dash.Lengths {
				dash[i] = l.Resolve(ref)
			}
			dc.SetDash(dash...)
		}
		dc.SetLineCap(map[string]gg.LineCap{"butt": gg.LineCapButt, "round": gg.LineCapRound, "square": gg.LineCapSquare}[s.LineCap])
		dc.SetLineJoin(map[string]gg.LineJoin{"miter": gg.LineJoinMiter, "round": gg.LineJoinRound, "bevel": gg.LineJoinBevel}[s.LineJoin])
		dc.SetStrokeBrush(stroke.Brush(w, h, s.Opacity))
		return dc.Stroke()
	})
}
