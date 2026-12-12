package ops

import (
	"image/color"
	"testing"
)

// B-9: a half-transparent colour is kept exactly by a fill, and pixels a
// step does not draw on are not changed by it, however many steps run.
func TestNoDrift(t *testing.T) {
	want := color.NRGBA{0x33, 0x66, 0xFF, 0x80}
	d := canvas(t, "--size=40,20", "--fill=#3366FF80")
	if got := at(d, 1, 1); got != want {
		t.Fatalf("canvas: %v, want %v", got, want)
	}
	for range 10 {
		if err := run(t, d, &DrawCircle{}, "--point=30,10", "--radius=5", "--fill=#FF000040"); err != nil {
			t.Fatal(err)
		}
	}
	for range 10 {
		if err := run(t, d, &ExtendImage{}, "--border=1", "--fill=#00FF0080"); err != nil {
			t.Fatal(err)
		}
	}
	if got := at(d, 11, 11); got != want {
		t.Errorf("after 10 circles and extends: %v, want %v", got, want)
	}
	if got := at(d, 0, 0); got != (color.NRGBA{0, 0xFF, 0, 0x80}) {
		t.Errorf("the border: %v", got)
	}
	// half-transparent over half-transparent, the W3C source-over: the red
	// at alpha 1/4 over the canvas ten times (computed by hand)
	if got := at(d, 40, 20); !near(got, color.NRGBA{249, 3, 7, 248}, 2) {
		t.Errorf("the circle: %v", got)
	}
	l := &NewLayer{Name: "B"}
	parse(t, l, "--fill=#3366FF80")
	if err := l.Apply(d); err != nil {
		t.Fatal(err)
	}
	if got := d.Active().Image.NRGBAAt(3, 3); got != want {
		t.Errorf("NEW LAYER: %v, want %v", got, want)
	}
}
