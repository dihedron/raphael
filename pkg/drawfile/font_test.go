package drawfile

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// AC-14: a font loaded under a name draws as the same font by its path.
func TestLoadFont(t *testing.T) {
	font, err := os.ReadFile("../../_test/Economica/Economica-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"economica.ttf": string(font), "bad.ttf": "not a font"}
	draw := func(src string) []byte {
		t.Helper()
		_, prog, err := compileIn(t, files, src, nil)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		prog.opts.Stdout = &out
		if err := prog.Run(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	byName := draw("load \"My Font\" from economica.ttf\nFROM scratch (size: 80,40; fill: #FFF)\nDRAW text (point: 0,0; text: Hi; font: My Font; font-size: 30)\nWRITE TO stdout")
	byPath := draw("FROM scratch (size: 80,40; fill: #FFF)\nDRAW text (point: 0,0; text: Hi; font: economica.ttf; font-size: 30)\nWRITE TO stdout")
	if !bytes.Equal(byName, byPath) {
		t.Error("the named font draws differently from its file")
	}
	if bytes.Equal(byName, draw("FROM scratch (size: 80,40; fill: #FFF)\nDRAW text (point: 0,0; text: Hi; font-size: 30)\nWRITE TO stdout")) {
		t.Error("the named font draws as the default font")
	}
	// at the check
	for src, want := range map[string]string{
		"LOAD a FROM economica.ttf\nLOAD a FROM economica.ttf\nFROM scratch (size: 4,4)\nWRITE TO a.png":                "2: LOAD a FROM economica.ttf: the font a is loaded twice",
		"LOAD go-bold FROM economica.ttf\nFROM scratch (size: 4,4)\nWRITE TO a.png":                                     "go-bold is a built-in font",
		"LOAD a FROM\nFROM scratch (size: 4,4)\nWRITE TO a.png":                                                         `LOAD "name" FROM <file>`,
		"LOAD a FROM economica.ttf (size: 1,1)\nFROM scratch (size: 4,4)\nWRITE TO a.png":                               `LOAD "name" FROM <file>`,
		"LOAD \"\" FROM economica.ttf\nFROM scratch (size: 4,4)\nWRITE TO a.png":                                        "a font name",
		"FROM scratch (size: 4,4)\nDRAW text (point: 0,0; text: x; font: a)\nLOAD a FROM economica.ttf\nWRITE TO a.png": "",
	} {
		_, prog, err := compileIn(t, files, src, nil)
		if want == "" {
			// a font is used before it is loaded: the name is a path then, and the run fails on it
			if err != nil {
				t.Errorf("%q: %v", src, err)
			} else if err := prog.Run(); err == nil || !strings.Contains(err.Error(), "font") {
				t.Errorf("%q ran: %v", src, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
	// at the run
	for src, want := range map[string]string{
		"LOAD a FROM bad.ttf\nFROM scratch (size: 4,4)\nWRITE TO a.png":     "1: LOAD a FROM bad.ttf: font bad.ttf",
		"LOAD a FROM missing.ttf\nFROM scratch (size: 4,4)\nWRITE TO a.png": "missing.ttf",
		"LOAD a FROM ../x.ttf\nFROM scratch (size: 4,4)\nWRITE TO a.png":    "outside the Drawfile's directory",
	} {
		_, prog, err := compileIn(t, files, src, nil)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if err := prog.Run(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
}
