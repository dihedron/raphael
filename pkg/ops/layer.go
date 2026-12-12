package ops

import (
	"errors"
	"fmt"
	"image"
	"math"

	"github.com/anthonynsimon/bild/transform"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// Target is the layer an instruction names, as in MOVE LAYER Title; ""
// is the active one. It is not a flag: the Drawfile gives it as a word.
type Target struct {
	Layer string `no-flag:"true"`
}

// SetTarget names the layer.
func (t *Target) SetTarget(name string) { t.Layer = name }

func (t Target) index(d *document.Document) (int, error) {
	if t.Layer != "" {
		return d.Find(t.Layer)
	}
	if d.Active() == nil {
		return 0, errors.New("no layer yet: the first is NEW LAYER")
	}
	return d.Index(d.Active()), nil
}

// Check finds the layer, as the checker does before the run.
func (t Target) Check(d *document.Document) error { _, err := t.index(d); return err }

// on runs fn with the target layer active, then gives the active layer back.
func (t Target) on(d *document.Document, fn func()) error {
	i, err := t.index(d)
	if err != nil {
		return err
	}
	prev := d.Active()
	d.Pick(i)
	fn()
	d.Pick(d.Index(prev))
	return nil
}

func opacity(o float64) error {
	if o < 0 || o > 1 {
		return errors.New("the opacity is from 0 to 1")
	}
	return nil
}

// NewLayer adds a layer right above the active one: NEW LAYER <name>. The
// first sets the canvas, with size.
type NewLayer struct {
	Name    string         `no-flag:"true"`
	Size    value.Size     `long:"size" description:"The size of the canvas, as width,height: the first layer only"`
	Fill    value.Paint    `long:"fill" description:"The paint of the layer: none, a colour or a gradient" default:"none"`
	Opacity float64        `long:"opacity" description:"The opacity of the layer, from 0 to 1" default:"1"`
	Blend   document.Blend `long:"blend" description:"How the layer mixes with the ones below" default:"normal"`
}

// Apply adds the layer.
func (o *NewLayer) Apply(d *document.Document) error {
	if err := opacity(o.Opacity); err != nil {
		return err
	}
	first := len(d.Layers) == 0
	switch {
	case first && o.Size == (value.Size{}):
		return errors.New("the first layer sets the canvas: it needs a size, or FROM an image")
	case !first && o.Size != (value.Size{}):
		return errors.New("only the first layer has a size: the others have the canvas's")
	case first && o.Size.Percent():
		return errors.New("the size of a canvas is in pixels: there is nothing to take a percentage of")
	}
	l := &document.Layer{Name: o.Name, Opacity: o.Opacity, Blend: o.Blend}
	if d.Checking {
		return d.Insert(l, d.Index(d.Active()))
	}
	w, h := int(o.Size.W.V), int(o.Size.H.V)
	if !first {
		w, h = d.Size()
	}
	img, err := document.NewLayer(o.Name, w, h, d.Limits)
	if err != nil {
		return err
	}
	l.Image = img.Image
	if err := d.Insert(l, d.Index(d.Active())); err != nil || o.Fill.None() {
		return err
	}
	return d.Draw(func(dc *gg.Context) error {
		dc.SetFillBrush(o.Fill.Brush(w, h, 1))
		dc.DrawRectangle(0, 0, float64(w), float64(h))
		return dc.Fill()
	})
}

// LayerFrom adds a layer holding an image file right above the active one:
// NEW LAYER <name> FROM <file>. The first takes the image's size.
type LayerFrom struct {
	Name string `no-flag:"true"`
	Image
	Blend document.Blend `long:"blend" description:"How the layer mixes with the ones below" default:"normal"`
}

// Apply adds the layer.
func (o *LayerFrom) Apply(d *document.Document) error {
	if err := opacity(o.Opacity); err != nil {
		return err
	}
	first := len(d.Layers) == 0
	if first && (o.Point != (value.Point{}) || o.Size != (value.Size{}) || o.Rotate != 0) {
		return errors.New("the first layer is the image as it is: no point, size or rotate")
	}
	l := &document.Layer{Name: o.Name, Opacity: o.Opacity, Blend: o.Blend}
	if d.Checking {
		return d.Insert(l, d.Index(d.Active()))
	}
	img, err := d.Load(o.Path)
	if err != nil {
		return err
	}
	if first {
		l.Image = document.ToNRGBA(img)
		return d.Insert(l, -1)
	}
	w, h := d.Size()
	l.Image = image.NewNRGBA(image.Rect(0, 0, w, h))
	if err := d.Insert(l, d.Index(d.Active())); err != nil {
		return err
	}
	return o.draw(d, img, 1)
}

// DuplicateLayer puts a copy of a layer right above it: DUPLICATE LAYER.
type DuplicateLayer struct {
	Target
	As      string         `no-flag:"true"`
	Opacity *float64       `long:"opacity" description:"The opacity of the copy, from 0 to 1 (default the layer's)"`
	Blend   document.Blend `long:"blend" description:"How the copy mixes with the ones below (default the layer's)"`
}

// Apply duplicates.
func (o *DuplicateLayer) Apply(d *document.Document) error {
	if o.Opacity != nil {
		if err := opacity(*o.Opacity); err != nil {
			return err
		}
	}
	i, err := o.index(d)
	if err != nil {
		return err
	}
	return d.Duplicate(i, o.As, o.Opacity, o.Blend)
}

// PickLayer makes a layer active: PICK LAYER.
type PickLayer struct{ Target }

// Apply picks.
func (o *PickLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err == nil {
		d.Pick(i)
	}
	return err
}

// StackLayer moves a layer in the order: STACK LAYER ... ABOVE, BELOW,
// TO TOP, TO BOTTOM.
type StackLayer struct {
	Target
	Where string `no-flag:"true"` // above, below, top, bottom
	Other string `no-flag:"true"` // of above and below
}

// Apply moves the layer.
func (o *StackLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err != nil {
		return err
	}
	to := 0
	switch o.Where {
	case "top":
		to = len(d.Layers) - 1
	case "above", "below":
		j, err := d.Find(o.Other)
		if err != nil {
			return err
		}
		if i == j {
			return fmt.Errorf("the layer %s is stacked against itself", d.Layers[i].Name)
		}
		// the place of the other once the layer is out of the list
		if j > i {
			j--
		}
		to = j
		if o.Where == "above" {
			to++
		}
	}
	return d.Restack(i, to)
}

// SetLayer changes a layer's settings; what is not given stays: SET LAYER.
type SetLayer struct {
	Target
	Opacity *float64       `long:"opacity" description:"The opacity of the layer, from 0 to 1"`
	Blend   document.Blend `long:"blend" description:"How the layer mixes with the ones below"`
}

// Apply sets.
func (o *SetLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err != nil {
		return err
	}
	l := d.Layers[i]
	if o.Opacity != nil {
		if err := opacity(*o.Opacity); err != nil {
			return err
		}
		l.Opacity = *o.Opacity
	}
	if o.Blend != "" {
		l.Blend = o.Blend
	}
	return nil
}

// RenameLayer gives a layer another name: RENAME LAYER ... AS.
type RenameLayer struct {
	Target
	As string `no-flag:"true"`
}

// Apply renames.
func (o *RenameLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err != nil {
		return err
	}
	return d.Rename(i, o.As)
}

// HideLayer leaves a layer out of merges and of what is written: HIDE LAYER.
type HideLayer struct{ Target }

// Apply hides.
func (o *HideLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err == nil {
		d.Hide(i)
	}
	return err
}

// ShowLayer undoes HIDE LAYER: SHOW LAYER.
type ShowLayer struct{ Target }

// Apply shows.
func (o *ShowLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err == nil {
		d.Show(i)
	}
	return err
}

// DeleteLayer discards a layer: DELETE LAYER.
type DeleteLayer struct{ Target }

// Apply deletes.
func (o *DeleteLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err != nil {
		return err
	}
	return d.Delete(i)
}

// MergeLayer composites a layer onto another, or onto the one right below
// it: MERGE LAYER [... ONTO ...].
type MergeLayer struct {
	Target
	Onto string `no-flag:"true"`
}

// Apply merges.
func (o *MergeLayer) Apply(d *document.Document) error {
	i, err := o.index(d)
	if err != nil {
		return err
	}
	j := i - 1
	if o.Onto != "" {
		if j, err = d.Find(o.Onto); err != nil {
			return err
		}
	} else if i == 0 {
		return fmt.Errorf("the layer %s is the lowest: there is none below to merge it onto", d.Layers[i].Name)
	}
	return d.Merge(i, j)
}

// Flatten composites the visible layers into the lowest visible one:
// FLATTEN.
type Flatten struct{}

// Apply flattens.
func (o *Flatten) Apply(d *document.Document) error { return d.FlattenLayers() }

// affine redraws the active layer through m, which maps a point of the layer
// to where it goes; what leaves the canvas is lost.
func affine(d *document.Document, m f64.Aff3) {
	src := d.Active().Image
	out := image.NewNRGBA(src.Rect)
	draw.BiLinear.Transform(out, m, src, src.Rect, draw.Src, nil)
	d.Active().Image = out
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

// MoveLayer moves a layer's content.
type MoveLayer struct {
	Target
	Offset value.Point `long:"offset" description:"How far to move, as dx,dy" required:"true"`
}

// Apply moves.
func (o *MoveLayer) Apply(d *document.Document) error {
	w, h := d.Size()
	dx, dy := o.Offset.Resolve(w, h)
	return o.on(d, func() { affine(d, f64.Aff3{1, 0, dx, 0, 1, dy}) })
}

// RotateLayer turns a layer's content.
type RotateLayer struct {
	Target
	Angle float64      `long:"angle" description:"The angle in degrees, clockwise" required:"true"`
	Pivot *value.Point `long:"pivot" description:"The point to rotate about, as x,y (default the centre)"`
}

// Apply rotates.
func (o *RotateLayer) Apply(d *document.Document) error {
	px, py := pivot(d, o.Pivot)
	s, c := math.Sincos(radians(o.Angle))
	return o.on(d, func() { affine(d, about(c, -s, s, c, px, py)) })
}

// ScaleLayer resizes a layer's content; the canvas keeps its size.
type ScaleLayer struct {
	Target
	Factor value.Pair   `long:"factor" description:"The factor to scale by, or fx,fy" required:"true"`
	Pivot  *value.Point `long:"pivot" description:"The point that stays, as x,y (default the centre)"`
}

// Apply scales.
func (o *ScaleLayer) Apply(d *document.Document) error {
	if o.Factor.X <= 0 || o.Factor.Y <= 0 {
		return errors.New("the factor is more than 0")
	}
	px, py := pivot(d, o.Pivot)
	return o.on(d, func() { affine(d, about(o.Factor.X, 0, 0, o.Factor.Y, px, py)) })
}

// ShearLayer slants a layer's content about the centre.
type ShearLayer struct {
	Target
	Angle value.Pair `long:"angle" description:"The slant in degrees along x and along y, as ax,ay (one angle: both)" required:"true"`
}

// Apply shears.
func (o *ShearLayer) Apply(d *document.Document) error {
	if math.Abs(o.Angle.X) >= 89 || math.Abs(o.Angle.Y) >= 89 {
		return errors.New("the angles are less than 89 degrees")
	}
	px, py := pivot(d, nil)
	return o.on(d, func() { affine(d, about(1, math.Tan(radians(o.Angle.X)), math.Tan(radians(o.Angle.Y)), 1, px, py)) })
}

// FlipLayer mirrors a layer.
type FlipLayer struct {
	Target
	Axis string `long:"axis" description:"horizontal: left to right; vertical: top to bottom" choice:"horizontal" choice:"vertical" required:"true"`
}

// Apply flips.
func (o *FlipLayer) Apply(d *document.Document) error {
	flip := transform.FlipH
	if o.Axis == "vertical" {
		flip = transform.FlipV
	}
	return o.on(d, func() { d.Active().Image = document.ToNRGBA(flip(d.Active().Image)) })
}
