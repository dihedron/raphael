package ops

import (
	"errors"
	"image"
	"image/draw"
	"math"

	"github.com/anthonynsimon/bild/transform"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
)

// CropRectangle cuts every layer to a rectangle; inverted, it clears the
// rectangle and keeps the size.
type CropRectangle struct {
	Point  value.Point `long:"point" description:"The top-left corner, as x,y" default:"0,0"`
	Size   value.Size  `long:"size" description:"The size, as width,height" required:"true"`
	Invert bool        `long:"invert" description:"Clear the inside of the rectangle instead, and keep the size"`
}

// Apply crops.
func (o *CropRectangle) Apply(d *document.Document) error {
	w, h := d.Size()
	x, y := o.Point.Resolve(w, h)
	cw, ch := o.Size.Resolve(w, h)
	r := image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+cw)), int(math.Round(y+ch))).Intersect(image.Rect(0, 0, w, h))
	if r.Empty() {
		return errors.New("the rectangle is outside the image")
	}
	if o.Invert {
		for _, l := range d.Layers {
			draw.Draw(l.Image, r, image.Transparent, image.Point{}, draw.Src)
		}
		return nil
	}
	return d.Transform(func(img image.Image) image.Image { return transform.Crop(img, r) })
}

// RotateImage rotates every layer.
type RotateImage struct {
	Angle  float64      `long:"angle" description:"The angle in degrees, clockwise" required:"true"`
	Resize bool         `long:"resize" description:"Grow the canvas to fit the rotated image"`
	Pivot  *value.Point `long:"pivot" description:"The point to rotate about, as x,y (default the centre); not with --resize"`
}

// Apply rotates.
func (o *RotateImage) Apply(d *document.Document) error {
	opts := &transform.RotationOptions{ResizeBounds: o.Resize}
	if o.Pivot != nil {
		if o.Resize {
			return errors.New("--pivot and --resize do not go together")
		}
		w, h := d.Size()
		x, y := o.Pivot.Resolve(w, h)
		opts.Pivot = &image.Point{X: int(math.Round(x)), Y: int(math.Round(y))}
	}
	return d.Transform(func(img image.Image) image.Image { return transform.Rotate(img, o.Angle, opts) })
}

// FlipImage mirrors every layer.
type FlipImage struct {
	Axis string `long:"axis" description:"horizontal: left to right; vertical: top to bottom" choice:"horizontal" choice:"vertical" required:"true"`
}

// Apply flips.
func (o *FlipImage) Apply(d *document.Document) error {
	flip := transform.FlipH
	if o.Axis == "vertical" {
		flip = transform.FlipV
	}
	return d.Transform(func(img image.Image) image.Image { return flip(img) })
}

// ScaleImage resizes every layer, and the canvas.
type ScaleImage struct {
	Factor float64    `long:"factor" description:"The factor to scale by: 2 doubles, 0.5 halves"`
	Size   value.Size `long:"size" description:"The new size, as width,height; a side of 0 keeps the ratio"`
}

// Apply scales.
func (o *ScaleImage) Apply(d *document.Document) error {
	w, h := d.Size()
	var nw, nh float64
	switch {
	case o.Factor != 0 && (o.Size != value.Size{}):
		return errors.New("--factor or --size, not both")
	case o.Factor > 0:
		nw, nh = float64(w)*o.Factor, float64(h)*o.Factor
	case o.Factor < 0:
		return errors.New("a negative factor")
	default:
		sw, sh := o.Size.Resolve(w, h)
		if sw == 0 && sh == 0 {
			return errors.New("--factor or --size is needed")
		}
		var err error
		if nw, nh, err = fit(w, h, sw, sh); err != nil {
			return err
		}
	}
	iw, ih := int(math.Round(nw)), int(math.Round(nh))
	if iw < 1 || ih < 1 || nw*nh > float64(d.Limits.MaxPixels) {
		return errors.New("the scaled image is empty or larger than the pixel limit")
	}
	return d.Transform(func(img image.Image) image.Image { return transform.Resize(img, iw, ih, transform.Linear) })
}

// ExtendImage grows the canvas by a border, painted on the base layer.
type ExtendImage struct {
	Border value.Border `long:"border" description:"The widths of the border, as top,right,bottom,left, or one for all" required:"true"`
	Fill   value.Paint  `long:"fill" description:"The paint of the border on the base layer: none, a colour or a gradient" default:"none"`
}

// Apply extends.
func (o *ExtendImage) Apply(d *document.Document) error {
	w, h := d.Size()
	t, r, b, l := o.Border.Resolve(w, h)
	top, left := int(math.Round(t)), int(math.Round(l))
	nw, nh := w+left+int(math.Round(r)), h+top+int(math.Round(b))
	if int64(nw)*int64(nh) > d.Limits.MaxPixels {
		return errors.New("the extended image is larger than the pixel limit")
	}
	if err := d.Transform(func(img image.Image) image.Image {
		out := image.NewNRGBA(image.Rect(0, 0, nw, nh))
		draw.Draw(out, image.Rect(left, top, left+w, top+h), img, image.Point{}, draw.Src)
		return out
	}); err != nil {
		return err
	}
	if !o.Fill.Set() || o.Fill.None() {
		return nil
	}
	base := d.Layers[0]
	dc := gg.NewContextForImage(base.Image)
	defer func() { _ = dc.Close() }()
	dc.SetFillBrush(o.Fill.Brush(nw, nh, 1))
	fw, fh := float64(nw), float64(nh)
	dc.DrawRectangle(0, 0, fw, float64(top))
	dc.DrawRectangle(0, float64(top+h), fw, fh-float64(top+h))
	dc.DrawRectangle(0, float64(top), float64(left), float64(h))
	dc.DrawRectangle(float64(left+w), float64(top), fw-float64(left+w), float64(h))
	if err := dc.Fill(); err != nil {
		return err
	}
	base.Image = document.ToNRGBA(dc.Image())
	return nil
}
