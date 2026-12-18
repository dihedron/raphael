package ops

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/fontdir"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
	"github.com/gogpu/gg/text"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
)

// fonts are the Go fonts, built in (BSD licence).
var fonts = map[string][]byte{
	"go":             goregular.TTF,
	"go-bold":        gobold.TTF,
	"go-italic":      goitalic.TTF,
	"go-bold-italic": gobolditalic.TTF,
	"go-medium":      gomedium.TTF,
	"go-mono":        gomono.TTF,
	"go-mono-bold":   gomonobold.TTF,
	"go-smallcaps":   gosmallcaps.TTF,
}

// maxFont bounds a font file read into memory.
const maxFont = 32 << 20

// fileLike tells a font file from a family name: a path, or a font's
// extension.
func fileLike(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return strings.ContainsAny(name, `/\`) || ext == ".ttf" || ext == ".otf"
}

// openFont opens a font that is neither loaded nor built in: a file, or a
// family name in the font directories, else a file after all (§4.11).
func openFont(d *document.Document, name string) (io.ReadCloser, error) {
	if !fileLike(name) && d.FindFont != nil {
		r, err := d.FindFont(name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return r, err
		}
	}
	f, err := d.Open(name)
	if err != nil {
		if !fileLike(name) && errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("no font named %q in the font directories, and no such file (raphael fonts lists the names)", name)
		}
		return nil, fmt.Errorf("font: %w", err)
	}
	return f, nil
}

// BuiltinFont tells whether name is one of the built-in Go fonts.
func BuiltinFont(name string) bool { _, ok := fonts[name]; return ok }

// ReadFont reads a font file of at most 32 MiB and checks that it is a font;
// name is for the errors.
func ReadFont(r io.Reader, name string) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxFont+1))
	if err != nil {
		return nil, fmt.Errorf("font %s: %w", name, err)
	}
	if len(data) > maxFont {
		return nil, fmt.Errorf("font %s: larger than %d bytes", name, maxFont)
	}
	src, err := text.NewFontSource(data)
	if err != nil {
		return nil, fmt.Errorf("font %s: %w", name, err)
	}
	_ = src.Close()
	return data, nil
}

// anchors give where the point is on the text: the fraction of its width
// from the left, and of its height from the top (gg's convention).
var anchors = map[string][2]float64{
	"top-left": {0, 0}, "top": {0.5, 0}, "top-right": {1, 0},
	"left": {0, 0.5}, "centre": {0.5, 0.5}, "right": {1, 0.5},
	"bottom-left": {0, 1}, "bottom": {0.5, 1}, "bottom-right": {1, 1},
}

// Text is text as a shape: DRAW text paints it, MASK text cuts with the
// letters.
type Text struct {
	Point       value.Point  `long:"point" description:"Where the text is, as x,y (see --anchor)" required:"true"`
	Text        string       `long:"text" description:"The text" required:"true"`
	Font        string       `long:"font" description:"A font file, a built-in Go font (go, go-bold, go-italic, go-bold-italic, go-medium, go-mono, go-mono-bold, go-smallcaps), a family name in the font directories (\"DejaVu Sans Bold\") or, in a Drawfile, a font loaded with LOAD FONT" default:"go"`
	FontSize    float64      `long:"font-size" description:"The size of the font, in points" default:"12"`
	Size        value.Size   `long:"size" description:"Put the text in a box of this size, width,height, whose top-left corner is the point: --anchor then says where in the box (not with --width)"`
	Anchor      string       `long:"anchor" description:"Which part of the text is at the point, or in the box" choice:"top-left" choice:"top" choice:"top-right" choice:"left" choice:"centre" choice:"right" choice:"bottom-left" choice:"bottom" choice:"bottom-right" default:"top-left"`
	Width       value.Length `long:"width" description:"Wrap the text to this width"`
	Align       string       `long:"align" description:"The alignment of wrapped lines" choice:"left" choice:"centre" choice:"right" default:"left"`
	LineSpacing float64      `long:"line-spacing" description:"The spacing of wrapped lines, in lines" default:"1"`
}

// DrawText writes text.
type DrawText struct {
	Shape   Text
	Fill    value.Paint `long:"fill" description:"The paint of the text: a colour or a gradient (default #000000)"`
	Opacity float64     `long:"opacity" description:"The opacity of the text, from 0 to 1" default:"1"`
	Turn
}

// boxed says whether the text goes in a box: --size 0,0 is no box.
func (o *Text) boxed() bool { return o.Size != (value.Size{}) }

// check refuses a box with a side of 0 or less, and a box with --width.
func (o *Text) check() error {
	if !o.boxed() {
		return nil
	}
	if o.Size.W.V <= 0 || o.Size.H.V <= 0 {
		return errors.New("size: the box needs a width and a height above 0")
	}
	if o.Width != (value.Length{}) {
		return errors.New("size and width together: wrapping inside a box is not supported")
	}
	return nil
}

// Check is run on the checker's layers, before any step draws.
func (o *DrawText) Check(*document.Document) error { return o.Shape.check() }

func (o *Text) face(d *document.Document) (*text.FontSource, error) {
	data, ok := d.Fonts[fontdir.Norm(o.Font)]
	if !ok {
		data, ok = fonts[o.Font]
	}
	if !ok {
		f, err := openFont(d, o.Font)
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		if data, err = ReadFont(f, o.Font); err != nil {
			return nil, err
		}
	}
	src, err := text.NewFontSource(data)
	if err != nil {
		return nil, fmt.Errorf("font %s: %w", o.Font, err)
	}
	return src, nil
}

// Apply writes the text on the top layer.
func (o *DrawText) Apply(d *document.Document) error {
	if err := o.Shape.check(); err != nil {
		return err
	}
	src, err := o.Shape.face(d)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	fill := o.Fill
	if !fill.Set() {
		fill = black
	}
	w, h := d.Size()
	brush := fill.Brush(w, h, o.Opacity)
	if brush == nil {
		return nil
	}
	if fill.Kind == value.Solid {
		return d.Draw(func(dc *gg.Context) error { o.Shape.write(dc, src, w, h, brush, &o.Turn); return nil })
	}
	// gg writes text in a solid colour only: write it white, and use that as
	// the mask through which the gradient fills the canvas
	shape := gg.NewContext(w, h)
	defer func() { _ = shape.Close() }()
	o.Shape.write(shape, src, w, h, gg.Solid(gg.RGBA{R: 1, G: 1, B: 1, A: 1}), &o.Turn)
	mask := gg.NewMaskFromAlpha(shape.Image())
	return d.Draw(func(dc *gg.Context) error {
		dc.SetMask(mask)
		dc.SetFillBrush(brush)
		dc.DrawRectangle(0, 0, float64(w), float64(h))
		return dc.Fill()
	})
}

// write writes the text on dc with brush, turned about the point.
func (o *Text) write(dc *gg.Context, src *text.FontSource, w, h int, brush gg.Brush, t *Turn) {
	x, y := o.Point.Resolve(w, h)
	a := anchors[o.Anchor]
	if o.boxed() { // the anchor is a place in the box: its corner is the point
		bw, bh := o.Size.Resolve(w, h)
		x, y = x+a[0]*bw, y+a[1]*bh
	}
	t.apply(dc, w, h, x, y)
	dc.SetFont(src.Face(o.FontSize))
	dc.SetFillBrush(brush)
	if width := o.Width.Resolve(float64(w)); width > 0 {
		align := map[string]gg.Align{"left": gg.AlignLeft, "centre": gg.AlignCenter, "right": gg.AlignRight}[o.Align]
		dc.DrawStringWrapped(o.Text, x, y, a[0], a[1], width, o.LineSpacing, align)
		return
	}
	for i, line := range strings.Split(o.Text, "\n") {
		dc.DrawStringAnchored(line, x, y+float64(i)*o.FontSize*o.LineSpacing*1.2, a[0], a[1])
	}
}
