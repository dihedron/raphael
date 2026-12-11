package draw

import (
	"image"
	_ "image/png"
	"os"
	"testing"

	"github.com/dihedron/raphael/command/base"
	"github.com/jessevdk/go-flags"
)

func colour(t *testing.T, s string) base.Colour {
	t.Helper()
	var c base.Colour
	if err := c.UnmarshalFlag(s); err != nil {
		t.Fatal(err)
	}
	return c
}

func read(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// nrgba gives the non-premultiplied 8-bit channels of a pixel.
func nrgba(img image.Image, x, y int) [4]int {
	r, g, b, a := img.At(x, y).RGBA()
	if a == 0 {
		return [4]int{}
	}
	return [4]int{int(r * 255 / a), int(g * 255 / a), int(b * 255 / a), int(a >> 8)}
}

func near(got, want [4]int) bool {
	for i := range got {
		if d := got[i] - want[i]; d < -1 || d > 1 {
			return false
		}
	}
	return true
}

func newCanvas(t *testing.T, c string) string {
	t.Helper()
	out := t.TempDir() + "/canvas.png"
	var cmds Commands
	cmds.Canvas.Size = base.Size{X: 8, Y: 8}
	cmds.Canvas.Colour = colour(t, c)
	cmds.Canvas.Output = flags.Filename(out)
	if err := cmds.Canvas.Execute(nil); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCanvasColour(t *testing.T) {
	for _, c := range []struct {
		in   string
		want [4]int
	}{
		{"#336699", [4]int{0x33, 0x66, 0x99, 255}},
		{"#808080", [4]int{128, 128, 128, 255}},
		{"#FF000080", [4]int{255, 0, 0, 128}},
	} {
		if got := nrgba(read(t, newCanvas(t, c.in)), 3, 3); !near(got, c.want) {
			t.Errorf("%s: pixel %v, want %v", c.in, got, c.want)
		}
	}
}

func TestRectangleColour(t *testing.T) {
	in := newCanvas(t, "#FFFFFF")
	out := t.TempDir() + "/rect.png"
	var cmds Commands
	r := &cmds.Rectangle
	r.Input = flags.Filename(in)
	r.Output = flags.Filename(out)
	r.Point = base.Point{X: 2, Y: 2}
	r.Size = base.Point{X: 4, Y: 4}
	r.Colour = colour(t, "#00FF00")
	r.Fill = true
	if err := r.Execute(nil); err != nil {
		t.Fatal(err)
	}
	img := read(t, out)
	if got := nrgba(img, 4, 4); !near(got, [4]int{0, 255, 0, 255}) {
		t.Errorf("inside: %v", got)
	}
	if got := nrgba(img, 0, 0); !near(got, [4]int{255, 255, 255, 255}) {
		t.Errorf("outside: %v", got)
	}
}
