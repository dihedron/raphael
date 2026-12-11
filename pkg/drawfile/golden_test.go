package drawfile

import (
	"bytes"
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

var update = flag.Bool("update", false, "rewrite the golden images")

// card runs testdata/card/card.raph in a copy of its directory, and gives the
// PNG it writes and what it writes to standard output.
func card(t *testing.T, args map[string]string) (*image.NRGBA, []byte) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"card.raph", "portrait.jpg"} {
		data, err := os.ReadFile(filepath.Join("testdata", "card", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	src, _ := os.ReadFile(filepath.Join(dir, "card.raph")) //nolint:gosec // a test file
	instrs, err := Parse(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	prog, err := Compile(instrs, Options{Dir: dir, Args: args, Limits: document.DefaultLimits, Stdout: &stdout})
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "card.png")) //nolint:gosec // a test file
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return document.ToNRGBA(img), stdout.Bytes()
}

// AC-1: the example of the spec matches its golden image within 2 a
// channel; with another name only the text changes.
func TestGolden(t *testing.T) {
	got, jpeg := card(t, map[string]string{})
	if !bytes.HasPrefix(jpeg, []byte{0xFF, 0xD8}) {
		t.Error("no JPEG on standard output")
	}
	golden := filepath.Join("testdata", "card", "golden.png")
	if *update {
		var buf bytes.Buffer
		if err := png.Encode(&buf, got); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(golden) //nolint:gosec // a test file
	if err != nil {
		t.Fatalf("%v (go test ./pkg/drawfile -run TestGolden -update writes it)", err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	want := document.ToNRGBA(img)
	if got.Rect != want.Rect {
		t.Fatalf("size %v, want %v", got.Rect, want.Rect)
	}
	bad := 0
	for i := range got.Pix {
		if d := int(got.Pix[i]) - int(want.Pix[i]); d > 2 || d < -2 {
			bad++
		}
	}
	if bad > 0 {
		t.Errorf("%d channels differ from the golden image by more than 2", bad)
	}

	// another name changes only the pixels round the text
	ada, _ := card(t, map[string]string{"name": "Ada"})
	r := image.Rectangle{}
	for i := 0; i < len(got.Pix); i += 4 {
		if !bytes.Equal(got.Pix[i:i+4], ada.Pix[i:i+4]) {
			x, y := (i/4)%got.Rect.Dx(), (i/4)/got.Rect.Dx()
			r = r.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	text := image.Rect(400, 100, 800, 220) // point 50%,30%, 72 points high
	if r.Empty() || !r.In(text) {
		t.Errorf("with name=Ada the image changes in %v, not only round the text %v", r, text)
	}
}
