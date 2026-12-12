// Package document is an image as raphael edits it: a canvas size and a
// stack of layers, merged with blend modes.
package document

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"  // decoder
	_ "image/jpeg" // decoder
	_ "image/png"  // decoder
	"io"
	"math"
	"os"

	"github.com/gogpu/gg"
	_ "golang.org/x/image/bmp"  // decoder
	_ "golang.org/x/image/tiff" // decoder
	_ "golang.org/x/image/webp" // decoder
)

// Limits bound the memory a document may take (T-2).
type Limits struct {
	MaxPixels int64 // of the canvas, and of an image before it is decoded
	MaxLayers int   // the base layer included
}

// DefaultLimits are 100 megapixels and 32 layers.
var DefaultLimits = Limits{MaxPixels: 100_000_000, MaxLayers: 32}

// Layer is a canvas-sized image with the way it merges onto the one below.
// The checker of a Drawfile uses layers without an image.
type Layer struct {
	Name    string
	Image   *image.NRGBA
	Opacity float64
	Blend   Blend
	Hidden  bool
}

// Document is a list of layers of one size, the lowest first, one of them
// active.
type Document struct {
	Layers []*Layer
	Limits Limits
	active *Layer
	// Checking marks the checker's document, whose layers have no image:
	// the layer instructions run on it without pixels.
	Checking bool
	// Fonts are the fonts loaded under a name (LOAD ... FROM in a
	// Drawfile), by fontdir.Norm of the name; DRAW text looks here first.
	Fonts map[string][]byte
	// FindFont opens a font by its family name in the font directories
	// (fs.ErrNotExist if none has it); nil looks nowhere.
	FindFont func(name string) (io.ReadCloser, error)
	// Open opens the files the operations read (images, fonts); os.Open
	// unless the caller confines it (T-1).
	Open func(name string) (io.ReadCloser, error)
}

func (l Limits) check(w, h int) error {
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid size %dx%d", w, h)
	}
	if int64(w)*int64(h) > l.MaxPixels {
		return fmt.Errorf("%dx%d is more than the limit of %d pixels", w, h, l.MaxPixels)
	}
	return nil
}

// Empty gives a document without layers: the first one inserted sets its
// size.
func Empty(l Limits) *Document {
	return &Document{
		Limits: l,
		Open:   func(name string) (io.ReadCloser, error) { return os.Open(name) }, //nolint:gosec // the user's own path; callers confine it (T-1)
	}
}

// NewLayer gives a transparent layer of w by h, within the limits.
func NewLayer(name string, w, h int, l Limits) (*Layer, error) {
	if err := l.check(w, h); err != nil {
		return nil, err
	}
	return &Layer{Name: name, Image: image.NewNRGBA(image.Rect(0, 0, w, h)), Opacity: 1, Blend: "normal"}, nil
}

// New gives a document with one transparent layer, "base", of w by h.
func New(w, h int, l Limits) (*Document, error) {
	base, err := NewLayer("base", w, h, l)
	if err != nil {
		return nil, err
	}
	d := Empty(l)
	return d, d.Insert(base, -1)
}

// NewFromImage gives a document whose base layer is img.
func NewFromImage(img image.Image, l Limits) (*Document, error) {
	d, err := New(img.Bounds().Dx(), img.Bounds().Dy(), l)
	if err != nil {
		return nil, err
	}
	d.Layers[0].Image = ToNRGBA(img)
	return d, nil
}

// Size gives the canvas size.
func (d *Document) Size() (w, h int) {
	b := d.Layers[0].Image.Bounds()
	return b.Dx(), b.Dy()
}

// Draw runs fn with a gg context over the active layer, then keeps what it
// drew.
func (d *Document) Draw(fn func(dc *gg.Context) error) error { return d.DrawOn(d.Active(), fn) }

// DrawOn runs fn on a blank gg context of the layer's size, then composites
// what it drew over the layer: gg keeps 8-bit premultiplied pixels, so
// drawing on the layer itself would round every half-transparent pixel of it
// at each step (B-9).
func (d *Document) DrawOn(l *Layer, fn func(dc *gg.Context) error) error {
	b := l.Image.Bounds()
	dc := gg.NewContext(b.Dx(), b.Dy())
	defer func() { _ = dc.Close() }()
	if err := fn(dc); err != nil {
		return err
	}
	over(l.Image, dc.Image().(*image.RGBA))
	return nil
}

// over composites src (premultiplied, of dst's size) over dst (straight
// alpha), source-over, without rounding src to straight 8 bits first; the
// pixels src leaves transparent are not touched.
func over(dst *image.NRGBA, src *image.RGBA) {
	for i := 0; i+3 < len(dst.Pix) && i+3 < len(src.Pix); i += 4 {
		if src.Pix[i+3] == 0 {
			continue
		}
		as := float64(src.Pix[i+3]) / 255
		ab := float64(dst.Pix[i+3]) / 255 * (1 - as)
		ao := as + ab
		for k := range 3 {
			dst.Pix[i+k] = uint8(min(255, math.Round((float64(src.Pix[i+k])+float64(dst.Pix[i+k])*ab)/ao)))
		}
		dst.Pix[i+3] = uint8(math.Round(ao * 255))
	}
}

// Fill sets every pixel of l to c, exactly.
func Fill(l *Layer, c color.NRGBA) {
	for i := 0; i < len(l.Image.Pix); i += 4 {
		l.Image.Pix[i], l.Image.Pix[i+1], l.Image.Pix[i+2], l.Image.Pix[i+3] = c.R, c.G, c.B, c.A
	}
}

// Transform replaces every layer with fn of it; the new size, the same for
// all, is checked against the limits.
func (d *Document) Transform(fn func(image.Image) image.Image) error {
	out := make([]*image.NRGBA, len(d.Layers))
	for i, l := range d.Layers {
		out[i] = ToNRGBA(fn(l.Image))
		if i == 0 {
			if err := d.Limits.check(out[0].Bounds().Dx(), out[0].Bounds().Dy()); err != nil {
				return err
			}
		}
	}
	for i, l := range d.Layers {
		l.Image = out[i]
	}
	return nil
}

// Load opens and decodes an image file, within the limits.
func (d *Document) Load(name string) (image.Image, error) {
	f, err := d.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	img, err := Decode(f, d.Limits)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return img, nil
}

// Decode decodes an image, after checking its size against the limits from
// its header, so that a small file cannot claim a huge image (T-2).
func Decode(r io.Reader, l Limits) (image.Image, error) {
	var head bytes.Buffer
	cfg, _, err := image.DecodeConfig(io.TeeReader(r, &head))
	if err != nil {
		return nil, err
	}
	if err := l.check(cfg.Width, cfg.Height); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(io.MultiReader(&head, r))
	return img, err
}

// ToNRGBA gives img as straight-alpha RGBA starting at 0,0, converting it if
// needed.
func ToNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok && n.Rect.Min == (image.Point{}) {
		return n
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, img, b.Min, draw.Src)
	return out
}
