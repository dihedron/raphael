package command

import (
	"image"
	_ "image/png"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/jessevdk/go-flags"
)

// run parses and runs a command line, as main does.
func run(args ...string) error {
	var options Commands
	_, err := flags.NewParser(&options, flags.HelpFlag|flags.PassDoubleDash).ParseArgs(args)
	return err
}

// pixel gives the non-premultiplied 8-bit channels of a pixel of a PNG file.
func pixel(t *testing.T, path string, x, y int) [4]uint32 {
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
	r, g, b, a := img.At(x, y).RGBA()
	if a == 0 {
		return [4]uint32{}
	}
	return [4]uint32{r * 255 / a, g * 255 / a, b * 255 / a, a >> 8}
}

// An option takes its value after a space too: "--output out.png".
func TestOptionValueAfterASpace(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"draw", "canvas", "--size", "4,4", "--output", dir + "/a.png"},
		{"draw", "canvas", "-s", "4,4", "-o", dir + "/b.png"},
		{"draw", "canvas", "--size=4,4", "--output=" + dir + "/c.png"},
	} {
		if err := run(args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	for _, f := range []string{"a.png", "b.png", "c.png"} {
		if _, err := os.Stat(dir + "/" + f); err != nil {
			t.Error(err)
		}
	}
}

func TestDraw(t *testing.T) {
	dir := t.TempDir()
	white, red, out := dir+"/white.png", dir+"/red.png", dir+"/out.png"
	if err := run("draw", "canvas", "-s", "40,40", "-c", "#FFF", "-o", white); err != nil {
		t.Fatal(err)
	}
	if err := run("draw", "canvas", "-s", "4,4", "-c", "#F00", "-o", red); err != nil {
		t.Fatal(err)
	}
	green, whiteRGBA, redRGBA := [4]uint32{0, 255, 0, 255}, [4]uint32{255, 255, 255, 255}, [4]uint32{255, 0, 0, 255}
	for _, c := range []struct {
		args  string
		fails bool
		at    image.Point
		want  [4]uint32
	}{
		{"rectangle -p 10,10 -s 20,20 -c #0F0 --fill", false, image.Pt(20, 20), green},
		{"rectangle -p 10,10 -s 20,20 -c #0F0 -w 2", false, image.Pt(20, 20), whiteRGBA},
		{"rectangle -p 10,10 -s 20,20 -c #0F0 -r 4 --fill", false, image.Pt(20, 20), green},
		{"rectangle -p 10,10 -s 20,20 -w 0", true, image.Point{}, [4]uint32{}},
		{"circle -p 20,20 -r 10 -c #0F0 --fill", false, image.Pt(20, 20), green},
		{"circle -p 20,20 -r 10 -c #0F0", false, image.Pt(20, 20), whiteRGBA},
		{"circle -p 20,20 -w 0", true, image.Point{}, [4]uint32{}},
		{"ellipse -p 20,20 -r 15,8 -c #0F0 --fill", false, image.Pt(20, 20), green},
		{"ellipse -p 20,20 -r 15,8", false, image.Pt(20, 20), whiteRGBA},
		{"ellipse -p 20,20 -w 0", true, image.Point{}, [4]uint32{}},
		{"circular-arc -p 20,20 -r 10 -a 0,270 --fill", false, image.Pt(0, 0), whiteRGBA},
		{"circular-arc -p 20,20 -r 10 -a 0,270", false, image.Pt(0, 0), whiteRGBA},
		{"circular-arc -p 20,20 -w 0", true, image.Point{}, [4]uint32{}},
		{"elliptical-arc -p 20,20 -r 15,8 -a 0,270 --fill", false, image.Pt(0, 0), whiteRGBA},
		{"elliptical-arc -p 20,20 -r 15,8 -a 0,270", false, image.Pt(0, 0), whiteRGBA},
		{"elliptical-arc -p 20,20 -w 0", true, image.Point{}, [4]uint32{}},
		{"image -y " + red + " -p 2,2", false, image.Pt(3, 3), redRGBA},
		{"image -y " + white, false, image.Pt(0, 0), whiteRGBA},
		{"image -y " + dir + "/missing.png", true, image.Point{}, [4]uint32{}},
		{"image -y " + dir, true, image.Point{}, [4]uint32{}},
	} {
		args := append([]string{"draw"}, strings.Fields(c.args)...)
		args = append(args, "-i", white, "-o", out)
		err := run(args...)
		if c.fails {
			if err == nil {
				t.Errorf("%s: no error", c.args)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.args, err)
			continue
		}
		if got := pixel(t, out, c.at.X, c.at.Y); got != c.want {
			t.Errorf("%s: pixel %v at %v, want %v", c.args, got, c.at, c.want)
		}
	}
	if err := run("draw", "image", "-y", white, "-i", red, "-o", out); err == nil {
		t.Error("an overlay larger than the image was accepted")
	}
}

func TestSample(t *testing.T) {
	in := t.TempDir() + "/half.png"
	if err := run("draw", "canvas", "-s", "4,4", "-c", "#FF000080", "-o", in); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	err = run("info", "sample", "-p", "1,1", "-i", in)
	os.Stdout = stdout
	_ = w.Close()
	got, _ := io.ReadAll(r)
	if err != nil || string(got) != "#FF000080" {
		t.Errorf("sample gives %q, %v; want #FF000080", got, err)
	}
}

func TestWriteOutputFormats(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.jpg", "a.jpeg", "a.gif", "a.bmp"} {
		if err := run("draw", "canvas", "-s", "4,4", "-o", dir+"/"+name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"a.tiff", "a"} {
		if err := run("draw", "canvas", "-s", "4,4", "-o", dir+"/"+name); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if err := run("draw", "canvas", "-s", "4,4", "-o", dir+"/no/such/dir/a.png"); err == nil {
		t.Error("no error for a missing directory")
	}
	if err := run("draw", "rectangle", "-i", dir+"/missing.png", "-o", dir+"/b.png"); err == nil {
		t.Error("no error for a missing input")
	}
}

func TestCropAndText(t *testing.T) {
	dir := t.TempDir()
	in, out := dir+"/in.png", dir+"/out.png"
	if err := run("draw", "canvas", "-s", "40,40", "-c", "#FFF", "-o", in); err != nil {
		t.Fatal(err)
	}
	if err := run("transform", "crop", "-r", "2,2,6,7", "-i", in, "-o", out); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width != 4 || cfg.Height != 5 {
		t.Errorf("crop gives %dx%d, %v; want 4x5", cfg.Width, cfg.Height, err)
	}
	font := "../_test/Economica/Economica-Regular.ttf"
	if err := run("draw", "text", "-t", "Hi", "-f", font, "-s", "30", "-p", "2,30", "-c", "#000", "-i", in, "-o", out); err != nil {
		t.Fatal(err)
	}
	dark := false
	for x := 0; x < 40 && !dark; x++ {
		for y := 0; y < 40 && !dark; y++ {
			dark = pixel(t, out, x, y)[0] < 128
		}
	}
	if !dark {
		t.Error("no text drawn")
	}
	if err := run("draw", "text", "-t", "Hi", "-f", dir+"/missing.ttf", "-i", in, "-o", out); err == nil {
		t.Error("no error for a missing font")
	}
}
