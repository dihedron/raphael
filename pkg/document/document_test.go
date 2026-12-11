package document

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/gogpu/gg"
)

func hex(s string) color.NRGBA {
	c, err := gg.ParseHex(s)
	if err != nil {
		panic(err)
	}
	b := func(v float64) uint8 { return uint8(math.Round(v * 255)) }
	return color.NRGBA{b(c.R), b(c.G), b(c.B), b(c.A)}
}

func filled(c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

func close1(a, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) <= 1 && int(y)-int(x) <= 1 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

// TestBlend checks each mode against values computed by hand from the W3C
// Compositing and Blending formulas (and Photoshop's, for the modes it adds).
func TestBlend(t *testing.T) {
	for _, c := range []struct {
		mode              Blend
		layer, base, want string
		opacity           float64
	}{
		{"normal", "#FF0000", "#FFFFFF", "#FF8080", 0.5},
		{"normal", "#FF0000", "#00000000", "#FF0000", 1},
		{"normal", "#FF000080", "#00000000", "#FF000080", 1},
		{"multiply", "#808080", "#FF0000", "#800000", 1},
		{"screen", "#808080", "#FF0000", "#FF8080", 1},
		{"overlay", "#808080", "#FF0000", "#FF0000", 1},
		{"darken", "#808080", "#FF0000", "#800000", 1},
		{"lighten", "#808080", "#FF0000", "#FF8080", 1},
		{"colour-dodge", "#808080", "#404040", "#818181", 1},
		{"colour-burn", "#808080", "#C0C0C0", "#818181", 1},
		{"hard-light", "#FF0000", "#808080", "#FF0000", 1},
		{"soft-light", "#FFFFFF", "#404040", "#808080", 1},
		{"difference", "#FFFFFF", "#336699", "#CC9966", 1},
		{"exclusion", "#FFFFFF", "#336699", "#CC9966", 1},
		{"linear-burn", "#808080", "#808080", "#010101", 1},
		{"add", "#808080", "#808080", "#FFFFFF", 1},
		{"linear-light", "#FF0000", "#808080", "#FF0000", 1},
		{"vivid-light", "#FFFFFF", "#808080", "#FFFFFF", 1},
		{"pin-light", "#000000", "#808080", "#000000", 1},
		{"subtract", "#808080", "#FF0000", "#7F0000", 1},
		{"divide", "#FFFFFF", "#808080", "#808080", 1},
		{"hue", "#0000FF", "#808080", "#808080", 1},
		{"saturation", "#FF0000", "#808080", "#808080", 1},
		{"colour", "#FF0000", "#808080", "#FF4A4A", 1},
		{"luminosity", "#FFFFFF", "#FF0000", "#FFFFFF", 1},
		{"erase", "#000000", "#FF0000", "#00000000", 1},
		{"erase", "#000000", "#FF0000", "#FF000080", 0.5},
		{"inside", "#00FF00", "#00000000", "#00000000", 1},
		{"inside", "#00FF00", "#FF0000", "#00FF00", 1},
	} {
		d := &Document{Layers: []*Layer{
			{Image: filled(hex(c.base)), Opacity: 1, Blend: "normal"},
			{Image: filled(hex(c.layer)), Opacity: c.opacity, Blend: c.mode},
		}, Limits: DefaultLimits}
		if err := d.Merge(); err != nil {
			t.Fatal(err)
		}
		got := d.Top().Image.NRGBAAt(1, 1)
		if want := hex(c.want); !close1(got, want) && (got.A != 0 || want.A != 0) {
			t.Errorf("%s of %s over %s at %v: %v, want %v", c.mode, c.layer, c.base, c.opacity, got, want)
		}
	}
}

func TestBlendNames(t *testing.T) {
	var b Blend
	if err := b.UnmarshalFlag("colour-dodge"); err != nil {
		t.Error(err)
	}
	if b.UnmarshalFlag("color-dodge") == nil {
		t.Error("an unknown mode was accepted")
	}
	if len(Blends()) != 25 {
		t.Errorf("%d modes", len(Blends()))
	}
}

func TestStack(t *testing.T) {
	d, err := New(4, 3, Limits{MaxPixels: 100, MaxLayers: 2})
	if err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 4 || h != 3 {
		t.Errorf("size %dx%d", w, h)
	}
	if d.Merge() == nil {
		t.Error("the base layer was merged")
	}
	if _, err := d.Push("a", 1, "normal"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Push("b", 1, "normal"); err == nil {
		t.Error("the layer limit was not applied")
	}
	if got := d.Unmerged(); len(got) != 1 || got[0] != "a" {
		t.Errorf("unmerged %v", got)
	}
	if err := d.Draw(func(dc *gg.Context) error {
		dc.SetRGBA(0, 0, 1, 1)
		dc.DrawRectangle(0, 0, 2, 3)
		return dc.Fill()
	}); err != nil {
		t.Fatal(err)
	}
	flat := d.Flatten()
	if got := flat.NRGBAAt(0, 0); got != (color.NRGBA{0, 0, 255, 255}) {
		t.Errorf("drawn pixel %v", got)
	}
	if got := flat.NRGBAAt(3, 0); got.A != 0 {
		t.Errorf("undrawn pixel %v", got)
	}
	if len(d.Layers) != 2 {
		t.Error("Flatten changed the stack")
	}
	if _, err := New(20, 20, Limits{MaxPixels: 100, MaxLayers: 2}); err == nil {
		t.Error("the pixel limit was not applied")
	}
	if _, err := New(0, 20, DefaultLimits); err == nil {
		t.Error("an empty canvas was accepted")
	}
}

func TestTransform(t *testing.T) {
	d, _ := New(4, 3, Limits{MaxPixels: 20, MaxLayers: 4})
	_, _ = d.Push("a", 1, "normal")
	if err := d.Transform(func(img image.Image) image.Image {
		return image.NewNRGBA(image.Rect(0, 0, 2, 2))
	}); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 2 || h != 2 || d.Layers[1].Image.Bounds().Dx() != 2 {
		t.Errorf("size %dx%d", w, h)
	}
	if err := d.Transform(func(img image.Image) image.Image {
		return image.NewNRGBA(image.Rect(0, 0, 5, 5))
	}); err == nil {
		t.Error("the pixel limit was not applied")
	}
}

func TestDecode(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 30, 30))); err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(bytes.NewReader(buf.Bytes()), Limits{MaxPixels: 1000}); err != nil {
		t.Error(err)
	}
	_, err := Decode(bytes.NewReader(buf.Bytes()), Limits{MaxPixels: 100})
	if err == nil || !strings.Contains(err.Error(), "pixels") {
		t.Errorf("limit: %v", err)
	}
	if _, err := Decode(strings.NewReader("not an image"), DefaultLimits); err == nil {
		t.Error("garbage decoded")
	}
}
