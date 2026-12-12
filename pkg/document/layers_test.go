package document

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// names gives the order of the layers, the lowest first, the active one in
// capitals and hidden ones in brackets: "a B [c]".
func names(d *Document) string {
	var out []string
	for _, l := range d.Layers {
		n := l.Name
		if l == d.Active() {
			n = strings.ToUpper(n)
		}
		if l.Hidden {
			n = "[" + n + "]"
		}
		out = append(out, n)
	}
	return strings.Join(out, " ")
}

// layers gives a document of layers without pixels, as the checker uses.
func layers(t *testing.T, max int, ns ...string) *Document {
	t.Helper()
	d := Empty(Limits{MaxPixels: 100, MaxLayers: max})
	for _, n := range ns {
		if err := d.Insert(&Layer{Name: n, Opacity: 1, Blend: "normal"}, d.Index(d.Active())); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func find(t *testing.T, d *Document, name string) int {
	t.Helper()
	i, err := d.Find(name)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

// AC-17, on layers without pixels: the order, the active layer, the names.
func TestLayers(t *testing.T) {
	d := layers(t, 6, "a", "b", "c")
	if got := names(d); got != "a b C" {
		t.Fatalf("new layers: %s", got)
	}
	// a new layer goes right above the active one
	d.Pick(find(t, d, "A"))
	if err := d.Insert(&Layer{Name: "n"}, d.Index(d.Active())); err != nil || names(d) != "a N b c" {
		t.Errorf("insert above the active: %s %v", names(d), err)
	}
	for _, name := range []string{"b", " B ", "N"} {
		if err := d.Insert(&Layer{Name: name}, 0); err == nil || !strings.Contains(err.Error(), "taken") {
			t.Errorf("%q: %v", name, err)
		}
	}
	if _, err := d.Find("nope"); err == nil || !strings.Contains(err.Error(), `no layer "nope"`) {
		t.Errorf("an unknown name: %v", err)
	}
	// the copy goes right above its source, keeps its settings unless given, and is active
	d.Layers[find(t, d, "b")].Opacity, d.Layers[find(t, d, "b")].Blend = 0.5, "multiply"
	if err := d.Duplicate(find(t, d, "b"), "b2", nil, ""); err != nil || names(d) != "a n b B2 c" {
		t.Errorf("duplicate: %s %v", names(d), err)
	}
	if l := d.Active(); l.Opacity != 0.5 || l.Blend != "multiply" {
		t.Errorf("the copy's settings: %+v", l)
	}
	half := 0.25
	if err := d.Duplicate(find(t, d, "b"), "b3", &half, "screen"); err != nil || d.Active().Opacity != 0.25 || d.Active().Blend != "screen" {
		t.Errorf("duplicate with settings: %+v %v", d.Active(), err)
	}
	// b3 is right above b
	if err := d.Delete(find(t, d, "b3")); err != nil || names(d) != "a n B b2 c" {
		t.Errorf("delete the active: %s %v", names(d), err)
	}
	d.Pick(find(t, d, "b2"))
	// stacking keeps the active layer
	for _, c := range []struct {
		to   func() int
		want string
	}{
		{func() int { return 0 }, "B2 a n b c"},
		{func() int { return len(d.Layers) - 1 }, "a n b c B2"},
	} {
		if err := d.Restack(find(t, d, "b2"), c.to()); err != nil || names(d) != c.want {
			t.Errorf("restack: %s %v, want %s", names(d), err, c.want)
		}
	}
	if err := d.Rename(find(t, d, "b2"), "e"); err != nil || names(d) != "a n b c E" {
		t.Errorf("rename: %s %v", names(d), err)
	}
	if err := d.Rename(find(t, d, "e"), "A"); err == nil {
		t.Error("renamed to a name taken")
	}
	if err := d.Rename(find(t, d, "e"), "E"); err != nil {
		t.Errorf("renamed to its own name in other capitals: %v", err)
	}
	// hiding or deleting the active layer makes the one below active, the one above for the lowest
	d.Hide(find(t, d, "e"))
	if names(d) != "a n b C [E]" {
		t.Errorf("hide the active: %s", names(d))
	}
	d.Show(find(t, d, "e"))
	d.Pick(0)
	if err := d.Delete(0); err != nil || names(d) != "N b c E" {
		t.Errorf("delete the lowest, active: %s %v", names(d), err)
	}
	// merging: onto a layer apart, which stays where it is and becomes active
	if err := d.Merge(find(t, d, "e"), find(t, d, "n")); err != nil || names(d) != "N b c" {
		t.Errorf("merge apart: %s %v", names(d), err)
	}
	d.Hide(find(t, d, "b"))
	for _, c := range []struct{ src, dst, want string }{
		{"c", "c", "onto itself"},
		{"b", "n", "hidden"},
		{"c", "b", "hidden"},
	} {
		if err := d.Merge(find(t, d, c.src), find(t, d, c.dst)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("merge %s onto %s: %v, want %q", c.src, c.dst, err, c.want)
		}
	}
	// FLATTEN: the visible layers into the lowest visible one; hidden ones stay
	d.Layers[find(t, d, "n")].Opacity = 0.5
	if err := d.FlattenLayers(); err != nil || names(d) != "N [b]" {
		t.Errorf("flatten: %s %v", names(d), err)
	}
	if l := d.Active(); l.Opacity != 1 || l.Blend != "normal" {
		t.Errorf("flattened: %+v", l)
	}
	if got := d.Visible(); len(got) != 1 || got[0] != "n" {
		t.Errorf("visible: %v", got)
	}
	d.Hide(0)
	if err := d.FlattenLayers(); err == nil {
		t.Error("flattened no visible layer")
	}
	if err := d.Delete(find(t, d, "b")); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete(0); err == nil || !strings.Contains(err.Error(), "only layer") {
		t.Errorf("deleted the only layer: %v", err)
	}
	d.Hide(0) // the only layer stays active
	if names(d) != "[N]" {
		t.Errorf("hide the only layer: %s", names(d))
	}
	// the limit counts hidden layers
	d = layers(t, 2, "a", "b")
	d.Hide(1)
	if err := d.Insert(&Layer{Name: "c"}, 1); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Errorf("the limit: %v", err)
	}
	if err := d.Insert(&Layer{Name: ""}, 1); err == nil {
		t.Error("a layer without a name")
	}
}

// The pixels: a merge between two layers apart, FLATTEN and what is written.
func TestMergePixels(t *testing.T) {
	d, err := New(2, 1, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	fill := func(l *Layer, c color.NRGBA) {
		for x := range 2 {
			l.Image.SetNRGBA(x, 0, c)
		}
	}
	fill(d.Active(), color.NRGBA{255, 255, 255, 255})
	red, _ := d.Push("red", 0.5, "normal")
	fill(red, color.NRGBA{255, 0, 0, 255})
	blue, _ := d.Push("blue", 1, "normal")
	blue.Image.SetNRGBA(1, 0, color.NRGBA{0, 0, 255, 255})
	// blue onto base, under red: red's half shows over it
	if err := d.Merge(find(t, d, "blue"), find(t, d, "base")); err != nil {
		t.Fatal(err)
	}
	if d.Active().Name != "base" || len(d.Layers) != 2 || red.Image.NRGBAAt(0, 0) != (color.NRGBA{255, 0, 0, 255}) {
		t.Errorf("merge apart: %s", names(d))
	}
	if got := d.Layers[0].Image.NRGBAAt(1, 0); got != (color.NRGBA{0, 0, 255, 255}) {
		t.Errorf("merged pixel %v", got)
	}
	d.Hide(find(t, d, "red"))
	if got := d.Flatten().NRGBAAt(0, 0); got != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("a hidden layer was written: %v", got)
	}
	d.Show(find(t, d, "red"))
	want := d.Flatten()
	if err := d.FlattenLayers(); err != nil || len(d.Layers) != 1 {
		t.Fatal(names(d), err)
	}
	if got := d.Layers[0].Image; string(got.Pix) != string(want.Pix) {
		t.Errorf("FLATTEN %v, the written image %v", got.Pix, want.Pix)
	}
	if got := d.Layers[0].Image.NRGBAAt(0, 0); got.R != 255 || got.G < 126 || got.G > 129 {
		t.Errorf("half red over white: %v", got)
	}
	// the lowest layer's own opacity counts in what is written
	d.Layers[0].Opacity = 0.5
	if got := d.Flatten().NRGBAAt(0, 0); got.A < 126 || got.A > 129 {
		t.Errorf("a half-opaque lowest layer: %v", got)
	}
	var _ image.Image = d.Flatten()
}
