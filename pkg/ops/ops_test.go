package ops

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/jessevdk/go-flags"
)

// parse fills op from flags, as the command line and the Drawfile do.
func parse(t *testing.T, op any, args ...string) {
	t.Helper()
	rest, err := flags.NewParser(op, flags.None).ParseArgs(args)
	if err != nil || len(rest) > 0 {
		t.Fatalf("%v: %v %v", args, err, rest)
	}
}

func canvas(t *testing.T, args ...string) *document.Document {
	t.Helper()
	var c Canvas
	parse(t, &c, args...)
	d, err := c.New(document.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func at(d *document.Document, x, y int) color.NRGBA { return d.Flatten().NRGBAAt(x, y) }

func near(a, b color.NRGBA, tol int) bool {
	ok := func(x, y uint8) bool { return int(x)-int(y) <= tol && int(y)-int(x) <= tol }
	return ok(a.R, b.R) && ok(a.G, b.G) && ok(a.B, b.B) && ok(a.A, b.A)
}

var (
	white = color.NRGBA{255, 255, 255, 255}
	red   = color.NRGBA{255, 0, 0, 255}
	green = color.NRGBA{0, 255, 0, 255}
	blk   = color.NRGBA{0, 0, 0, 255}
)

func run(t *testing.T, d *document.Document, op Op, args ...string) error {
	t.Helper()
	parse(t, op, args...)
	return op.Apply(d)
}

func TestCanvas(t *testing.T) {
	d := canvas(t, "--size=40,20", "--fill=#336699")
	if w, h := d.Size(); w != 40 || h != 20 {
		t.Errorf("size %dx%d", w, h)
	}
	if got := at(d, 5, 5); got != (color.NRGBA{0x33, 0x66, 0x99, 255}) {
		t.Errorf("fill %v", got)
	}
	if got := at(canvas(t, "--size=4,4"), 1, 1); got.A != 0 {
		t.Errorf("default not transparent: %v", got)
	}
	g := at(canvas(t, "--size=100,10", "--fill=linear 0,0 100%,0 #000@0 #FFF@1"), 75, 5)
	if g.R < 150 || g.R > 230 {
		t.Errorf("gradient at 75%%: %v", g)
	}
	var c Canvas
	parse(t, &c, "--size=50%,10")
	if _, err := c.New(document.DefaultLimits); err == nil {
		t.Error("a percentage canvas was accepted")
	}
}

func TestShapes(t *testing.T) {
	for _, c := range []struct {
		op    Op
		args  []string
		point image.Point
		want  color.NRGBA
	}{
		{&DrawRectangle{}, []string{"--point=10,10", "--size=20,20", "--fill=#F00"}, image.Pt(20, 20), red},
		{&DrawRectangle{}, []string{"--point=10,10", "--size=20,20"}, image.Pt(20, 20), blk},
		{&DrawRectangle{}, []string{"--point=25%,25%", "--size=50%,50%", "--fill=#F00"}, image.Pt(20, 20), red},
		{&DrawRectangle{}, []string{"--point=10,10", "--size=20,20", "--fill=none", "--stroke=#F00", "--stroke-width=4"}, image.Pt(20, 20), white},
		{&DrawRectangle{}, []string{"--point=10,10", "--size=20,20", "--fill=none", "--stroke=#F00", "--stroke-width=4"}, image.Pt(10, 20), red},
		{&DrawRectangle{}, []string{"--point=10,10", "--size=20,20", "--fill=#0F0", "--stroke=#F00", "--stroke-width=4", "--dash=4,4", "--line-cap=round", "--line-join=bevel"}, image.Pt(20, 20), green},
		{&DrawRectangle{}, []string{"--point=10,10", "--size=20,20", "--corner=10", "--fill=#F00"}, image.Pt(10, 10), white},
		{&DrawRectangle{}, []string{"--point=10,18", "--size=20,4", "--rotate=90", "--fill=#F00"}, image.Pt(20, 12), red},
		{&DrawRectangle{}, []string{"--point=10,18", "--size=20,4", "--rotate=90", "--pivot=10,20", "--fill=#F00"}, image.Pt(8, 25), red},
		{&DrawRectangle{}, []string{"--point=0,0", "--size=40,40", "--fill=#F00", "--opacity=0.5"}, image.Pt(20, 20), color.NRGBA{255, 128, 128, 255}},
		{&DrawCircle{}, []string{"--point=20,20", "--radius=10", "--fill=#F00"}, image.Pt(20, 20), red},
		{&DrawCircle{}, []string{"--point=20,20", "--radius=10", "--fill=#F00"}, image.Pt(2, 2), white},
		{&DrawEllipse{}, []string{"--point=20,20", "--radius=15,5", "--fill=#F00"}, image.Pt(32, 20), red},
		{&DrawEllipse{}, []string{"--point=20,20", "--radius=15,5", "--fill=#F00"}, image.Pt(20, 28), white},
		{&DrawArc{}, []string{"--point=20,20", "--radius=10", "--range=0,180", "--stroke-width=3"}, image.Pt(20, 30), blk},
		{&DrawArc{}, []string{"--point=20,20", "--radius=10", "--range=0,180", "--stroke-width=3"}, image.Pt(20, 20), white},
	} {
		d := canvas(t, "--size=40,40", "--fill=#FFF")
		if err := run(t, d, c.op, c.args...); err != nil {
			t.Errorf("%T %v: %v", c.op, c.args, err)
			continue
		}
		if got := at(d, c.point.X, c.point.Y); !near(got, c.want, 2) {
			t.Errorf("%T %v at %v: %v, want %v", c.op, c.args, c.point, got, c.want)
		}
	}
}

func TestText(t *testing.T) {
	dark := func(d *document.Document, r image.Rectangle) bool {
		img := d.Flatten()
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if img.NRGBAAt(x, y).R < 128 {
					return true
				}
			}
		}
		return false
	}
	d := canvas(t, "--size=200,100", "--fill=#FFF")
	if err := run(t, d, &DrawText{}, "--point=0,0", "--text=Hi", "--font-size=40", "--font=go-bold"); err != nil {
		t.Fatal(err)
	}
	if !dark(d, image.Rect(0, 0, 60, 50)) || dark(d, image.Rect(0, 60, 200, 100)) {
		t.Error("top-left text is not in the top-left corner")
	}
	d = canvas(t, "--size=200,100", "--fill=#FFF")
	if err := run(t, d, &DrawText{}, "--point=100%,100%", "--anchor=bottom-right", "--text=Hi", "--font-size=40"); err != nil {
		t.Fatal(err)
	}
	if dark(d, image.Rect(0, 0, 120, 100)) || !dark(d, image.Rect(120, 40, 200, 100)) {
		t.Error("bottom-right text is not in the bottom-right corner")
	}
	d = canvas(t, "--size=200,100", "--fill=#FFF")
	if err := run(t, d, &DrawText{}, "--point=0,0", "--text=one two three four", "--width=60", "--font-size=20", "--align=centre", "--rotate=5"); err != nil {
		t.Fatal(err)
	}
	if !dark(d, image.Rect(0, 40, 70, 100)) {
		t.Error("wrapped text has one line")
	}
	font, err := os.ReadFile("../../_test/Economica/Economica-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	d = canvas(t, "--size=200,100", "--fill=#FFF")
	d.Open = func(name string) (io.ReadCloser, error) {
		if name != "economica.ttf" {
			return nil, os.ErrNotExist
		}
		return io.NopCloser(bytes.NewReader(font)), nil
	}
	if err := run(t, d, &DrawText{}, "--point=0,0", "--text=Hi\nthere", "--font=economica.ttf", "--font-size=30", "--fill=#00F"); err != nil {
		t.Fatal(err)
	}
	if err := (&DrawText{Shape: Text{Font: "missing.ttf", Text: "x"}}).Apply(d); err == nil {
		t.Error("a missing font was accepted")
	}
	d.Open = func(string) (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("not a font")), nil }
	if err := (&DrawText{Shape: Text{Font: "bad.ttf", Text: "x"}}).Apply(d); err == nil {
		t.Error("a bad font was accepted")
	}
}

// files serves images from memory, as Open.
func files(t *testing.T, imgs map[string]image.Image) func(string) (io.ReadCloser, error) {
	t.Helper()
	data := map[string][]byte{}
	for name, img := range imgs {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		data[name] = buf.Bytes()
	}
	return func(name string) (io.ReadCloser, error) {
		b, ok := data[name]
		if !ok {
			return nil, os.ErrNotExist
		}
		return io.NopCloser(bytes.NewReader(b)), nil
	}
}

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []uint8{c.R, c.G, c.B, c.A})
	}
	return img
}

func TestImageAndLayers(t *testing.T) {
	open := files(t, map[string]image.Image{"red.png": solid(10, 10, red), "wide.png": solid(20, 10, red)})
	d := canvas(t, "--size=40,40", "--fill=#FFF")
	d.Open = open
	if err := run(t, d, &Image{}, "--path=red.png", "--point=5,5"); err != nil {
		t.Fatal(err)
	}
	if got := at(d, 7, 7); !near(got, red, 2) {
		t.Errorf("image %v", got)
	}
	if err := run(t, d, &Image{}, "--path=wide.png", "--point=0,30", "--size=10,0", "--opacity=0.5", "--rotate=0"); err != nil {
		t.Fatal(err)
	}
	if got := at(d, 5, 31); !near(got, color.NRGBA{255, 128, 128, 255}, 2) || !near(at(d, 5, 37), white, 2) {
		t.Errorf("scaled image %v %v", got, at(d, 5, 37))
	}
	if err := (&Image{Path: "missing.png"}).Apply(d); err == nil {
		t.Error("a missing image was accepted")
	}

	// NEW LAYER ... FROM: a layer holding the image, right above the active one
	d = canvas(t, "--size=40,40", "--fill=#FFF")
	d.Open = open
	if err := run(t, d, &LayerFrom{Name: "red"}, "--path=red.png", "--point=10,10", "--opacity=0.5", "--blend=multiply"); err != nil {
		t.Fatal(err)
	}
	if len(d.Layers) != 2 || d.Active().Name != "red" || d.Active().Opacity != 0.5 || d.Active().Image.NRGBAAt(0, 0).A != 0 {
		t.Errorf("NEW LAYER FROM made %d layers, active %+v", len(d.Layers), d.Active())
	}
	if got := at(d, 12, 12); !near(got, color.NRGBA{255, 128, 128, 255}, 2) {
		t.Errorf("loaded layer %v", got)
	}
	if err := (&LayerFrom{Name: "x", Image: Image{Path: "red.png", Opacity: 2}}).Apply(d); err == nil {
		t.Error("opacity 2 was accepted")
	}
	// the first layer from an image is the image, without point or size
	e := document.Empty(document.DefaultLimits)
	e.Open = open
	if err := run(t, e, &LayerFrom{Name: "first"}, "--path=red.png", "--point=1,1"); err == nil {
		t.Error("a first layer with a point was accepted")
	}
	if err := run(t, e, &LayerFrom{Name: "first"}, "--path=red.png"); err != nil || e.Active().Name != "first" || !near(at(e, 0, 0), red, 0) {
		t.Errorf("a first layer from an image: %v", err)
	}
	if err := (&MergeLayer{}).Apply(e); err == nil {
		t.Error("the lowest layer was merged down")
	}

	if err := run(t, d, &NewLayer{Name: "glow"}, "--opacity=0.5", "--blend=screen", "--fill=#00F"); err != nil || d.Active().Blend != "screen" {
		t.Fatal(err)
	}
	if got := d.Active().Image.NRGBAAt(0, 0); got != (color.NRGBA{0, 0, 255, 255}) {
		t.Errorf("a filled layer %v", got)
	}
	if err := (&NewLayer{Name: "x", Opacity: 2, Blend: "normal"}).Apply(d); err == nil {
		t.Error("opacity 2 was accepted")
	}
	if err := run(t, d, &NewLayer{Name: "x"}, "--size=4,4"); err == nil {
		t.Error("a later layer with a size was accepted")
	}
	e = document.Empty(document.DefaultLimits)
	for _, args := range [][]string{nil, {"--size=50%,50%"}, {"--size=20000,20000"}} {
		if err := run(t, e, &NewLayer{Name: "x"}, args...); err == nil {
			t.Errorf("a first layer with %v was accepted", args)
		}
	}
	var l NewLayer
	if _, err := flags.NewParser(&l, flags.None).ParseArgs([]string{"--blend=sparkle"}); err == nil {
		t.Error("an unknown blend mode was accepted")
	}
}

func TestTransforms(t *testing.T) {
	d := canvas(t, "--size=40,20", "--fill=#FFF")
	_ = run(t, d, &DrawRectangle{}, "--size=10,20", "--fill=#F00")
	_ = run(t, d, &NewLayer{Name: "top"})

	if err := run(t, d, &FlipImage{}, "--axis=horizontal"); err != nil {
		t.Fatal(err)
	}
	if !near(at(d, 35, 10), red, 2) || !near(at(d, 2, 10), white, 2) {
		t.Error("flip")
	}
	if err := run(t, d, &FlipImage{}, "--axis=vertical"); err != nil || !near(at(d, 35, 10), red, 2) {
		t.Errorf("flip vertical %v", err)
	}
	if err := run(t, d, &ScaleImage{}, "--factor=0.5"); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 20 || h != 10 || d.Layers[1].Image.Bounds().Dx() != 20 {
		t.Errorf("scaled to %dx%d", w, h)
	}
	if err := run(t, d, &ScaleImage{}, "--size=40,0"); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 40 || h != 20 {
		t.Errorf("scaled to %dx%d", w, h)
	}
	for _, s := range []ScaleImage{{}, {Factor: -1}, {Factor: 1e6}, {Factor: 2, Size: value.Size{W: value.Length{V: 1}}}} {
		if err := s.Apply(d); err == nil {
			t.Errorf("%+v accepted", s)
		}
	}
	if err := run(t, d, &CropRectangle{}, "--point=50%,0", "--size=20,20"); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 20 || h != 20 || !near(at(d, 15, 10), red, 2) {
		t.Errorf("crop %dx%d %v", w, h, at(d, 15, 10))
	}
	if err := (&CropRectangle{Point: value.Point{X: value.Length{V: 100}}, Size: value.Size{W: value.Length{V: 5}, H: value.Length{V: 5}}}).Apply(d); err == nil {
		t.Error("a crop outside the image was accepted")
	}
	if err := run(t, d, &RotateImage{}, "--angle=90", "--resize"); err != nil {
		t.Fatal(err)
	}
	if err := run(t, d, &RotateImage{}, "--angle=90", "--pivot=0,0"); err != nil {
		t.Fatal(err)
	}
	var r RotateImage
	parse(t, &r, "--angle=10", "--resize", "--pivot=1,1")
	if r.Apply(d) == nil {
		t.Error("--pivot with --resize was accepted")
	}
}

func TestBuiltinFont(t *testing.T) {
	if !BuiltinFont("go-bold") || BuiltinFont("economica.ttf") {
		t.Error("BuiltinFont")
	}
}
