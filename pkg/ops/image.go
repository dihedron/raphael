package ops

import (
	"errors"
	"image"
	"math"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
)

// Image draws an image file.
type Image struct {
	Path    string      `long:"path" description:"The image file" required:"true"`
	Point   value.Point `long:"point" description:"The top-left corner, as x,y" default:"0,0"`
	Size    value.Size  `long:"size" description:"Scale the image to width,height; a side of 0 keeps the ratio"`
	Rotate  float64     `long:"rotate" description:"The angle in degrees, clockwise, about the centre of the image"`
	Opacity float64     `long:"opacity" description:"The opacity of the image, from 0 to 1" default:"1"`
}

// fit gives the size to draw an image of iw by ih at: the size given, with
// a side of 0 keeping the ratio, or the image's own.
func fit(iw, ih int, sw, sh float64) (float64, float64, error) {
	switch {
	case sw < 0 || sh < 0:
		return 0, 0, errors.New("a negative size")
	case sw == 0 && sh == 0:
		return float64(iw), float64(ih), nil
	case sw == 0:
		return sh * float64(iw) / float64(ih), sh, nil
	case sh == 0:
		return sw, sw * float64(ih) / float64(iw), nil
	}
	return sw, sh, nil
}

// Apply draws the image on the active layer.
func (o *Image) Apply(d *document.Document) error {
	img, err := d.Load(o.Path)
	if err != nil {
		return err
	}
	return o.draw(d, img, o.Opacity)
}

func (o *Image) draw(d *document.Document, img image.Image, opacity float64) error {
	w, h := d.Size()
	x, y := o.Point.Resolve(w, h)
	sw, sh := o.Size.Resolve(w, h)
	dw, dh, err := fit(img.Bounds().Dx(), img.Bounds().Dy(), sw, sh)
	if err != nil {
		return err
	}
	if dw*dh > float64(d.Limits.MaxPixels) || math.IsInf(dw*dh, 0) {
		return errors.New("the scaled image is larger than the pixel limit")
	}
	return d.Draw(func(dc *gg.Context) error {
		if o.Rotate != 0 {
			dc.RotateAbout(radians(o.Rotate), x+dw/2, y+dh/2)
		}
		dc.DrawImageEx(gg.ImageBufFromImage(img), gg.DrawImageOptions{X: x, Y: y, DstWidth: dw, DstHeight: dh, Opacity: opacity})
		return nil
	})
}

// Canvas is a new document: raphael draw canvas.
type Canvas struct {
	Size value.Size  `long:"size" description:"The size of the canvas, as width,height" required:"true"`
	Fill value.Paint `long:"fill" description:"The paint of the canvas: none, a colour or a gradient" default:"none"`
}

// New gives the canvas.
func (o *Canvas) New(l document.Limits) (*document.Document, error) {
	if o.Size.Percent() {
		return nil, errors.New("the size of a canvas is in pixels: there is nothing to take a percentage of")
	}
	d, err := document.New(int(o.Size.W.V), int(o.Size.H.V), l)
	if err != nil {
		return nil, err
	}
	if o.Fill.None() {
		return d, nil
	}
	return d, fill(d, d.Active(), o.Fill)
}

// fill paints the whole of a layer; a colour is set exactly (B-9).
func fill(d *document.Document, l *document.Layer, p value.Paint) error {
	if p.Kind == value.Solid {
		document.Fill(l, p.Colour.NRGBA())
		return nil
	}
	w, h := d.Size()
	return d.DrawOn(l, func(dc *gg.Context) error {
		dc.SetFillBrush(p.Brush(w, h, 1))
		dc.DrawRectangle(0, 0, float64(w), float64(h))
		return dc.Fill()
	})
}
