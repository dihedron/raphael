package drawfile

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

func TestParse(t *testing.T) {
	src := `# a comment
ARG name="Hello \"you\""
FROM scratch (size: 80,40; fill: #F4F1EA)
  # an indented comment
DRAW rectangle (point: 10%,10%;
    size: 20,20 ; fill: #112233AA;)
DRAW text (text: "a; b)"; point: 0,0)
merge
WRITE TO "out file.png"
WRITE TO stdout ()
`
	got, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []Instruction{
		{Line: 2, Keyword: "ARG", Words: []string{`name=Hello "you"`}},
		{Line: 3, Keyword: "FROM", Words: []string{"scratch"}, Params: []Param{{"size", "80,40"}, {"fill", "#F4F1EA"}}},
		{Line: 5, Keyword: "DRAW", Words: []string{"rectangle"}, Params: []Param{{"point", "10%,10%"}, {"size", "20,20"}, {"fill", "#112233AA"}}},
		{Line: 7, Keyword: "DRAW", Words: []string{"text"}, Params: []Param{{"text", "a; b)"}, {"point", "0,0"}}},
		{Line: 8, Keyword: "MERGE"},
		{Line: 9, Keyword: "WRITE", Words: []string{"TO", "out file.png"}},
		{Line: 10, Keyword: "WRITE", Words: []string{"TO", "stdout"}, Params: []Param{}},
	}
	if len(got) != len(want) {
		t.Fatalf("%d instructions: %+v", len(got), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Line != w.Line || g.Keyword != w.Keyword || strings.Join(g.Words, "|") != strings.Join(w.Words, "|") || len(g.Params) != len(w.Params) || (g.Params == nil) != (w.Params == nil) {
			t.Errorf("%d: %+v, want %+v", i, g, w)
			continue
		}
		for j := range w.Params {
			if g.Params[j] != w.Params[j] {
				t.Errorf("%d: param %+v, want %+v", i, g.Params[j], w.Params[j])
			}
		}
	}
	for _, bad := range []string{
		"FROM scratch (size 1,1)",
		"FROM scratch (size: 1,1",
		"FROM scratch (size: 1,1) x",
		`DRAW text (text: "open)`,
		"DRAW text (text: \"a\nb\")",
		"(size: 1)",
		`DRAW text (text: "a" x)`,
	} {
		if _, err := Parse(strings.NewReader(bad)); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
	if _, err := Parse(strings.NewReader(strings.Repeat("MERGE\n", maxInstructions+1))); err == nil {
		t.Error("the instruction limit was not applied")
	}
	if _, err := Parse(strings.NewReader(strings.Repeat("#", maxSize+1))); err == nil {
		t.Error("the size limit was not applied")
	}
}

func TestSubstitute(t *testing.T) {
	vars := map[string]string{"a": "${b}", "b": "x"}
	v := func(n string) (string, error) { return vars[n], nil }
	for in, want := range map[string]string{"${a}": "${b}", `\${b}`: "${b}", "-${b}-${b}-": "-x-x-", "$5": "$5"} {
		if got, err := substitute(in, v); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
	if _, err := substitute("${a", v); err == nil {
		t.Error("an open ${ was accepted")
	}
	vars["big"] = strings.Repeat("x", maxValue/2+1)
	if _, err := substitute("${big}${big}", v); err == nil {
		t.Error("the value limit was not applied")
	}
}

// setup writes a Drawfile and a red 10x10 image in a temporary directory.
func setup(t *testing.T, drawfile string) (dir string, prog *Program, err error) {
	t.Helper()
	dir = t.TempDir()
	img := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []uint8{255, 0, 0, 255})
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	if err := os.WriteFile(filepath.Join(dir, "red.png"), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	instrs, err := Parse(strings.NewReader(drawfile))
	if err != nil {
		return dir, nil, err
	}
	prog, err = Compile(instrs, Options{Dir: dir, Limits: document.DefaultLimits, Args: map[string]string{}})
	return dir, prog, err
}

func pixel(t *testing.T, path string, x, y int) color.NRGBA {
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
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
}

func TestRun(t *testing.T) {
	dir, prog, err := setup(t, `
ARG fill=#0000FF
ARG out=out.png
FROM scratch (size: 40,40; fill: #FFFFFF)
DRAW rectangle (point: 0,0; size: 50%,100%; fill: ${fill})
LAYER (name: half; opacity: 0.5)
DRAW rectangle (point: 0,30; size: 40,10; fill: #FF0000)
MERGE
LOAD red.png (point: 30,0; name: red)
WRITE TO ${out}
WRITE TO stdout (format: jpeg; quality: 80)
`)
	if err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var warnings []string
	prog.opts.Stdout = &stdout
	prog.opts.Warn = func(_ string, line int, msg string) { warnings = append(warnings, msg) }
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.png")
	for _, c := range []struct {
		x, y int
		want color.NRGBA
	}{
		{5, 5, color.NRGBA{0, 0, 255, 255}},
		{25, 15, color.NRGBA{255, 255, 255, 255}},
		{25, 35, color.NRGBA{255, 128, 128, 255}},
		{5, 35, color.NRGBA{128, 0, 128, 255}},
		{35, 5, color.NRGBA{255, 0, 0, 255}},
	} {
		got := pixel(t, out, c.x, c.y)
		d := func(a, b uint8) bool { return int(a)-int(b) <= 2 && int(b)-int(a) <= 2 }
		if !d(got.R, c.want.R) || !d(got.G, c.want.G) || !d(got.B, c.want.B) || got.A != c.want.A {
			t.Errorf("%d,%d: %v, want %v", c.x, c.y, got, c.want)
		}
	}
	if !bytes.HasPrefix(stdout.Bytes(), []byte{0xFF, 0xD8}) {
		t.Error("standard output is not a JPEG")
	}
	if len(warnings) != 2 || !strings.Contains(warnings[0], "1 layers not merged (red)") {
		t.Errorf("warnings %v", warnings)
	}
}

func TestArgsFromTheCommandLine(t *testing.T) {
	dir := t.TempDir()
	src := "ARG out\nFROM scratch (size: 4,4)\nWRITE TO ${out}\n"
	instrs, _ := Parse(strings.NewReader(src))
	if _, err := Compile(instrs, Options{Dir: dir, Limits: document.DefaultLimits}); err == nil || !strings.Contains(err.Error(), "no value") {
		t.Errorf("an unset argument: %v", err)
	}
	if _, err := Compile(instrs, Options{Dir: dir, Limits: document.DefaultLimits, Args: map[string]string{"out": "a.png", "x": "1"}}); err == nil {
		t.Error("an undeclared --arg was accepted")
	}
	prog, err := Compile(instrs, Options{Dir: dir, Limits: document.DefaultLimits, Args: map[string]string{"out": "a.png"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.png")); err != nil {
		t.Error(err)
	}
}

// The example of the spec (§1), with every group of step 4.
func TestStep4(t *testing.T) {
	dir, prog, err := setup(t, `
ARG name="Hello"
FROM scratch (size: 200,100; fill: #F4F1EA)
LAYER (name: photo)
DRAW image (path: red.png; point: 10,10; size: 80,80)
MASK circle (point: 50,50; radius: 40)
APPLY shadow (offset: 4,4; radius: 3; fill: #00000080)
MERGE
LAYER (name: glow; blend: screen; opacity: 0.6)
DRAW circle (point: 50,50; radius: 45; fill: "radial 50,50 45 #FFFFFF@0 #FFFFFF00@1")
MERGE
DRAW text (point: 100,20; text: ${name}; font: go-bold; font-size: 20; fill: #1B2A41)
DRAW star (point: 180,15; points: 5; radius: 12,5; fill: #FFC800)
DRAW path (d: "M120 60 l20 0 l-10 20 z"; fill: #00F)
DUPLICATE (name: copy)
MOVE layer (offset: 0,0)
SET layer (opacity: 0.5)
LAYER
DRAW ring (point: 160,70; radius: 20,10; fill: #0F0)
ROTATE layer (angle: 10)
SCALE layer (factor: 0.9)
FLIP layer (axis: vertical)
SHEAR layer (angle: 5,0)
APPLY blur (radius: 1)
LOWER
RAISE
DROP
MERGE
EXTEND image (border: 10; fill: #000)
CROP auto
WRITE TO card.png
`)
	if err != nil {
		t.Fatal(err)
	}
	var warnings []string
	prog.opts.Warn = func(_ string, line int, msg string) { warnings = append(warnings, msg) }
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "card.png")
	if got := pixel(t, out, 0, 0); got != (color.NRGBA{0, 0, 0, 255}) {
		t.Errorf("border %v", got)
	}
	if got := pixel(t, out, 60, 60); got.R < 200 || got.G > 180 {
		t.Errorf("the masked photo at its centre: %v", got)
	}
	if got := pixel(t, out, 12, 12); got.R < 200 || got.G < 200 {
		t.Errorf("the photo's corner was not masked: %v", got)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings: %v", warnings)
	}
}

func TestCheckErrors(t *testing.T) {
	for src, want := range map[string]string{
		"FROM scratch (size: 4,4)\nDRAW rectangle (size: 1,1; colur: #FFF)\nWRITE TO a.png": `2: DRAW rectangle: unknown parameter "colur"`,
		"FROM scratch (size: 4,4)\nDRAW rectangle (point: 1,1)\nWRITE TO a.png":             "2: DRAW rectangle: the required parameter size was not specified",
		"FROM scratch (size: 4,4)\nDRAW rectangle (size: x)\nWRITE TO a.png":                "2: DRAW rectangle: invalid value for size",
		"FROM scratch (size: 4,4)\nDRAW square (size: 1,1)\nWRITE TO a.png":                 `unknown instruction "DRAW square"`,
		"FROM scratch (size: 4,4)\nDRAW rectangle (size: ${x})\nWRITE TO a.png":             "argument x is not declared",
		"FROM scratch (size: 4,4)\nMERGE\nWRITE TO a.png":                                   "2: MERGE: would act on the base layer",
		"FROM scratch (size: 4,4)\nLAYER\nMERGE\nMERGE\nWRITE TO a.png":                     "4: MERGE: would act on the base layer",
		"FROM scratch (size: 4,4)\nDROP\nWRITE TO a.png":                                    "2: DROP: would act on the base layer",
		"FROM scratch (size: 4,4)\nSET layer (name: x)\nWRITE TO a.png":                     "2: SET layer: would act on the base layer",
		"FROM scratch (size: 4,4)\nLAYER\nLOWER\nWRITE TO a.png":                            "3: LOWER: would act on the base layer",
		"FROM scratch (size: 4,4)\nLAYER\nLAYER\nRAISE (steps: 2)\nWRITE TO a.png":          "4: RAISE: would act on the base layer",
		"FROM scratch (size: 4,4)\nLAYER\nDROP\nMERGE\nWRITE TO a.png":                      "4: MERGE: would act on the base layer",
		"FROM scratch (size: 4,4)\nAPPLY glow\nWRITE TO a.png":                              `unknown instruction "APPLY glow"`,
		"FROM scratch (size: 4,4)\nDRAW path (d: M0 0 X)\nWRITE TO a.png":                   "invalid path data",
		"FROM scratch (size: 4,4)\n":                                                        "no WRITE",
		"DRAW rectangle (size: 1,1)":                                                        "the first instruction (after ARG) is FROM",
		"ARG a\nARG a":                                                                      "declared twice",
		"ARG 1a":                                                                            "invalid argument name",
		"FROM scratch (size: 4,4)\nFROM scratch (size: 4,4)":                                "FROM appears twice",
		"FROM scratch (size: 4,4)\nWRITE TO stdout\nWRITE TO stdout":                        "WRITE TO stdout appears twice",
		"FROM scratch (size: 4,4)\nWRITE TO a.tiff":                                         "unsupported output file type",
		"FROM scratch (size: 4,4)\nWRITE TO a.png (format: png)":                            "comes from its extension",
		"FROM scratch (size: 4,4)\nWRITE a.png":                                             "WRITE TO <file>",
		"FROM scratch (size: 4,4)\nROTATE image (angle: 1; resize: yes)\nWRITE TO a.png":    "true or false",
		"FROM scratch (size: 4,4)\nDRAW rectangle (size: 1,1; size: 2,2)\nWRITE TO a.png":   "given twice",
		"FROM scratch (size: 4,4)\nLOAD a.png (path: b.png)\nWRITE TO a.png":                "its word",
		"FROM scratch (size: 4,4)\nLOAD\nWRITE TO a.png":                                    "LOAD <file>",
		"FROM scratch (size: 4,4)\nDRAW rectangle x (size: 1,1)\nWRITE TO a.png":            "too many words",
		"FROM stdin (size: 4,4)":                                                            "takes no parameters",
		"FROM a.png (size: 4,4)":                                                            "takes no parameters",
		"FROM":                                                                              "FROM scratch",
		"FROM scratch (size: 4,4)\n" + strings.Repeat("LAYER\n", 32) + "WRITE TO a.png":     "more than the limit of 32 layers",
	} {
		_, _, err := setup(t, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
}

func TestPaths(t *testing.T) {
	// an absolute path in another directory, in forward slashes on every system
	outside := filepath.ToSlash(filepath.Join(t.TempDir(), "x.png"))
	for src, want := range map[string]string{
		"FROM scratch (size: 4,4)\nWRITE TO ../x.png":                                  "outside the Drawfile's directory",
		"FROM scratch (size: 4,4)\nDRAW image (path: " + outside + ")\nWRITE TO a.png": "outside the Drawfile's directory",
		"ARG p=../../x.png\nFROM scratch (size: 4,4)\nLOAD ${p}\nWRITE TO a.png":       "outside the Drawfile's directory",
		"FROM ../x.png\nWRITE TO a.png":                                                "outside the Drawfile's directory",
		"FROM scratch (size: 4,4)\nDRAW image (path: missing.png)\nWRITE TO a.png":     "missing.png",
		"FROM scratch (size: 20000,20000)\nWRITE TO a.png":                             "limit",
		"FROM stdin\nWRITE TO a.png":                                                   "standard input carries the Drawfile",
	} {
		_, prog, err := setup(t, src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if err := prog.Run(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
	// a directory given with --allow-paths may be written
	dir, prog, err := setup(t, "FROM red.png\nWRITE TO ../allowed/x.png")
	if err != nil {
		t.Fatal(err)
	}
	allowed := filepath.Join(filepath.Dir(dir), "allowed")
	if err := os.Mkdir(allowed, 0o700); err != nil {
		t.Fatal(err)
	}
	prog.opts.AllowPaths = []string{allowed}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if got := pixel(t, filepath.Join(allowed, "x.png"), 1, 1); got != (color.NRGBA{255, 0, 0, 255}) {
		t.Errorf("FROM red.png gives %v", got)
	}
	// FROM stdin
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 3, 2)))
	dir, prog, err = setup(t, "FROM stdin\nWRITE TO a.png")
	if err != nil {
		t.Fatal(err)
	}
	prog.opts.Stdin = &buf
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.png")); err != nil {
		t.Error(err)
	}
}

// FuzzParse: no input makes the parser fail other than with an error (AC-11).
func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"FROM scratch (size: 1,1)\nWRITE TO a.png",
		`ARG a="x\"y"` + "\nDRAW text (text: ${a}; point: 0,0)",
		"LAYER (\n opacity: 0.5;\n blend: multiply\n)\nMERGE",
		"# comment\n\tWRITE TO stdout ()",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		instrs, err := Parse(strings.NewReader(s))
		if err != nil {
			return
		}
		_, _ = Compile(instrs, Options{Dir: t.TempDir(), Limits: document.DefaultLimits})
	})
}

// --allow-parents lets paths climb that many levels, and no more (AC-8, D-10).
func TestAllowParents(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "a", "b")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	try := func(src string, parents int) error {
		instrs, err := Parse(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		prog, err := Compile(instrs, Options{Dir: dir, Parents: parents, Limits: document.DefaultLimits, Args: map[string]string{}})
		if err != nil {
			return err
		}
		return prog.Run()
	}
	if err := try("FROM scratch (size: 4,4)\nWRITE TO ../x.png", 0); err == nil || !strings.Contains(err.Error(), "--allow-parents") {
		t.Errorf("0 levels: %v", err)
	}
	if err := try("FROM scratch (size: 4,4)\nWRITE TO ../x.png", 1); err != nil {
		t.Errorf("1 level: %v", err)
	}
	if _, err := os.Stat(filepath.Join(top, "a", "x.png")); err != nil {
		t.Error(err)
	}
	if err := try("FROM ../x.png\nWRITE TO ../../y.png", 1); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("2 levels with 1: %v", err)
	}
	if err := try("FROM ../x.png\nWRITE TO ../../y.png", 2); err != nil {
		t.Errorf("2 levels: %v", err)
	}
	if err := try("FROM scratch (size: 4,4)\nWRITE TO a.png", 9); err == nil || !strings.Contains(err.Error(), "0 to 8") {
		t.Errorf("9: %v", err)
	}
	// a climb that reaches the root of the file system
	root := filepath.VolumeName(dir) + string(filepath.Separator)
	if _, err := newFiles(root, nil, 1); err == nil || !strings.Contains(err.Error(), "root of the file system") {
		t.Errorf("to the root: %v", err)
	}
}
