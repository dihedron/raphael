package ops

import (
	"bytes"
	"fmt"
	"image"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

// TestTextPaint: a colour and a gradient both reach the letters.
func TestTextPaint(t *testing.T) {
	for _, fill := range []string{"#00F", "linear 0,0 200,0 #F00@0 #00F@1"} {
		d := canvas(t, "--size=200,60", "--fill=#FFF")
		if err := run(t, d, &DrawText{}, "--point=0,0", "--text=MMMMMMMMMMMM", "--font-size=50", "--font=go-bold", "--fill="+fill); err != nil {
			t.Fatal(err)
		}
		img := d.Flatten()
		var reds, blues int
		for y := 0; y < 60; y++ {
			for x := 0; x < 200; x++ {
				c := img.NRGBAAt(x, y)
				if c.B > 200 && c.R < 60 {
					blues++
				}
				if c.R > 200 && c.B < 60 && c.G < 60 {
					reds++
				}
			}
		}
		if blues == 0 || (fill != "#00F") != (reds > 0) {
			t.Errorf("%s: %d blue and %d red pixels", fill, blues, reds)
		}
	}
}

// textImage draws text on a white canvas with the given arguments and gives
// the image and the bounding box of the ink.
func textImage(t *testing.T, w, h int, args ...string) (*document.Document, image.Rectangle) {
	t.Helper()
	d := canvas(t, fmt.Sprintf("--size=%d,%d", w, h), "--fill=#FFF")
	args = append([]string{"--text=HHH", "--font=go-bold", "--font-size=20"}, args...)
	if err := run(t, d, &DrawText{}, args...); err != nil {
		t.Fatal(err)
	}
	img := d.Flatten()
	box := image.Rectangle{Min: image.Point{X: w, Y: h}}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.NRGBAAt(x, y).R < 128 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return d, box
}

func samePixels(a, b *document.Document) bool {
	return bytes.Equal(a.Flatten().Pix, b.Flatten().Pix)
}

// AC-2: with --size, --anchor places the text in the box, as the same anchor
// does at the matching point.
func TestTextBox(t *testing.T) {
	for _, c := range []struct{ anchor, point, box string }{
		{"top-left", "20,10", "20,10"},
		{"top", "70,10", "20,10"},
		{"bottom-right", "120,50", "20,10"},
		{"centre", "70,30", "20,10"},
	} {
		want, _ := textImage(t, 200, 100, "--anchor="+c.anchor, "--point="+c.point)
		got, _ := textImage(t, 200, 100, "--anchor="+c.anchor, "--point="+c.box, "--size=100,40")
		if !samePixels(want, got) {
			t.Errorf("anchor %s: the text in the box differs from the text at %s", c.anchor, c.point)
		}
	}
}

// AC-1, AC-3: without --size nothing changes; centred, the gaps are even.
func TestTextBoxCentred(t *testing.T) {
	a, _ := textImage(t, 200, 100, "--point=20,10")
	b, _ := textImage(t, 200, 100, "--point=20,10", "--size=0,0")
	if !samePixels(a, b) {
		t.Error("--size=0,0 changes the text")
	}
	_, box := textImage(t, 200, 100, "--point=20,10", "--size=160,60", "--anchor=centre")
	if l, r := box.Min.X-20, 180-box.Max.X; l-r > 2 || r-l > 2 {
		t.Errorf("gaps %d left and %d right, want them within 2", l, r)
	}
	if tp, bt := box.Min.Y-10, 70-box.Max.Y; tp-bt > 6 || bt-tp > 6 { // the descent, a fifth of the size
		t.Errorf("gaps %d top and %d bottom, want them within the descent", tp, bt)
	}
}

// AC-4: a text wider than the box overflows on both sides alike.
func TestTextBoxOverflow(t *testing.T) {
	_, box := textImage(t, 300, 100, "--point=130,10", "--size=40,40", "--anchor=top", "--font-size=60")
	if box.Dx() <= 40 {
		t.Fatalf("the text is %d wide, want it wider than the box", box.Dx())
	}
	if c := (box.Min.X + box.Max.X) / 2; c < 148 || c > 152 {
		t.Errorf("the ink is centred at %d, want 150", c)
	}
}

// AC-5: a box with a side of 0 or less, or with --width, is an error.
func TestTextBoxErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--size=0,10"}, {"--size=-5,10"}, {"--size=10,0"}, {"--size=40,40", "--width=30"},
	} {
		d := canvas(t, "--size=100,100", "--fill=#FFF")
		all := append([]string{"--point=0,0", "--text=Hi"}, args...)
		if err := run(t, d, &DrawText{}, all...); err == nil {
			t.Errorf("%v: no error", args)
		}
		var m MaskText
		parse(t, &m, all...)
		if err := m.Check(d); err == nil {
			t.Errorf("%v: no error at the check", args)
		}
		var c CropText
		parse(t, &c, all...)
		if err := c.Check(d); err == nil {
			t.Errorf("%v: no error at the check of CROP", args)
		}
	}
	var r MaskRectangle
	parse(t, &r, "--point=0,0", "--size=10,10")
	if err := r.Check(canvas(t, "--size=20,20")); err != nil {
		t.Errorf("a rectangle has nothing to check: %v", err)
	}
}
