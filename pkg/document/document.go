// Package document is an image as raphael edits it: a canvas size and a
// stack of layers, merged with blend modes.
package document

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"  // decoder
	_ "image/jpeg" // decoder
	_ "image/png"  // decoder
	"io"
	"os"

	"github.com/gogpu/gg"
	_ "golang.org/x/image/bmp" // decoder
)

// Limits bound the memory a document may take (T-2).
type Limits struct {
	MaxPixels int64 // of the canvas, and of an image before it is decoded
	MaxLayers int   // the base layer included
}

// DefaultLimits are 100 megapixels and 32 layers.
var DefaultLimits = Limits{MaxPixels: 100_000_000, MaxLayers: 32}

// Layer is a canvas-sized image with the way it merges onto the one below.
type Layer struct {
	Name    string
	Image   *image.NRGBA
	Opacity float64
	Blend   Blend
}

// Document is a stack of layers of one size; Layers[0] is the base.
type Document struct {
	Layers []*Layer
	Limits Limits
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

// New gives a document with a transparent base layer of w by h.
func New(w, h int, l Limits) (*Document, error) {
	if err := l.check(w, h); err != nil {
		return nil, err
	}
	return &Document{
		Layers: []*Layer{{Name: "base", Image: image.NewNRGBA(image.Rect(0, 0, w, h)), Opacity: 1, Blend: "normal"}},
		Limits: l,
		Open:   func(name string) (io.ReadCloser, error) { return os.Open(name) }, //nolint:gosec // the user's own path; callers confine it (T-1)
	}, nil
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

// Top gives the layer that is drawn on.
func (d *Document) Top() *Layer { return d.Layers[len(d.Layers)-1] }

// Push adds a transparent layer on top.
func (d *Document) Push(name string, opacity float64, blend Blend) (*Layer, error) {
	if len(d.Layers) >= d.Limits.MaxLayers {
		return nil, fmt.Errorf("more than the limit of %d layers", d.Limits.MaxLayers)
	}
	w, h := d.Size()
	l := &Layer{Name: name, Image: image.NewNRGBA(image.Rect(0, 0, w, h)), Opacity: opacity, Blend: blend}
	d.Layers = append(d.Layers, l)
	return l, nil
}

// Merge composites the top layer onto the one below; the result keeps the
// name, opacity and blend mode of the lower layer.
func (d *Document) Merge() error {
	if len(d.Layers) < 2 {
		return errors.New("no layer to merge: only the base is left")
	}
	top := d.Top()
	d.Layers = d.Layers[:len(d.Layers)-1]
	composite(d.Top().Image, top.Image, top.Opacity, top.Blend)
	return nil
}

// Duplicate pushes a copy of the top layer, with its own settings.
func (d *Document) Duplicate(name string, opacity float64, blend Blend) error {
	src := d.Top().Image
	l, err := d.Push(name, opacity, blend)
	if err == nil {
		copy(l.Image.Pix, src.Pix)
	}
	return err
}

// above checks that n layers above the base are there to act on.
func (d *Document) above(n int, what string) error {
	if n < 1 || len(d.Layers)-1 < n {
		return fmt.Errorf("%s needs %d layers above the base: there are %d", what, n, len(d.Layers)-1)
	}
	return nil
}

// Lower moves the top layer down n places; the layer that was below it is
// now the top.
func (d *Document) Lower(n int) error {
	if n < 1 {
		return errors.New("the steps are at least 1")
	}
	if err := d.above(n+1, "lowering"); err != nil {
		return err
	}
	top := len(d.Layers) - 1
	l := d.Layers[top]
	copy(d.Layers[top-n+1:], d.Layers[top-n:top])
	d.Layers[top-n] = l
	return nil
}

// Raise moves the layer n places below the top to the top: Lower(n) undone.
func (d *Document) Raise(n int) error {
	if n < 1 {
		return errors.New("the steps are at least 1")
	}
	if err := d.above(n+1, "raising"); err != nil {
		return err
	}
	top := len(d.Layers) - 1
	l := d.Layers[top-n]
	copy(d.Layers[top-n:top], d.Layers[top-n+1:])
	d.Layers[top] = l
	return nil
}

// Drop discards the top layer.
func (d *Document) Drop() error {
	if err := d.above(1, "dropping"); err != nil {
		return err
	}
	d.Layers = d.Layers[:len(d.Layers)-1]
	return nil
}

// Unmerged gives the names of the layers above the base.
func (d *Document) Unmerged() []string {
	var names []string
	for _, l := range d.Layers[1:] {
		names = append(names, l.Name)
	}
	return names
}

// Flatten gives the image of all the layers merged, without changing the
// document.
func (d *Document) Flatten() *image.NRGBA {
	out := image.NewNRGBA(d.Layers[0].Image.Bounds())
	copy(out.Pix, d.Layers[0].Image.Pix)
	for _, l := range d.Layers[1:] {
		composite(out, l.Image, l.Opacity, l.Blend)
	}
	return out
}

// Draw runs fn with a gg context over the top layer, then keeps what it drew.
func (d *Document) Draw(fn func(dc *gg.Context) error) error {
	top := d.Top()
	dc := gg.NewContextForImage(top.Image)
	defer func() { _ = dc.Close() }()
	if err := fn(dc); err != nil {
		return err
	}
	top.Image = ToNRGBA(dc.Image())
	return nil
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
