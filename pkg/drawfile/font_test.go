package drawfile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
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
		_, prog, err := compileIn(t, files, src)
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
	byName := draw("load font \"My Font\" from economica.ttf\nNEW LAYER Base (size: 80,40; fill: #FFF)\nDRAW text (point: 0,0; text: Hi; font: My Font; font-size: 30)\nWRITE TO stdout")
	byPath := draw("NEW LAYER Base (size: 80,40; fill: #FFF)\nDRAW text (point: 0,0; text: Hi; font: economica.ttf; font-size: 30)\nWRITE TO stdout")
	if !bytes.Equal(byName, byPath) {
		t.Error("the named font draws differently from its file")
	}
	if bytes.Equal(byName, draw("NEW LAYER Base (size: 80,40; fill: #FFF)\nDRAW text (point: 0,0; text: Hi; font-size: 30)\nWRITE TO stdout")) {
		t.Error("the named font draws as the default font")
	}
	// at the check
	for src, want := range map[string]string{
		"LOAD FONT a FROM economica.ttf\nLOAD FONT a FROM economica.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":                      "2: LOAD FONT: the font a is loaded twice",
		"LOAD FONT go-bold FROM economica.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":                                                "go-bold is a built-in font",
		"LOAD FONT FROM\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":                                                                      `LOAD FONT [<name>] FROM <file>`,
		"LOAD FONT a FROM economica.ttf (size: 1,1)\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":                                          `LOAD FONT [<name>] FROM <file>`,
		"LOAD FONT a economica.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":                                                           "LOAD FONT [<name>] FROM <file>",
		"LOAD FROM economica.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":                                                             "LOAD FONT [<name>] FROM <file>",
		"LOAD FONT \"My Font\" FROM economica.ttf\nLOAD FONT \"my  font\" FROM economica.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png": "the font my  font is loaded twice",
		"NEW LAYER Base (size: 4,4)\nDRAW text (point: 0,0; text: x; font: a)\nLOAD FONT a FROM economica.ttf\nWRITE TO a.png":            "",
	} {
		_, prog, err := compileIn(t, files, src)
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
		"LOAD FONT a FROM bad.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":     "1: LOAD FONT: font bad.ttf",
		"LOAD FONT a FROM missing.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png": "missing.ttf",
		"LOAD FONT a FROM ../x.ttf\nNEW LAYER Base (size: 4,4)\nWRITE TO a.png":    "outside the Drawfile's directory",
	} {
		_, prog, err := compileIn(t, files, src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if err := prog.Run(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
}

// AC-15: a font by its family name, without LOAD, from the fonts directory
// next to the Drawfile or a --font-dir; LOAD FONT without a name.
func TestFontsByName(t *testing.T) {
	regular, err := os.ReadFile("../../_test/Economica/Economica-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	bold, err := os.ReadFile("../../_test/Economica/Economica-Bold.ttf")
	if err != nil {
		t.Fatal(err)
	}
	draw := func(files map[string]string, opts func(*Options), src string) ([]byte, error) {
		t.Helper()
		dir := t.TempDir()
		for name, text := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		instrs, err := Parse(strings.NewReader("NEW LAYER Base (size: 120,40; fill: #FFF)\n" + src + "\nWRITE TO stdout"))
		if err != nil {
			t.Fatal(err)
		}
		o := Options{Dir: dir, Limits: document.DefaultLimits, Args: map[string]string{}}
		if opts != nil {
			opts(&o)
		}
		prog, err := Compile(instrs, o)
		if err != nil {
			return nil, err
		}
		var out bytes.Buffer
		prog.opts.Stdout = &out
		err = prog.Run()
		return out.Bytes(), err
	}
	text := func(font string) string {
		return "DRAW text (point: 0,0; text: Hello; font-size: 30; font: " + font + ")"
	}
	files := map[string]string{"r.ttf": string(regular), "b.ttf": string(bold)}
	want, err := draw(files, nil, text("b.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	wantRegular, err := draw(files, nil, text("r.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("RAPHAEL_FONT_DIRS", "")
	t.Setenv("RAPHAEL_SYSTEM_FONTS", "")
	for what, c := range map[string]struct {
		files map[string]string
		opts  func(*Options)
		src   string
		want  []byte
	}{
		"fonts next to the Drawfile": {map[string]string{"fonts/x/b.ttf": string(bold)}, nil, text("Economica Bold"), want},
		"case and spaces":            {map[string]string{"fonts/b.ttf": string(bold)}, nil, text("economica   BOLD"), want},
		"the regular by its family":  {map[string]string{"fonts/r.ttf": string(regular), "fonts/b.ttf": string(bold)}, nil, text("Economica"), wantRegular},
		"--font-dir": {nil, func(o *Options) {
			d := t.TempDir()
			if err := os.WriteFile(filepath.Join(d, "b.ttf"), bold, 0o600); err != nil {
				t.Fatal(err)
			}
			o.FontDirs = []string{d}
		}, text("Economica Bold"), want},
		"LOAD FONT without a name": {map[string]string{"b.ttf": string(bold)}, nil, "LOAD FONT FROM b.ttf\n" + text("economica bold"), want},
		"a loaded name wins":       {map[string]string{"fonts/r.ttf": string(regular), "b.ttf": string(bold)}, nil, "LOAD FONT Economica FROM b.ttf\n" + text("Economica"), want},
	} {
		got, err := draw(c.files, c.opts, c.src)
		if err != nil {
			t.Errorf("%s: %v", what, err)
		} else if !bytes.Equal(got, c.want) {
			t.Errorf("%s: a different image", what)
		}
	}
	if _, err := draw(nil, nil, text("Helvetica")); err == nil || !strings.Contains(err.Error(), `no font named "Helvetica"`) {
		t.Errorf("an unknown font: %v", err)
	}
	if _, err := draw(map[string]string{"b.ttf": string(bold)}, nil, "LOAD FONT FROM b.ttf\nLOAD FONT FROM b.ttf"); err == nil || !strings.Contains(err.Error(), "loaded twice") {
		t.Errorf("a font loaded twice without a name: %v", err)
	}
	if _, err := draw(map[string]string{"x.ttf": "not a font"}, nil, "LOAD FONT FROM x.ttf"); err == nil || !strings.Contains(err.Error(), "x.ttf") {
		t.Errorf("a bad file: %v", err)
	}
}

// AC-5: a box with a side of 0 or less is refused at the check, with its line.
func TestTextBoxCheck(t *testing.T) {
	for src, want := range map[string]string{
		"NEW LAYER Base (size: 40,40)\nDRAW text (point: 0,0; size: 0,10; text: Hi)\nWRITE TO a.png":             "2: DRAW text",
		"NEW LAYER Base (size: 40,40)\nMASK text (point: 0,0; size: -5,10; text: Hi)\nWRITE TO a.png":            "2: MASK text",
		"NEW LAYER Base (size: 40,40)\nDRAW text (point: 0,0; size: 20,20; width: 10; text: Hi)\nWRITE TO a.png": "2: DRAW text",
	} {
		_, _, err := compileIn(t, nil, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error with %q", src, err, want)
		}
	}
}
