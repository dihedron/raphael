package ops

import (
	"errors"
	"fmt"
	"image"

	"github.com/anthonynsimon/bild/transform"
	"github.com/dihedron/raphael/pkg/blur"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
)

// maxBlur bounds the radius of a blur, a shadow and a feather; maxUnsharp the
// radius of unsharp, whose blur is 5 times its radius (T-2).
const (
	maxBlur    = 1000
	maxUnsharp = 250
)

// silhouette gives the coverage of a shape on the canvas, one byte a pixel
// from 0 (outside) to 255 (inside): a geometric shape is filled, text is
// written.
func silhouette(d *document.Document, sh any, t *Turn) ([]uint8, error) {
	w, h := d.Size()
	dc := gg.NewContext(w, h)
	defer func() { _ = dc.Close() }()
	white := gg.Solid(gg.RGBA{R: 1, G: 1, B: 1, A: 1})
	switch s := sh.(type) {
	case *Text:
		if err := s.check(); err != nil {
			return nil, err
		}
		src, err := s.face(d)
		if err != nil {
			return nil, err
		}
		defer func() { _ = src.Close() }()
		s.write(dc, src, w, h, white, t)
	case shape:
		o, err := s.outline(w, h)
		if err != nil {
			return nil, err
		}
		t.apply(dc, w, h, o.cx, o.cy)
		o.path(dc)
		dc.SetFillBrush(white)
		if err := dc.Fill(); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("%T is not a shape", sh)
	}
	img := document.ToNRGBA(dc.Image())
	out := make([]uint8, w*h)
	for i := range out {
		out[i] = img.Pix[4*i+3]
	}
	return out, nil
}

// keep multiplies the alpha of img by the coverage.
func keep(img *image.NRGBA, cover []uint8) {
	for i, c := range cover {
		a := &img.Pix[4*i+3]
		*a = uint8((uint32(*a)*uint32(c) + 127) / 255) //nolint:gosec // at most 255
	}
}

// Mask keeps the part of the top layer inside a shape: MASK <shape>,
// raphael mask <shape>.
type Mask[S any, P interface{ *S }] struct {
	Shape   S
	Invert  bool         `long:"invert" description:"Keep the outside of the shape instead"`
	Feather value.Length `long:"feather" description:"Soften the edge with a Gaussian blur of sigma √(2×feather) (at most 1000 pixels)"`
	Turn
}

// checkShape runs the check of a shape that has one: text, so far.
func checkShape(sh any) error {
	if c, ok := sh.(interface{ check() error }); ok {
		return c.check()
	}
	return nil
}

// Check is run on the checker's layers, before any step draws.
func (o *Mask[S, P]) Check(*document.Document) error { return checkShape(P(&o.Shape)) }

// Check is run on the checker's layers, before any step draws.
func (o *Crop[S, P]) Check(*document.Document) error { return checkShape(P(&o.Shape)) }

// Apply masks the top layer.
func (o *Mask[S, P]) Apply(d *document.Document) error {
	cover, err := silhouette(d, P(&o.Shape), &o.Turn)
	if err != nil {
		return err
	}
	w, h := d.Size()
	if f := o.Feather.Resolve(float64(min(w, h))); f > 0 {
		if f > maxBlur {
			return fmt.Errorf("a feather of at most %d pixels", maxBlur)
		}
		g := &image.Gray{Pix: cover, Stride: w, Rect: image.Rect(0, 0, w, h)}
		copy(cover, blur.GaussianGray(g, f).Pix)
	}
	if o.Invert {
		for i, c := range cover {
			cover[i] = 255 - c
		}
	}
	keep(d.Active().Image, cover)
	return nil
}

// The masks, one per closed shape.
type (
	MaskRectangle      = Mask[Rectangle, *Rectangle]
	MaskCircle         = Mask[Circle, *Circle]
	MaskEllipse        = Mask[Ellipse, *Ellipse]
	MaskSector         = Mask[Sector, *Sector]
	MaskRing           = Mask[Ring, *Ring]
	MaskPolygon        = Mask[Polygon, *Polygon]
	MaskRegularPolygon = Mask[RegularPolygon, *RegularPolygon]
	MaskStar           = Mask[Star, *Star]
	MaskPath           = Mask[Path, *Path]
	MaskText           = Mask[Text, *Text]
)

// Crop cuts every layer to a shape's bounding box, clearing what lies
// outside the shape: CROP <shape>, raphael crop <shape>. Inverted, it
// clears the inside and keeps the size.
type Crop[S any, P interface{ *S }] struct {
	Shape  S
	Invert bool `long:"invert" description:"Clear the inside of the shape instead, and keep the size"`
	Turn
}

// Apply crops.
func (o *Crop[S, P]) Apply(d *document.Document) error {
	cover, err := silhouette(d, P(&o.Shape), &o.Turn)
	if err != nil {
		return err
	}
	if o.Invert {
		for i, c := range cover {
			cover[i] = 255 - c
		}
		for _, l := range d.Layers {
			keep(l.Image, cover)
		}
		return nil
	}
	w, _ := d.Size()
	r := bounds(cover, w)
	if r.Empty() {
		return errors.New("the shape is outside the image")
	}
	for _, l := range d.Layers {
		keep(l.Image, cover)
	}
	return d.Transform(func(img image.Image) image.Image { return transform.Crop(img, r) })
}

// The crops, one per closed shape but the rectangle (CropRectangle).
type (
	CropCircle         = Crop[Circle, *Circle]
	CropEllipse        = Crop[Ellipse, *Ellipse]
	CropSector         = Crop[Sector, *Sector]
	CropRing           = Crop[Ring, *Ring]
	CropPolygon        = Crop[Polygon, *Polygon]
	CropRegularPolygon = Crop[RegularPolygon, *RegularPolygon]
	CropStar           = Crop[Star, *Star]
	CropPath           = Crop[Path, *Path]
	CropText           = Crop[Text, *Text]
)

// bounds gives the smallest rectangle holding every non-zero byte of a
// w-wide coverage.
func bounds(cover []uint8, w int) image.Rectangle {
	x0, y0, x1, y1 := w, len(cover)/w, -1, -1
	for i, c := range cover {
		if c != 0 {
			x, y := i%w, i/w
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	if x1 < 0 {
		return image.Rectangle{}
	}
	return image.Rect(x0, y0, x1+1, y1+1)
}

// CropAuto trims the transparent border: CROP auto, raphael crop auto.
type CropAuto struct{}

// Apply trims.
func (o *CropAuto) Apply(d *document.Document) error {
	img := d.Flatten()
	w, h := d.Size()
	alpha := make([]uint8, w*h)
	for i := range alpha {
		alpha[i] = img.Pix[4*i+3]
	}
	r := bounds(alpha, w)
	if r.Empty() {
		return errors.New("the image is transparent")
	}
	return d.Transform(func(img image.Image) image.Image { return transform.Crop(img, r) })
}
