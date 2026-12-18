package command

import (
	"bytes"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessevdk/go-flags"
)

// run parses and runs a command line, as main does, with the standard
// streams replaced.
func run(t *testing.T, in []byte, args ...string) (string, error) {
	t.Helper()
	var out, errs bytes.Buffer
	stdin, stdout, stderr = bytes.NewReader(in), &out, &errs
	var options Commands
	_, err := flags.NewParser(&options, flags.HelpFlag|flags.PassDoubleDash).ParseArgs(args)
	return out.String() + errs.String(), err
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

func TestCommands(t *testing.T) {
	dir := t.TempDir()
	white, out := filepath.Join(dir, "white.png"), filepath.Join(dir, "out.png")
	if _, err := run(t, nil, "draw", "canvas", "--size", "40,20", "--fill", "#FFF", "-o", white); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args string
		at   image.Point
		want color.NRGBA
	}{
		{"draw rectangle --point 50%,0 --size 50%,100% --fill #F00", image.Pt(30, 10), color.NRGBA{255, 0, 0, 255}},
		{"draw circle --point 20,10 --radius 5 --fill #00F", image.Pt(20, 10), color.NRGBA{0, 0, 255, 255}},
		{"draw ellipse --point 20,10 --radius 15,5 --fill #00F", image.Pt(32, 10), color.NRGBA{0, 0, 255, 255}},
		{"draw arc --point 20,10 --radius 8 --range 0,180 --stroke-width 3", image.Pt(20, 18), color.NRGBA{0, 0, 0, 255}},
		{"draw text --point 0,0 --text M --font-size 30", image.Pt(1, 1), color.NRGBA{255, 255, 255, 255}},
		{"draw image --path " + white + " --size 10,0", image.Pt(5, 2), color.NRGBA{255, 255, 255, 255}},
		{"flip image --axis horizontal", image.Pt(0, 0), color.NRGBA{255, 255, 255, 255}},
		{"rotate image --angle 180", image.Pt(10, 10), color.NRGBA{255, 255, 255, 255}},
		{"draw sector --point 20,10 --radius 9 --range 0,90 --fill #00F", image.Pt(23, 13), color.NRGBA{0, 0, 255, 255}},
		{"draw ring --point 20,10 --radius 9,4 --fill #00F", image.Pt(20, 10), color.NRGBA{255, 255, 255, 255}},
		{"draw line --from 0,10 --to 40,10 --stroke-width 3", image.Pt(20, 10), color.NRGBA{0, 0, 0, 255}},
		{"draw polyline --points=0,10_40,10 --stroke-width 3", image.Pt(20, 10), color.NRGBA{0, 0, 0, 255}},
		{"draw polygon --points=0,0_40,0_20,20 --fill #00F", image.Pt(20, 5), color.NRGBA{0, 0, 255, 255}},
		{"draw regular-polygon --point 20,10 --radius 9 --sides 6 --fill #00F", image.Pt(20, 10), color.NRGBA{0, 0, 255, 255}},
		{"draw star --point 20,10 --points 5 --radius 9,4 --fill #00F", image.Pt(20, 10), color.NRGBA{0, 0, 255, 255}},
		{"draw path --d=M0_0_H40_V20_H0_Z --fill #00F", image.Pt(20, 10), color.NRGBA{0, 0, 255, 255}},
		{"mask circle --point 20,10 --radius 5", image.Pt(0, 0), color.NRGBA{255, 255, 255, 0}},
		{"mask text --point 0,0 --text=M --font-size 30", image.Pt(39, 19), color.NRGBA{255, 255, 255, 0}},
		{"apply invert", image.Pt(5, 5), color.NRGBA{0, 0, 0, 255}},
		{"apply shadow", image.Pt(5, 5), color.NRGBA{255, 255, 255, 255}},
		{"move image --offset 10,0", image.Pt(5, 5), color.NRGBA{}},
		{"shear image --angle 10,0", image.Pt(20, 10), color.NRGBA{255, 255, 255, 255}},
		{"extend image --border 2 --fill #F00", image.Pt(0, 0), color.NRGBA{255, 0, 0, 255}},
		{"crop circle --point 20,10 --radius 5", image.Pt(0, 0), color.NRGBA{}},
		{"crop auto", image.Pt(0, 0), color.NRGBA{255, 255, 255, 255}},
	} {
		// "_" stands for a space inside a value
		args := strings.Fields(c.args)
		for i := range args {
			args[i] = strings.ReplaceAll(args[i], "_", " ")
		}
		args = append(args, "-i", white, "-o", out)
		if msg, err := run(t, nil, args...); err != nil {
			t.Errorf("%s: %v %s", c.args, err, msg)
			continue
		}
		if got := pixel(t, out, c.at.X, c.at.Y); got != c.want {
			t.Errorf("%s: %v at %v, want %v", c.args, got, c.at, c.want)
		}
	}
	if _, err := run(t, nil, "crop", "rectangle", "--point", "10,5", "--size", "8,6", "-i", white, "-o", out); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	if msg, err := run(t, data, "show", "size"); err != nil || msg != "8x6\n" {
		t.Errorf("show size: %q %v", msg, err)
	}
	if _, err := run(t, nil, "scale", "image", "--factor", "0.5", "-i", white, "-o", out); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(out)
	if msg, _ := run(t, data, "show", "size"); msg != "20x10\n" {
		t.Errorf("scaled: %q", msg)
	}
	half, _ := run(t, nil, "draw", "canvas", "--size", "4,4", "--fill", "#FF000080")
	if msg, err := run(t, []byte(half), "show", "pixel", "--point", "1,1"); err != nil || msg != "#FF000080\n" {
		t.Errorf("show pixel: %q %v", msg, err)
	}
	if _, err := run(t, []byte(half), "show", "pixel", "--point", "9,9"); err == nil {
		t.Error("a pixel outside the image was shown")
	}
	for _, name := range []string{"a.jpg", "a.gif", "a.bmp", "a.tif", "a.webp"} {
		if _, err := run(t, nil, "draw", "canvas", "--size", "4,4", "-o", filepath.Join(dir, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if msg, err := run(t, nil, "show", "size", "-i", filepath.Join(dir, name)); err != nil || msg != "4x4\n" {
			t.Errorf("%s read back: %q %v", name, msg, err)
		}
	}
	for _, args := range [][]string{
		{"draw", "canvas", "--size", "4,4", "-o", filepath.Join(dir, "a.xcf")},
		{"draw", "canvas", "--size", "4,4", "-o", filepath.Join(dir, "no", "a.png")},
		{"draw", "canvas", "--size", "50%,4"},
		{"draw", "rectangle", "--size", "1,1", "-i", filepath.Join(dir, "missing.png")},
		{"draw", "rectangle", "--size", "1,1"},
		{"draw", "rectangle", "-i", white},
		{"draw", "image", "--path", "missing.png", "-i", white},
		{"show", "size", "-i", filepath.Join(dir, "missing.png")},
		{"show", "pixel", "--point", "1,1", "-i", filepath.Join(dir, "missing.png")},
		{"draw", "canvas", "--size", "4,4", "-x", "jpeg", "--quality", "0"},
	} {
		if _, err := run(t, []byte("not an image"), args...); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	df := filepath.Join(dir, "card.dro")
	src := `ARG fill=#00F
NEW LAYER Base (size: 20,20; fill: #FFF)
NEW LAYER top
DRAW rectangle (size: 10,10; fill: ${fill})
MERGE LAYER
WRITE TO out.png
`
	if err := os.WriteFile(df, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run", df, "--arg", "fill=#F00"); err != nil {
		t.Fatal(err)
	}
	if got := pixel(t, filepath.Join(dir, "out.png"), 2, 2); got != (color.NRGBA{255, 0, 0, 255}) {
		t.Errorf("%v", got)
	}
	_ = os.Remove(filepath.Join(dir, "out.png"))
	if _, err := run(t, nil, "run", "--check", df); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "out.png")); err == nil {
		t.Error("--check drew")
	}
	if _, err := run(t, nil, "run", df, "--arg", "fill"); err == nil {
		t.Error("--arg without = was accepted")
	}
	if _, err := run(t, nil, "run", filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing Drawfile was accepted")
	}
	// REQUIRE: a Drawfile that needs a newer raphael is refused, even by --check
	t.Setenv("RAPHAEL_ASSUME_VERSION", "3.4.0")
	req := filepath.Join(dir, "req.dro")
	if err := os.WriteFile(req, []byte("REQUIRE >=9.0.0\nNEW LAYER Base (size: 4,4)\nWRITE TO out.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run", "--check", req); err == nil || !strings.Contains(err.Error(), "req.dro:1: REQUIRE >=9.0.0: this is raphael 3.4.0 (assumed 3.4.0)") {
		t.Errorf("an unmet REQUIRE: %v", err)
	}
	// an error in an included file names that file, not the one that runs
	if err := os.WriteFile(filepath.Join(dir, "frame.dro"), []byte("NEW LAYER frame\nDRAW rectangle (colur: #FFF)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inc := filepath.Join(dir, "inc.dro")
	if err := os.WriteFile(inc, []byte("NEW LAYER Base (size: 4,4)\nINCLUDE frame.dro\nWRITE TO out.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run", "--check", inc); err == nil || !strings.HasPrefix(err.Error(), `frame.dro:2: DRAW rectangle: unknown parameter "colur"`) {
		t.Errorf("included error %v", err)
	}
	// --allow-parents lets the Drawfile write one level up
	up := filepath.Join(dir, "sub", "up.dro")
	if err := os.MkdirAll(filepath.Dir(up), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(up, []byte("NEW LAYER Base (size: 4,4)\nWRITE TO ../up.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run", up); err == nil {
		t.Error("../up.png was written without --allow-parents")
	}
	if _, err := run(t, nil, "run", "--allow-parents=1", up); err != nil {
		t.Errorf("--allow-parents=1: %v", err)
	}
	_, err := run(t, []byte("NEW LAYER Base (size: 4,4)\nDRAW rectangle (colur: #FFF)\nWRITE TO stdout"), "run", "-")
	if err == nil || !strings.HasPrefix(err.Error(), "stdin:2: DRAW rectangle: unknown parameter") {
		t.Errorf("error %v", err)
	}
	out, err := run(t, []byte("NEW LAYER Base (size: 4,4)\nWRITE TO stdout"), "run", "-")
	if err != nil || !strings.HasPrefix(out, "\x89PNG") {
		t.Errorf("stdout: %v", err)
	}
	if _, err := run(t, []byte("NEW LAYER Base (size: 4,4)"), "run", "-"); err == nil || err.Error() != "stdin: no WRITE: the image would go nowhere" {
		t.Errorf("error %v", err)
	}
	if _, err := run(t, []byte("NEW LAYER Base (size: 4,4\n"), "run", "-"); err == nil {
		t.Error("a broken Drawfile was accepted")
	}
	if _, err := run(t, []byte("NEW LAYER Base (size: 4,4)\nWRITE TO ../x.png"), "run", "-"); err == nil {
		t.Error("a write outside the directory was accepted")
	}
}

func TestFonts(t *testing.T) {
	font, err := os.ReadFile("../../_test/Economica/Economica-Bold.ttf")
	if err != nil {
		t.Fatal(err)
	}
	a, b := t.TempDir(), t.TempDir()
	for _, d := range []string{a, b} {
		if err := os.WriteFile(filepath.Join(d, "b.ttf"), font, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("RAPHAEL_FONT_DIRS", "")
	t.Setenv("RAPHAEL_SYSTEM_FONTS", "")
	out, err := run(t, nil, "fonts", "--font-dir", a, "--font-dir", b)
	want := "Economica Bold\t" + filepath.Join(a, "b.ttf") + "\nEconomica Bold\t" + filepath.Join(b, "b.ttf") + " (shadowed)\n"
	if err != nil || out != want {
		t.Errorf("fonts: %q %v, want %q", out, err, want)
	}
	// a family name works from the command line too
	t.Setenv("RAPHAEL_FONT_DIRS", a)
	img := filepath.Join(a, "x.png")
	if _, err := run(t, nil, "draw", "canvas", "--size", "40,40", "-o", img); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "draw", "text", "--point", "0,0", "--text", "M", "--font", "economica bold", "-i", img, "-o", img); err != nil {
		t.Errorf("--font economica bold: %v", err)
	}
	if _, err := run(t, nil, "draw", "text", "--point", "0,0", "--text", "M", "--font", "Helvetica", "-i", img, "-o", img); err == nil || !strings.Contains(err.Error(), "no font named") {
		t.Errorf("--font Helvetica: %v", err)
	}
}

// Without a name, raphael run runs the only *.dro in the current directory
// (D-17).
func TestRunTheOnlyDrawfile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if _, err := run(t, nil, "run"); err == nil || !strings.Contains(err.Error(), "no Drawfile (*.dro) here") {
		t.Errorf("none: %v", err)
	}
	// a plain Drawfile is not found
	if err := os.WriteFile("Drawfile", []byte("NEW LAYER A (size: 4,4)\nWRITE TO old.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run"); err == nil {
		t.Error("./Drawfile was run")
	}
	if err := os.WriteFile("a.dro", []byte("NEW LAYER A (size: 4,4)\nWRITE TO a.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("a.png"); err != nil {
		t.Error(err)
	}
	if err := os.WriteFile("b.dro", []byte("NEW LAYER A (size: 4,4)\nWRITE TO b.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, nil, "run"); err == nil || !strings.Contains(err.Error(), "2 Drawfiles here (a.dro, b.dro): name one") {
		t.Errorf("two: %v", err)
	}
	if _, err := run(t, nil, "run", "b.dro"); err != nil {
		t.Errorf("named: %v", err)
	}
}
