package document

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// D-20: TIFF and WebP are written and read back without loss, alpha too.
func TestEncodeLossless(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	src.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 255})
	src.SetNRGBA(1, 0, color.NRGBA{10, 200, 30, 128})
	src.SetNRGBA(2, 1, color.NRGBA{0, 0, 255, 255})
	for _, name := range []string{"a.tif", "a.TIFF", "a.webp"} {
		format, err := FormatOf(name)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := Encode(&b, src, format, 90); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		img, got, err := image.Decode(&b)
		if err != nil || got != format {
			t.Fatalf("%s: read as %q: %v", name, got, err)
		}
		for y := range 2 {
			for x := range 3 {
				want := src.NRGBAAt(x, y)
				if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c != want && (want.A != 0 || c.A != 0) {
					t.Errorf("%s %d,%d: %v, want %v", name, x, y, c, want)
				}
			}
		}
	}
	if _, err := FormatOf("a.xcf"); err == nil {
		t.Error("an unknown extension was accepted")
	}
}
