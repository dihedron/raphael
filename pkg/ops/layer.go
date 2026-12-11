package ops

import (
	"errors"
	"image"
	"math"

	"github.com/anthonynsimon/bild/transform"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// Duplicate pushes a copy of the top layer.
type Duplicate struct {
	Name    string         `long:"name" description:"The name of the copy, for messages"`
	Opacity float64        `long:"opacity" description:"The opacity of the copy, from 0 to 1" default:"1"`
	Blend   document.Blend `long:"blend" description:"How the copy mixes with the ones below" default:"normal"`
}

// Apply duplicates.
func (o *Duplicate) Apply(d *document.Document) error {
	if o.Opacity < 0 || o.Opacity > 1 {
		return errors.New("the opacity is from 0 to 1")
	}
	name := o.Name
	if name == "" {
		name = d.Top().Name + " copy"
	}
	return d.Duplicate(name, o.Opacity, o.Blend)
}

// Lower moves the top layer down; the one below it becomes the top.
type Lower struct {
	Steps int `long:"steps" description:"How many places to move it down" default:"1"`
}

// Apply lowers.
func (o *Lower) Apply(d *document.Document) error { return d.Lower(o.Steps) }

// Raise brings a layer below the top up to the top.
type Raise struct {
	Steps int `long:"steps" description:"How many places below the top the layer is" default:"1"`
}

// Apply raises.
func (o *Raise) Apply(d *document.Document) error { return d.Raise(o.Steps) }

// Drop discards the top layer.
type Drop struct{}

// Apply drops.
func (o *Drop) Apply(d *document.Document) error { return d.Drop() }

// SetLayer changes the top layer's settings; what is not given stays.
type SetLayer struct {
	Name    string         `long:"name" description:"The name of the layer, for messages"`
	Opacity *float64       `long:"opacity" description:"The opacity of the layer, from 0 to 1"`
	Blend   document.Blend `long:"blend" description:"How the layer mixes with the ones below"`
}

// Apply sets.
func (o *SetLayer) Apply(d *document.Document) error {
	if len(d.Layers) < 2 {
		return errors.New("the base layer has no settings to change")
	}
	l := d.Top()
	if o.Opacity != nil {
		if *o.Opacity < 0 || *o.Opacity > 1 {
			return errors.New("the opacity is from 0 to 1")
		}
		l.Opacity = *o.Opacity
	}
	if o.Name != "" {
		l.Name = o.Name
	}
	if o.Blend != "" {
		l.Blend = o.Blend
	}
	return nil
}

// affine redraws the top layer through m, which maps a point of the layer
// to where it goes; what leaves the canvas is lost.
func affine(d *document.Document, m f64.Aff3) {
	src := d.Top().Image
	out := image.NewNRGBA(src.Rect)
	draw.BiLinear.Transform(out, m, src, src.Rect, draw.Src, nil)
	d.Top().Image = out
}

// about gives m applied about the point px, py.
func about(a, b, c, e, px, py float64) f64.Aff3 {
	return f64.Aff3{a, b, px - a*px - b*py, c, e, py - c*px - e*py}
}

// pivot gives p, or the centre of the canvas.
func pivot(d *document.Document, p *value.Point) (float64, float64) {
	w, h := d.Size()
	if p == nil {
		return float64(w) / 2, float64(h) / 2
	}
	return p.Resolve(w, h)
}

// MoveLayer moves the top layer's content.
type MoveLayer struct {
	Offset value.Point `long:"offset" description:"How far to move, as dx,dy" required:"true"`
}

// Apply moves.
func (o *MoveLayer) Apply(d *document.Document) error {
	w, h := d.Size()
	dx, dy := o.Offset.Resolve(w, h)
	affine(d, f64.Aff3{1, 0, dx, 0, 1, dy})
	return nil
}

// RotateLayer turns the top layer's content.
type RotateLayer struct {
	Angle float64      `long:"angle" description:"The angle in degrees, clockwise" required:"true"`
	Pivot *value.Point `long:"pivot" description:"The point to rotate about, as x,y (default the centre)"`
}

// Apply rotates.
func (o *RotateLayer) Apply(d *document.Document) error {
	px, py := pivot(d, o.Pivot)
	s, c := math.Sincos(radians(o.Angle))
	affine(d, about(c, -s, s, c, px, py))
	return nil
}

// ScaleLayer resizes the top layer's content; the canvas keeps its size.
type ScaleLayer struct {
	Factor value.Pair   `long:"factor" description:"The factor to scale by, or fx,fy" required:"true"`
	Pivot  *value.Point `long:"pivot" description:"The point that stays, as x,y (default the centre)"`
}

// Apply scales.
func (o *ScaleLayer) Apply(d *document.Document) error {
	if o.Factor.X <= 0 || o.Factor.Y <= 0 {
		return errors.New("the factor is more than 0")
	}
	px, py := pivot(d, o.Pivot)
	affine(d, about(o.Factor.X, 0, 0, o.Factor.Y, px, py))
	return nil
}

// ShearLayer slants the top layer's content about the centre.
type ShearLayer struct {
	Angle value.Pair `long:"angle" description:"The slant in degrees along x and along y, as ax,ay (one angle: both)" required:"true"`
}

// Apply shears.
func (o *ShearLayer) Apply(d *document.Document) error {
	if math.Abs(o.Angle.X) >= 89 || math.Abs(o.Angle.Y) >= 89 {
		return errors.New("the angles are less than 89 degrees")
	}
	px, py := pivot(d, nil)
	affine(d, about(1, math.Tan(radians(o.Angle.X)), math.Tan(radians(o.Angle.Y)), 1, px, py))
	return nil
}

// FlipLayer mirrors the top layer.
type FlipLayer struct {
	Axis string `long:"axis" description:"horizontal: left to right; vertical: top to bottom" choice:"horizontal" choice:"vertical" required:"true"`
}

// Apply flips.
func (o *FlipLayer) Apply(d *document.Document) error {
	flip := transform.FlipH
	if o.Axis == "vertical" {
		flip = transform.FlipV
	}
	d.Top().Image = document.ToNRGBA(flip(d.Top().Image))
	return nil
}
