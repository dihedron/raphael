package ops

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"math/rand/v2"

	"github.com/anthonynsimon/bild/adjust"
	"github.com/anthonynsimon/bild/effect"
	"github.com/anthonynsimon/bild/segment"
	"github.com/dihedron/raphael/pkg/blur"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
)

// convolve runs a filter that mixes neighbouring pixels on the top layer,
// premultiplied, so that a transparent neighbour does not darken an edge
// (ADR-4, AC-6).
func convolve(d *document.Document, fn func(image.Image) *image.RGBA) {
	src := d.Active().Image
	pre := image.NewRGBA(src.Rect)
	draw.Draw(pre, pre.Rect, src, image.Point{}, draw.Src)
	d.Active().Image = document.ToNRGBA(fn(pre))
}

// recolour runs a filter that changes each pixel's colour on its own, on
// straight colours: the filter sees the layer as opaque, and the alpha is put
// back after (ADR-4).
func recolour(d *document.Document, fn func(image.Image) *image.RGBA) {
	img := d.Active().Image
	opaque := &image.RGBA{Pix: make([]uint8, len(img.Pix)), Stride: img.Stride, Rect: img.Rect}
	copy(opaque.Pix, img.Pix)
	for i := 3; i < len(opaque.Pix); i += 4 {
		opaque.Pix[i] = 255
	}
	out := fn(opaque)
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:i+3], out.Pix[i:i+3])
	}
}

// Blur blurs the top layer: APPLY blur.
type Blur struct {
	Radius value.Length `long:"radius" description:"The size of the blur: a Gaussian of sigma √(2×radius), so 8 is a sigma of 4, 250 of about 22 and 1000 of about 45 (at most 1000 pixels)" required:"true"`
}

// Apply blurs.
func (o *Blur) Apply(d *document.Document) error {
	r, err := blurRadius(d, o.Radius, maxBlur)
	if r > 0 {
		convolve(d, func(img image.Image) *image.RGBA { return blur.Gaussian(img.(*image.RGBA), r) }) // convolve passes an *image.RGBA
	}
	return err
}

func blurRadius(d *document.Document, l value.Length, limit int) (float64, error) {
	r := l.Resolve(shorter(d))
	if r < 0 || r > float64(limit) {
		return 0, fmt.Errorf("a radius from 0 to %d pixels", limit)
	}
	return r, nil
}

// Sharpen sharpens the top layer: APPLY sharpen.
type Sharpen struct{}

// Apply sharpens.
func (o *Sharpen) Apply(d *document.Document) error { convolve(d, effect.Sharpen); return nil }

// Unsharp sharpens the top layer with an unsharp mask: APPLY unsharp.
type Unsharp struct {
	Radius value.Length `long:"radius" description:"The size of the mask's blur: a Gaussian of sigma √(10×radius) (at most 250 pixels)" default:"1"`
	Amount float64      `long:"amount" description:"How much to sharpen" default:"1"`
}

// Apply sharpens.
func (o *Unsharp) Apply(d *document.Document) error {
	r, err := blurRadius(d, o.Radius, maxUnsharp)
	if err == nil {
		convolve(d, func(img image.Image) *image.RGBA { return blur.Unsharp(img.(*image.RGBA), r, o.Amount) })
	}
	return err
}

// Emboss embosses the top layer: APPLY emboss.
type Emboss struct{}

// Apply embosses.
func (o *Emboss) Apply(d *document.Document) error { convolve(d, effect.Emboss); return nil }

// Edges keeps the edges of the top layer: APPLY edges.
type Edges struct{}

// Apply finds the edges.
func (o *Edges) Apply(d *document.Document) error {
	convolve(d, func(img image.Image) *image.RGBA { return effect.EdgeDetection(img, 1) })
	return nil
}

// Adjust is a filter with an amount from -1 to 1.
type Adjust struct {
	Amount float64 `long:"amount" description:"How much, from -1 to 1" required:"true"`
}

func (o *Adjust) run(d *document.Document, fn func(image.Image, float64) *image.RGBA) error {
	if o.Amount < -1 || o.Amount > 1 {
		return errors.New("the amount is from -1 to 1")
	}
	recolour(d, func(img image.Image) *image.RGBA { return fn(img, o.Amount) })
	return nil
}

// Brightness changes the brightness of the top layer: APPLY brightness.
type Brightness struct{ Adjust }

// Apply changes the brightness.
func (o *Brightness) Apply(d *document.Document) error { return o.run(d, adjust.Brightness) }

// Contrast changes the contrast of the top layer: APPLY contrast.
type Contrast struct{ Adjust }

// Apply changes the contrast.
func (o *Contrast) Apply(d *document.Document) error { return o.run(d, adjust.Contrast) }

// Saturation changes the saturation of the top layer: APPLY saturation.
type Saturation struct{ Adjust }

// Apply changes the saturation.
func (o *Saturation) Apply(d *document.Document) error { return o.run(d, adjust.Saturation) }

// Hue turns the hues of the top layer: APPLY hue.
type Hue struct {
	Angle int `long:"angle" description:"The angle to turn the hues by, in degrees" required:"true"`
}

// Apply turns the hues.
func (o *Hue) Apply(d *document.Document) error {
	recolour(d, func(img image.Image) *image.RGBA { return adjust.Hue(img, o.Angle) })
	return nil
}

// Gamma corrects the gamma of the top layer: APPLY gamma.
type Gamma struct {
	Amount float64 `long:"amount" description:"The gamma, more than 0: below 1 darkens, above 1 lightens" required:"true"`
}

// Apply corrects the gamma.
func (o *Gamma) Apply(d *document.Document) error {
	if o.Amount <= 0 {
		return errors.New("the gamma is more than 0")
	}
	recolour(d, func(img image.Image) *image.RGBA { return adjust.Gamma(img, o.Amount) })
	return nil
}

// Grayscale turns the top layer grey: APPLY grayscale.
type Grayscale struct{}

// Apply turns grey.
func (o *Grayscale) Apply(d *document.Document) error { recolour(d, effect.Grayscale); return nil }

// Sepia tones the top layer: APPLY sepia.
type Sepia struct{}

// Apply tones.
func (o *Sepia) Apply(d *document.Document) error { recolour(d, effect.Sepia); return nil }

// Invert inverts the colours of the top layer: APPLY invert.
type Invert struct{}

// Apply inverts.
func (o *Invert) Apply(d *document.Document) error { recolour(d, effect.Invert); return nil }

// Threshold turns the top layer black and white: APPLY threshold.
type Threshold struct {
	Level int `long:"level" description:"The brightness from which a pixel is white, from 0 to 255" default:"128"`
}

// Apply thresholds.
func (o *Threshold) Apply(d *document.Document) error {
	if o.Level < 0 || o.Level > 255 {
		return errors.New("the level is from 0 to 255")
	}
	recolour(d, func(img image.Image) *image.RGBA {
		g := segment.Threshold(img, uint8(o.Level)) //nolint:gosec // checked: 0 to 255
		out := image.NewRGBA(g.Rect)
		draw.Draw(out, out.Rect, g, g.Rect.Min, draw.Src)
		return out
	})
	return nil
}

// Noise adds noise to the top layer: APPLY noise. The same seed gives the
// same noise.
type Noise struct {
	Amount     float64 `long:"amount" description:"How much noise, from 0 to 1" default:"0.1"`
	Monochrome bool    `long:"monochrome" description:"The same noise on the three channels"`
	Seed       uint64  `long:"seed" description:"The seed of the noise" default:"1"`
}

// Apply adds noise.
func (o *Noise) Apply(d *document.Document) error {
	if o.Amount < 0 || o.Amount > 1 {
		return errors.New("the amount is from 0 to 1")
	}
	rnd := rand.New(rand.NewPCG(o.Seed, o.Seed)) //nolint:gosec // reproducible noise, not a secret
	img := d.Active().Image
	for i := 0; i < len(img.Pix); i += 4 {
		n := (rnd.Float64()*2 - 1) * o.Amount * 255
		for c := range 3 {
			if c > 0 && !o.Monochrome {
				n = (rnd.Float64()*2 - 1) * o.Amount * 255
			}
			img.Pix[i+c] = uint8(math.Round(math.Max(0, math.Min(255, float64(img.Pix[i+c])+n))))
		}
	}
	return nil
}

// Tint mixes a colour into the top layer: APPLY tint.
type Tint struct {
	Fill   value.Colour `long:"fill" description:"The colour to mix in" required:"true"`
	Amount float64      `long:"amount" description:"How much, from 0 to 1 (times the colour's alpha)" default:"0.5"`
}

// Apply tints.
func (o *Tint) Apply(d *document.Document) error {
	if o.Amount < 0 || o.Amount > 1 {
		return errors.New("the amount is from 0 to 1")
	}
	a := o.Amount * o.Fill.A
	c := [3]float64{o.Fill.R * 255, o.Fill.G * 255, o.Fill.B * 255}
	img := d.Active().Image
	for i := 0; i < len(img.Pix); i += 4 {
		for k := range 3 {
			img.Pix[i+k] = uint8(math.Round(float64(img.Pix[i+k])*(1-a) + c[k]*a))
		}
	}
	return nil
}

// Shadow draws a blurred, coloured copy of the top layer's shape under it:
// APPLY shadow.
type Shadow struct {
	Offset value.Point  `long:"offset" description:"Where the shadow falls, as dx,dy" default:"4,4"`
	Radius value.Length `long:"radius" description:"The blur of the shadow, as the radius of blur: a Gaussian of sigma √(2×radius) (at most 1000 pixels)" default:"4"`
	Fill   value.Colour `long:"fill" description:"The colour of the shadow" default:"#00000080"`
}

// Apply draws the shadow.
func (o *Shadow) Apply(d *document.Document) error {
	r, err := blurRadius(d, o.Radius, maxBlur)
	if err != nil {
		return err
	}
	w, h := d.Size()
	dx, dy := o.Offset.Resolve(w, h)
	top := d.Active().Image
	shadow := image.NewNRGBA(top.Rect)
	c := [4]uint8{uint8(math.Round(o.Fill.R * 255)), uint8(math.Round(o.Fill.G * 255)), uint8(math.Round(o.Fill.B * 255))}
	ox, oy := int(math.Round(dx)), int(math.Round(dy))
	for y := range h {
		for x := range w {
			sx, sy := x-ox, y-oy
			if sx < 0 || sy < 0 || sx >= w || sy >= h {
				continue
			}
			i := shadow.PixOffset(x, y)
			copy(shadow.Pix[i:i+3], c[:3])
			shadow.Pix[i+3] = uint8(math.Round(float64(top.Pix[top.PixOffset(sx, sy)+3]) * o.Fill.A))
		}
	}
	var under image.Image = shadow
	if r > 0 {
		pre := image.NewRGBA(shadow.Rect)
		draw.Draw(pre, pre.Rect, shadow, image.Point{}, draw.Src)
		under = blur.Gaussian(pre, r)
	}
	out := document.ToNRGBA(under)
	draw.Draw(out, out.Rect, top, image.Point{}, draw.Over)
	d.Active().Image = out
	return nil
}
