package ops

import "testing"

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
