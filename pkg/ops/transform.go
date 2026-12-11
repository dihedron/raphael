package ops

import (
	"errors"
	"image"
	"math"

	"github.com/anthonynsimon/bild/transform"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
)

// CropRectangle cuts every layer to a rectangle.
type CropRectangle struct {
	Point value.Point `long:"point" description:"The top-left corner, as x,y" default:"0,0"`
	Size  value.Size  `long:"size" description:"The size, as width,height" required:"true"`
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
