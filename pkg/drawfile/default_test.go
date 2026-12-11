package drawfile

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// AC-16: SET default gives the parameters a DRAW line leaves out.
func TestSetDefault(t *testing.T) {
	font, err := os.ReadFile("../../_test/Economica/Economica-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"e.ttf":          string(font),
		"style.Drawfile": "SET default (font: e.ttf; font-size: 30; fill: #F00)\n",
	}
	draw := func(src string) []byte {
		t.Helper()
		_, prog, err := compileIn(t, files, src+"\nWRITE TO stdout", nil)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		var out bytes.Buffer
		prog.opts.Stdout = &out
		if err := prog.Run(); err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		return out.Bytes()
	}
	const canvas = "FROM scratch (size: 80,40; fill: #FFF)\n"
	want := draw(canvas + "DRAW text (point: 0,0; text: Hi; font: e.ttf; font-size: 30; fill: #F00)")
	for _, src := range []string{
		"SET default (font: e.ttf; font-size: 30; fill: #F00)\n" + canvas + "DRAW text (point: 0,0; text: Hi)",
		canvas + "SET default (font: e.ttf; font-size: 30; fill: #00F)\nSET default (fill: #F00)\nDRAW text (point: 0,0; text: Hi)",
		canvas + "SET default (font: e.ttf; font-size: 12; fill: #F00)\nDRAW text (point: 0,0; text: Hi; font-size: 30)",
		"INCLUDE style.Drawfile\n" + canvas + "DRAW text (point: 0,0; text: Hi)",
	} {
		if !bytes.Equal(draw(src), want) {
			t.Errorf("%q draws differently", src)
		}
	}
	// font does not reach a circle; radius takes a pair for an ellipse
	circle := canvas + "DRAW circle (point: 40,20; radius: 10; fill: #F00)"
	if !bytes.Equal(draw("SET default (font: e.ttf; fill: #F00)\n"+canvas+"DRAW circle (point: 40,20; radius: 10)"), draw(circle)) {
		t.Error("a circle with defaults draws differently")
	}
	if !bytes.Equal(draw(canvas+"SET default (radius: 15,5)\nDRAW ellipse (point: 40,20)"), draw(canvas+"DRAW ellipse (point: 40,20; radius: 15,5)")) {
		t.Error("an ellipse with a default radius draws differently")
	}
	for src, want := range map[string]string{
		"SET default (colur: #F00)":  `2: SET default: "colur" is not a parameter of DRAW, MASK or CROP`,
		"SET default (fill: nope)":   "2: SET default:",
		"SET default":                "SET default (name: value; ...)",
		"SET default x (fill: #F00)": "SET default (name: value; ...)",
	} {
		if _, _, err := compileIn(t, files, canvas+src+"\nWRITE TO a.png", nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
}
