package ops

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

func TestNewShapes(t *testing.T) {
	for _, c := range []struct {
		op    Op
		args  []string
		point image.Point
		want  color.NRGBA
	}{
		{&DrawLine{}, []string{"--from=0,20", "--to=40,20", "--stroke-width=3"}, image.Pt(20, 20), blk},
		{&DrawLine{}, []string{"--from=0,20", "--to=40,20", "--stroke-width=3"}, image.Pt(20, 25), white},
		{&DrawPolyline{}, []string{"--points=0,0 20,20 40,0", "--stroke-width=3"}, image.Pt(20, 20), blk},
		{&DrawPolyline{}, []string{"--points=0,0 20,20 40,0", "--stroke-width=3"}, image.Pt(20, 2), white}, // open: no closing line
		{&DrawPolygon{}, []string{"--points=0,0 40,0 20,40", "--fill=#F00"}, image.Pt(20, 10), red},
		{&DrawPolygon{}, []string{"--points=0,0 40,0 20,40", "--fill=#F00"}, image.Pt(3, 35), white},
		{&DrawRegularPolygon{}, []string{"--point=20,20", "--radius=18", "--sides=4", "--fill=#F00"}, image.Pt(20, 5), red},
		{&DrawRegularPolygon{}, []string{"--point=20,20", "--radius=18", "--sides=4", "--fill=#F00"}, image.Pt(5, 5), white},
		{&DrawStar{}, []string{"--point=20,20", "--points=5", "--radius=19,6", "--fill=#F00"}, image.Pt(20, 6), red},
		{&DrawStar{}, []string{"--point=20,20", "--points=5", "--radius=19,6", "--fill=#F00"}, image.Pt(20, 20), red},
		{&DrawStar{}, []string{"--point=20,20", "--points=5", "--radius=19,6", "--fill=#F00"}, image.Pt(12, 8), white},
		{&DrawSector{}, []string{"--point=20,20", "--radius=15", "--range=0,90", "--fill=#F00"}, image.Pt(26, 26), red},
		{&DrawSector{}, []string{"--point=20,20", "--radius=15", "--range=0,90", "--fill=#F00"}, image.Pt(14, 14), white},
		{&DrawRing{}, []string{"--point=20,20", "--radius=18,8", "--fill=#F00"}, image.Pt(20, 6), red},
		{&DrawRing{}, []string{"--point=20,20", "--radius=18,8", "--fill=#F00"}, image.Pt(20, 20), white},
		{&DrawPath{}, []string{"--d=M5 5 H35 V35 H5 Z", "--fill=#F00"}, image.Pt(20, 20), red},
		{&DrawPath{}, []string{"--d=M0 20 A20 20 0 0 1 40 20 Z", "--fill=#F00"}, image.Pt(20, 5), red},
		{&DrawPath{}, []string{"--d=M0 20 A20 20 0 0 1 40 20 Z", "--fill=#F00"}, image.Pt(20, 30), white},
		{&DrawPath{}, []string{"--d=M0 20 Q20 0 40 20", "--fill=none", "--stroke=#F00", "--stroke-width=3"}, image.Pt(20, 10), red},
		{&DrawPath{}, []string{"--d=M0 20 C10 0 30 0 40 20", "--fill=none", "--stroke=#F00", "--stroke-width=3"}, image.Pt(20, 5), red},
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
	for _, c := range []struct {
		op   Op
		args []string
	}{
		{&DrawPolyline{}, []string{"--points=1,1"}},
		{&DrawPolygon{}, []string{"--points=1,1 2,2"}},
		{&DrawRegularPolygon{}, []string{"--point=1,1", "--radius=1", "--sides=2"}},
		{&DrawStar{}, []string{"--point=1,1", "--radius=1", "--points=5"}},
		{&DrawStar{}, []string{"--point=1,1", "--radius=2,1", "--points=2"}},
		{&DrawRing{}, []string{"--point=1,1", "--radius=1"}},
	} {
		if err := run(t, canvas(t, "--size=4,4"), c.op, c.args...); err == nil {
			t.Errorf("%T %v accepted", c.op, c.args)
		}
	}
}

// layer gives a document whose top layer is a red square at 10,10 to 30,30 on
// transparent.
func layer(t *testing.T) *document.Document {
	t.Helper()
	d := canvas(t, "--size=40,40", "--fill=#FFF")
	if err := run(t, d, &NewLayer{Name: "layer"}); err != nil {
		t.Fatal(err)
	}
	if err := run(t, d, &DrawRectangle{}, "--point=10,10", "--size=20,20", "--fill=#F00"); err != nil {
		t.Fatal(err)
	}
	return d
}

func alpha(d *document.Document, x, y int) uint8 { return d.Active().Image.NRGBAAt(x, y).A }

// AC-7
func TestMaskAndCrop(t *testing.T) {
	d := canvas(t, "--size=100,100", "--fill=#F00")
	if err := run(t, d, &MaskCircle{}, "--point=50,50", "--radius=50"); err != nil {
		t.Fatal(err)
	}
	if alpha(d, 50, 50) != 255 || alpha(d, 2, 2) != 0 {
		t.Errorf("mask circle: centre %d, corner %d", alpha(d, 50, 50), alpha(d, 2, 2))
	}
	d = canvas(t, "--size=100,100", "--fill=#F00")
	if err := run(t, d, &MaskCircle{}, "--point=50,50", "--radius=50", "--invert"); err != nil {
		t.Fatal(err)
	}
	if alpha(d, 50, 50) != 0 || alpha(d, 2, 2) != 255 {
		t.Errorf("inverted mask: centre %d, corner %d", alpha(d, 50, 50), alpha(d, 2, 2))
	}
	d = canvas(t, "--size=100,100", "--fill=#F00")
	if err := run(t, d, &MaskRectangle{}, "--point=0,0", "--size=50,100", "--feather=10"); err != nil {
		t.Fatal(err)
	}
	if a := alpha(d, 50, 50); a < 64 || a > 192 {
		t.Errorf("feathered edge: %d", a)
	}
	if alpha(d, 25, 50) < 250 || alpha(d, 95, 50) != 0 {
		t.Errorf("feather: inside %d, outside %d", alpha(d, 25, 50), alpha(d, 95, 50))
	}
	d = canvas(t, "--size=100,100", "--fill=#F00")
	if err := run(t, d, &MaskText{}, "--point=0,0", "--text=MMMM", "--font=go-bold", "--font-size=60"); err != nil {
		t.Fatal(err)
	}
	if alpha(d, 99, 99) != 0 {
		t.Error("text mask kept a corner")
	}

	d = canvas(t, "--size=300,200", "--fill=#F00")
	if err := run(t, d, &CropCircle{}, "--point=50,50", "--radius=50"); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 100 || h != 100 {
		t.Errorf("crop circle: %dx%d", w, h)
	}
	if at(d, 2, 2).A != 0 || at(d, 50, 50) != red {
		t.Errorf("crop circle: corner %v, centre %v", at(d, 2, 2), at(d, 50, 50))
	}
	if err := run(t, d, &CropStar{}, "--point=500,500", "--points=5", "--radius=10,5"); err == nil {
		t.Error("a crop outside the image was accepted")
	}
	if err := run(t, d, &CropAuto{}); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 100 || h != 100 {
		t.Errorf("crop auto of a full circle: %dx%d", w, h)
	}
	d = layer(t)
	d.Layers[0].Image = canvas(t, "--size=40,40").Layers[0].Image
	if err := run(t, d, &CropAuto{}); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 20 || h != 20 {
		t.Errorf("crop auto: %dx%d", w, h)
	}
	if err := run(t, canvas(t, "--size=4,4"), &CropAuto{}); err == nil {
		t.Error("crop auto of a transparent image was accepted")
	}
}

// AC-17, the layer instructions as operations; the order and the active
// layer are tested in pkg/document.
func TestLayerInstructions(t *testing.T) {
	d := layer(t) // base, layer (active)
	names := func() string {
		s := ""
		for _, l := range d.Layers {
			n := l.Name[:1]
			if l == d.Active() {
				n = strings.ToUpper(n)
			}
			s += n
		}
		return s
	}
	if err := run(t, d, &DuplicateLayer{As: "copy"}, "--opacity=0.5"); err != nil {
		t.Fatal(err)
	}
	if names() != "blC" || d.Active().Opacity != 0.5 || alpha(d, 20, 20) != 255 {
		t.Errorf("duplicate: %s %+v", names(), d.Active())
	}
	if err := run(t, d, &DuplicateLayer{As: "x"}, "--opacity=2"); err == nil {
		t.Error("opacity 2 accepted")
	}
	if err := run(t, d, &SetLayer{Target: Target{Layer: "layer"}}, "--blend=multiply", "--opacity=0.25"); err != nil {
		t.Fatal(err)
	}
	if l := d.Layers[1]; l.Blend != "multiply" || l.Opacity != 0.25 || names() != "blC" {
		t.Errorf("set: %+v", l)
	}
	if err := run(t, d, &SetLayer{}, "--opacity=2"); err == nil {
		t.Error("opacity 2 accepted")
	}
	for _, c := range []struct {
		op   Op
		want string
	}{
		{&StackLayer{Where: "bottom"}, "Cbl"},
		{&StackLayer{Where: "top"}, "blC"},
		{&StackLayer{Where: "below", Other: "base"}, "Cbl"},
		{&StackLayer{Where: "above", Other: "base"}, "bCl"},
		{&StackLayer{Where: "above", Other: "layer"}, "blC"},
		{&StackLayer{Target: Target{Layer: "base"}, Where: "above", Other: "copy"}, "lCb"},
		{&StackLayer{Target: Target{Layer: "base"}, Where: "below", Other: "layer"}, "blC"},
		{&PickLayer{Target: Target{Layer: "base"}}, "Blc"},
		{&RenameLayer{Target: Target{Layer: "copy"}, As: "echo"}, "Ble"},
		{&HideLayer{}, "bLe"},
		{&ShowLayer{Target: Target{Layer: "base"}}, "bLe"},
		{&MergeLayer{Target: Target{Layer: "echo"}, Onto: "base"}, "Bl"},
		{&MergeLayer{Target: Target{Layer: "layer"}}, "B"},
	} {
		if err := c.op.Apply(d); err != nil || names() != c.want {
			t.Errorf("%T %+v: %s %v, want %s", c.op, c.op, names(), err, c.want)
		}
	}
	_ = run(t, d, &NewLayer{Name: "n"})
	if err := (&DeleteLayer{}).Apply(d); err != nil || names() != "B" {
		t.Errorf("delete: %s %v", names(), err)
	}
	for _, op := range []Op{
		&StackLayer{Where: "above", Other: "base"},
		&StackLayer{Where: "above", Other: "nope"},
		&PickLayer{Target: Target{Layer: "nope"}},
		&MergeLayer{Onto: "nope"},
		&MergeLayer{Target: Target{Layer: "nope"}},
		&DeleteLayer{},
		&RenameLayer{As: ""},
		&DuplicateLayer{Target: Target{Layer: "nope"}, As: "x"},
		&SetLayer{Target: Target{Layer: "nope"}},
		&HideLayer{Target: Target{Layer: "nope"}},
		&ShowLayer{Target: Target{Layer: "nope"}},
		&DeleteLayer{Target: Target{Layer: "nope"}},
		&RenameLayer{Target: Target{Layer: "nope"}, As: "x"},
		&StackLayer{Target: Target{Layer: "nope"}, Where: "top"},
		&MoveLayer{Target: Target{Layer: "nope"}},
	} {
		if op.Apply(d) == nil {
			t.Errorf("%T %+v was accepted", op, op)
		}
	}
	if err := (Target{}).Check(document.Empty(document.DefaultLimits)); err == nil {
		t.Error("the active layer of no layer")
	}
	if err := (&Flatten{}).Apply(d); err != nil || len(d.Layers) != 1 {
		t.Errorf("flatten: %v", err)
	}
}

// A layer named in a transform is transformed, and the active layer stays.
func TestNamedTransform(t *testing.T) {
	d := layer(t)
	if err := run(t, d, &MoveLayer{Target: Target{Layer: "base"}}, "--offset=0,30"); err != nil {
		t.Fatal(err)
	}
	if d.Active().Name != "layer" || alpha(d, 20, 20) != 255 || d.Layers[0].Image.NRGBAAt(5, 5).A != 0 {
		t.Errorf("MOVE LAYER base: active %s", d.Active().Name)
	}
}

// CROP (invert: true) clears the inside on every layer and keeps the size.
func TestCropInvert(t *testing.T) {
	for _, c := range []struct {
		op   Op
		args []string
	}{
		{&CropCircle{}, []string{"--point=20,20", "--radius=10", "--invert"}},
		{&CropRectangle{}, []string{"--point=10,10", "--size=20,20", "--invert"}},
	} {
		d := layer(t)
		if err := run(t, d, c.op, c.args...); err != nil {
			t.Fatal(err)
		}
		if w, h := d.Size(); w != 40 || h != 40 {
			t.Errorf("%T: %dx%d", c.op, w, h)
		}
		if alpha(d, 20, 20) != 0 || d.Layers[0].Image.NRGBAAt(20, 20).A != 0 || d.Layers[0].Image.NRGBAAt(2, 2).A != 255 {
			t.Errorf("%T: the inside is kept, or the outside cleared", c.op)
		}
	}
}

func TestLayerTransforms(t *testing.T) {
	for _, c := range []struct {
		op        Op
		args      []string
		in, out   image.Point // red after, transparent after
		inA, outA uint8
	}{
		{&MoveLayer{}, []string{"--offset=5,-5"}, image.Pt(34, 5), image.Pt(12, 28), 255, 0},
		{&MoveLayer{}, []string{"--offset=25%,0"}, image.Pt(39, 20), image.Pt(15, 20), 255, 0},
		{&RotateLayer{}, []string{"--angle=45"}, image.Pt(20, 8), image.Pt(11, 11), 255, 0},
		{&RotateLayer{}, []string{"--angle=90", "--pivot=10,10"}, image.Pt(5, 20), image.Pt(20, 20), 255, 0},
		{&ScaleLayer{}, []string{"--factor=0.5"}, image.Pt(20, 20), image.Pt(12, 12), 255, 0},
		{&ScaleLayer{}, []string{"--factor=2,1", "--pivot=10,10"}, image.Pt(45-10, 20), image.Pt(20, 35), 255, 0},
		{&FlipLayer{}, []string{"--axis=horizontal"}, image.Pt(20, 20), image.Pt(5, 5), 255, 0},
		{&ShearLayer{}, []string{"--angle=45,0"}, image.Pt(15, 12), image.Pt(25, 12), 255, 0},
	} {
		d := layer(t)
		if err := run(t, d, c.op, c.args...); err != nil {
			t.Errorf("%T %v: %v", c.op, c.args, err)
			continue
		}
		if a := alpha(d, c.in.X, c.in.Y); a != c.inA {
			t.Errorf("%T %v at %v: alpha %d, want %d", c.op, c.args, c.in, a, c.inA)
		}
		if a := alpha(d, c.out.X, c.out.Y); a != c.outA {
			t.Errorf("%T %v at %v: alpha %d, want %d", c.op, c.args, c.out, a, c.outA)
		}
		if w, h := d.Size(); w != 40 || h != 40 {
			t.Errorf("%T changed the canvas: %dx%d", c.op, w, h)
		}
	}
	// a flip of an asymmetric layer
	d := canvas(t, "--size=40,40")
	_ = run(t, d, &DrawRectangle{}, "--point=0,0", "--size=10,40", "--fill=#F00")
	_ = run(t, d, &FlipLayer{}, "--axis=horizontal")
	if alpha(d, 35, 20) != 255 || alpha(d, 5, 20) != 0 {
		t.Error("flip layer")
	}
	for _, c := range []struct {
		op   Op
		args []string
	}{
		{&ScaleLayer{}, []string{"--factor=0"}},
		{&ShearLayer{}, []string{"--angle=90"}},
	} {
		if err := run(t, layer(t), c.op, c.args...); err == nil {
			t.Errorf("%T %v accepted", c.op, c.args)
		}
	}
}

// AC-6: a blurred red disc on transparent has no dark fringe.
func TestBlurFringe(t *testing.T) {
	d := canvas(t, "--size=60,60")
	_ = run(t, d, &DrawCircle{}, "--point=30,30", "--radius=15", "--fill=#F00")
	if err := run(t, d, &Blur{}, "--radius=6"); err != nil {
		t.Fatal(err)
	}
	img := d.Active().Image
	for i := 0; i < len(img.Pix); i += 4 {
		if a := img.Pix[i+3]; a > 8 && (img.Pix[i] < 250 || img.Pix[i+1] > 5 || img.Pix[i+2] > 5) {
			t.Fatalf("pixel %d: %v", i/4, img.Pix[i:i+4])
		}
	}
	if a := img.NRGBAAt(48, 30).A; a == 0 || a == 255 {
		t.Errorf("the edge is not soft: %d", a)
	}
	if err := run(t, d, &Blur{}, "--radius=1001"); err == nil {
		t.Error("a radius of 1001 was accepted")
	}
	if err := run(t, d, &Unsharp{}, "--radius=251"); err == nil {
		t.Error("an unsharp radius of 251 was accepted")
	}
}

func TestFilters(t *testing.T) {
	// a half-transparent grey: colour filters act on its straight colour and
	// keep its alpha
	grey := func() *document.Document { return canvas(t, "--size=8,8", "--fill=#80808080") }
	for _, c := range []struct {
		op   Op
		args []string
		want color.NRGBA
	}{
		{&Invert{}, nil, color.NRGBA{127, 127, 127, 128}},
		{&Grayscale{}, nil, color.NRGBA{128, 128, 128, 128}},
		{&Brightness{}, []string{"--amount=1"}, color.NRGBA{255, 255, 255, 128}},
		{&Threshold{}, []string{"--level=200"}, color.NRGBA{0, 0, 0, 128}},
		{&Threshold{}, []string{"--level=100"}, color.NRGBA{255, 255, 255, 128}},
		{&Tint{}, []string{"--fill=#F00", "--amount=1"}, color.NRGBA{255, 0, 0, 128}},
		{&Gamma{}, []string{"--amount=1"}, color.NRGBA{128, 128, 128, 128}},
		{&Noise{}, []string{"--amount=0"}, color.NRGBA{128, 128, 128, 128}},
	} {
		d := grey()
		if err := run(t, d, c.op, c.args...); err != nil {
			t.Errorf("%T: %v", c.op, err)
			continue
		}
		if got := d.Active().Image.NRGBAAt(4, 4); !near(got, c.want, 1) {
			t.Errorf("%T %v: %v, want %v", c.op, c.args, got, c.want)
		}
	}
	// the others run, and keep the alpha
	for _, c := range []struct {
		op   Op
		args []string
	}{
		{&Sharpen{}, nil}, {&Unsharp{}, nil}, {&Emboss{}, nil}, {&Edges{}, nil},
		{&Contrast{}, []string{"--amount=0.5"}}, {&Saturation{}, []string{"--amount=-1"}},
		{&Hue{}, []string{"--angle=90"}}, {&Sepia{}, nil}, {&Noise{}, []string{"--monochrome"}},
	} {
		d := canvas(t, "--size=8,8", "--fill=#33669980")
		if err := run(t, d, c.op, c.args...); err != nil {
			t.Errorf("%T: %v", c.op, err)
		}
	}
	// noise is the same for the same seed
	a, b := grey(), grey()
	_ = run(t, a, &Noise{}, "--seed=7")
	_ = run(t, b, &Noise{}, "--seed=7")
	if string(a.Active().Image.Pix) != string(b.Active().Image.Pix) {
		t.Error("noise differs for one seed")
	}
	for _, c := range []struct {
		op   Op
		args []string
	}{
		{&Brightness{}, []string{"--amount=2"}},
		{&Gamma{}, []string{"--amount=0"}},
		{&Threshold{}, []string{"--level=256"}},
		{&Noise{}, []string{"--amount=2"}},
		{&Tint{}, []string{"--fill=#F00", "--amount=-1"}},
		{&Unsharp{}, []string{"--radius=-1"}},
		{&Shadow{}, []string{"--radius=1001"}},
	} {
		if err := run(t, grey(), c.op, c.args...); err == nil {
			t.Errorf("%T %v accepted", c.op, c.args)
		}
	}
}

func TestShadow(t *testing.T) {
	d := layer(t)
	if err := run(t, d, &Shadow{}, "--offset=6,6", "--radius=0", "--fill=#0000FF"); err != nil {
		t.Fatal(err)
	}
	top := d.Active().Image
	if got := top.NRGBAAt(20, 20); got != red {
		t.Errorf("the layer is not on top of its shadow: %v", got)
	}
	if got := top.NRGBAAt(33, 33); got != (color.NRGBA{0, 0, 255, 255}) {
		t.Errorf("shadow: %v", got)
	}
	if got := top.NRGBAAt(5, 5); got.A != 0 {
		t.Errorf("outside: %v", got)
	}
	if err := run(t, layer(t), &Shadow{}); err != nil {
		t.Errorf("blurred shadow: %v", err)
	}
}

func TestExtend(t *testing.T) {
	d := layer(t)
	if err := run(t, d, &ExtendImage{}, "--border=10,0,0,5", "--fill=#00F"); err != nil {
		t.Fatal(err)
	}
	if w, h := d.Size(); w != 45 || h != 50 {
		t.Fatalf("size %dx%d", w, h)
	}
	if got := at(d, 2, 2); got != (color.NRGBA{0, 0, 255, 255}) {
		t.Errorf("border %v", got)
	}
	if got := at(d, 25, 30); got != red {
		t.Errorf("moved content %v", got)
	}
	if got := at(d, 10, 15); got != white {
		t.Errorf("base %v", got)
	}
	if alpha(d, 2, 2) != 0 {
		t.Error("the border shows on an upper layer")
	}
	if err := run(t, layer(t), &ExtendImage{}, "--border=10%"); err != nil {
		t.Fatal(err)
	}
	if err := run(t, canvas(t, "--size=4,4"), &ExtendImage{}, "--border=100000"); err == nil {
		t.Error("an extension past the limit was accepted")
	}
}
