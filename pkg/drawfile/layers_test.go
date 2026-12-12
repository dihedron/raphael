package drawfile

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

// AC-17, §5: every error of the layers is found by the check, with its line.
func TestLayerErrors(t *testing.T) {
	const base = "NEW LAYER A (size: 4,4)\n"
	for src, want := range map[string]string{
		"NEW LAYER (size: 4,4)\nWRITE TO a.png":                                 "1: NEW LAYER: NEW LAYER <name> [FROM <file>] (...)",
		"NEW LAYER A\nWRITE TO a.png":                                           "1: NEW LAYER: the first layer sets the canvas: it needs a size",
		base + "NEW LAYER B (size: 4,4)\nWRITE TO a.png":                        "2: NEW LAYER: only the first layer has a size",
		base + "NEW LAYER a\nWRITE TO a.png":                                    `2: NEW LAYER: the layer name "a" is taken`,
		base + "NEW LAYER B FROM\nWRITE TO a.png":                               "NEW LAYER <name> [FROM <file>]",
		base + "NEW LAYER B FROM x.png (path: y.png)\nWRITE TO a.png":           "the word after FROM, not a parameter",
		base + "NEW LAYER B FROM x.png y\nWRITE TO a.png":                       `"y" is one word too many`,
		"NEW LAYER A FROM a.png (point: 1,1)\nWRITE TO a.png":                   "the first layer is the image as it is",
		base + "NEW LAYER B FROM stdin\nNEW LAYER C FROM stdin\nWRITE TO a.png": "3: NEW LAYER: standard input is read once",
		base + "DUPLICATE LAYER AS\nWRITE TO a.png":                             "DUPLICATE LAYER [<name>] AS <new> (...)",
		base + "DUPLICATE LAYER\nWRITE TO a.png":                                "DUPLICATE LAYER [<name>] AS <new> (...)",
		base + "PICK LAYER\nWRITE TO a.png":                                     "PICK LAYER <name>",
		base + "PICK LAYER B\nWRITE TO a.png":                                   `2: PICK LAYER: no layer "B"`,
		base + "PICK LAYER A (x: 1)\nWRITE TO a.png":                            "PICK LAYER <name>, without parameters",
		base + "STACK LAYER A\nWRITE TO a.png":                                  "STACK LAYER [<name>] ABOVE <other>",
		base + "STACK LAYER TO MIDDLE\nWRITE TO a.png":                          "STACK LAYER [<name>] ABOVE <other>",
		base + "STACK LAYER ABOVE\nWRITE TO a.png":                              "STACK LAYER [<name>] ABOVE <other>",
		base + "STACK LAYER ABOVE A\nWRITE TO a.png":                            "stacked against itself",
		base + "SET LAYER\nWRITE TO a.png":                                      "SET LAYER [<name>] (opacity; blend)",
		base + "SET LAYER (name: x)\nWRITE TO a.png":                            `unknown parameter "name"`,
		base + "RENAME LAYER AS\nWRITE TO a.png":                                "RENAME LAYER [<name>] AS <new>",
		base + "RENAME LAYER A B\nWRITE TO a.png":                               "RENAME LAYER [<name>] AS <new>",
		base + "MERGE LAYER\nWRITE TO a.png":                                    "2: MERGE LAYER: the layer A is the lowest",
		base + "MERGE LAYER ONTO\nWRITE TO a.png":                               "MERGE LAYER [<name>] [ONTO <other>]",
		base + "MERGE LAYER A ONTO a\nWRITE TO a.png":                           "merged onto itself",
		base + "NEW LAYER B\nHIDE LAYER A\nMERGE LAYER\nWRITE TO a.png":         "4: MERGE LAYER: a hidden layer is not merged",
		base + "DELETE LAYER\nWRITE TO a.png":                                   "the only layer cannot be deleted",
		base + "HIDE LAYER\nFLATTEN\nWRITE TO a.png":                            "3: FLATTEN: no visible layer",
		base + "HIDE LAYER A B\nWRITE TO a.png":                                 `"B" is one word too many`,
		base + "MOVE LAYER B (offset: 1,1)\nWRITE TO a.png":                     `2: MOVE LAYER: no layer "B"`,
		base + "MOVE LAYER (offset: x)\nWRITE TO a.png":                         "invalid value for offset",
		base + "NEW LAYER B\nWRITE TO a.png":                                    "3: WRITE TO a.png: 2 visible layers (A, B): merge or hide all but one",
		base + "HIDE LAYER\nWRITE TO a.png":                                     "3: WRITE TO a.png: 0 visible layers ()",
		base + "WRITE TO a.png\nNEW LAYER B":                                    "at the end of the Drawfile, 2 visible layers (A, B)",
		base + "MERGE\nWRITE TO a.png":                                          `unknown instruction "MERGE"`,
		base + "FROM scratch (size: 4,4)\nWRITE TO a.png":                       `unknown instruction "FROM scratch"`,
		"WRITE TO a.png": "1: WRITE TO: no layer yet",
		"ARG a=1":        "no layer: the first is NEW LAYER",
		base:             "no WRITE",
	} {
		_, _, err := setup(t, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", src, err, want)
		}
	}
	// the limit of layers counts hidden ones
	var b strings.Builder
	b.WriteString(base)
	for i := range 32 {
		b.WriteString("NEW LAYER L" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + "\nHIDE LAYER\n")
	}
	if _, _, err := setup(t, b.String()+"WRITE TO a.png"); err == nil || !strings.Contains(err.Error(), "64: NEW LAYER: more than the limit of 32 layers") {
		t.Errorf("the limit: %v", err)
	}
}

// Names: one word or quoted, a quoted keyword or one from ${...} is a name,
// names and keywords ignore case.
func TestLayerNames(t *testing.T) {
	_, prog, err := setup(t, `ARG n=TO
new layer "AS" (size: 4,4; fill: #FFF)
DUPLICATE LAYER "as" AS "My  Copy"
duplicate layer as ${n}
STACK LAYER ${n} TO BOTTOM
STACK LAYER "my copy" TO TOP
merge layer "MY COPY" onto as
Merge Layer to Onto As
draw RECTANGLE (size: 2,2; fill: #F00)
WRITE TO stdout
`)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	prog.opts.Stdout = &out
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		t.Error("nothing written")
	}
}

// A hidden layer is not written; the active layer moves when it is hidden
// or deleted; CROP (invert: true) acts on every layer.
func TestLayerRun(t *testing.T) {
	dir, prog, err := setup(t, `NEW LAYER White (size: 10,10; fill: #FFF)
NEW LAYER Red FROM red.png
NEW LAYER Blue (fill: #00F)
HIDE LAYER
DRAW rectangle (point: 0,0; size: 5,10; fill: #0F0)
STACK LAYER Blue BELOW White
HIDE LAYER Red
PICK LAYER Blue
SHOW LAYER
DELETE LAYER
CROP circle (point: 8,8; radius: 2; invert: true)
WRITE TO a.png
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "a.png")
	for _, c := range []struct {
		x, y int
		want color.NRGBA
	}{
		{1, 1, color.NRGBA{255, 255, 255, 255}}, // Red hidden; the green went into Red, active once Blue was hidden
		{8, 8, color.NRGBA{255, 255, 255, 0}},   // the inverted crop clears the alpha
		{8, 1, color.NRGBA{255, 255, 255, 255}},
	} {
		if got := pixel(t, out, c.x, c.y); got != c.want {
			t.Errorf("%d,%d: %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// AC-17: _test/Redesign.Drawfile uses every layer instruction, and runs.
func TestRedesign(t *testing.T) {
	f, err := os.Open("../../_test/Redesign.Drawfile")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	instrs, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	for k := range layerUsage {
		if !strings.Contains(fmtInstrs(instrs), k+" LAYER") {
			t.Errorf("the example has no %s LAYER", k)
		}
	}
	out := t.TempDir()
	prog, err := Compile(instrs, Options{Dir: "../../_test", AllowPaths: []string{out}, Limits: document.DefaultLimits,
		Args: map[string]string{"out": filepath.Join(out, "redesign.png")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "redesign.png")); err != nil {
		t.Error(err)
	}
}

// fmtInstrs gives the keywords and first words of instructions, in capitals.
func fmtInstrs(instrs []Instruction) string {
	var b strings.Builder
	for _, in := range instrs {
		b.WriteString(in.Keyword)
		if len(in.Words) > 0 {
			b.WriteString(" " + strings.ToUpper(in.Words[0]))
		}
		b.WriteString("\n")
	}
	return b.String()
}
