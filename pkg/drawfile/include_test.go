package drawfile

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

// compileIn writes files into a new directory and checks src there.
func compileIn(t *testing.T, files map[string]string, src string, warn func(file string, line int, msg string)) (string, *Program, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	instrs, err := Parse(strings.NewReader(src))
	if err != nil {
		return dir, nil, err
	}
	prog, err := Compile(instrs, Options{Dir: dir, Limits: document.DefaultLimits, Args: map[string]string{}, Warn: warn})
	return dir, prog, err
}

// AC-13: an INCLUDE gives the image of its instructions written out.
func TestInclude(t *testing.T) {
	parts := map[string]string{
		"args.Drawfile":  "ARG fill=#00F\n",
		"frame.Drawfile": "# a square\nLAYER\nDRAW rectangle (size: 5,5; fill: ${fill})\nMERGE\n",
	}
	dir, prog, err := compileIn(t, parts, "INCLUDE args.Drawfile\nFROM scratch (size: 10,10; fill: #FFF)\nINCLUDE frame.Drawfile\nWRITE TO a.png\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	_, inline, err := compileIn(t, nil, "ARG fill=#00F\nFROM scratch (size: 10,10; fill: #FFF)\nLAYER\nDRAW rectangle (size: 5,5; fill: ${fill})\nMERGE\nWRITE TO stdout\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	inline.opts.Stdout = &want
	if err := inline.Run(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "a.png")) //nolint:gosec // a test file
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Error("the included Drawfile differs from the one written out")
	}
	if p := pixel(t, filepath.Join(dir, "a.png"), 2, 2); p.B != 255 || p.R != 0 {
		t.Errorf("the included square is %v", p)
	}
}

func TestIncludeErrors(t *testing.T) {
	deep := map[string]string{}
	for i := range 10 {
		deep[fmt.Sprintf("f%d.Drawfile", i)] = fmt.Sprintf("INCLUDE f%d.Drawfile\n", i+1)
	}
	deep["f10.Drawfile"] = "MERGE\n"
	for _, c := range []struct {
		files     map[string]string
		src, want string
	}{
		{map[string]string{"frame.Drawfile": "LAYER\nDRAW rectangle (colur: #F00)\n"}, "FROM scratch (size: 4,4)\nINCLUDE frame.Drawfile\nWRITE TO a.png", `frame.Drawfile:2: DRAW rectangle: unknown parameter "colur"`},
		{map[string]string{"frame.Drawfile": "MERGE\n"}, "FROM scratch (size: 4,4)\nINCLUDE frame.Drawfile\nWRITE TO a.png", "frame.Drawfile:1: MERGE: would act on the base layer"},
		{map[string]string{"frame.Drawfile": "DRAW rectangle (size: 1,1\n"}, "FROM scratch (size: 4,4)\nINCLUDE frame.Drawfile\nWRITE TO a.png", "2: INCLUDE frame.Drawfile: frame.Drawfile:"},
		{nil, "FROM scratch (size: 4,4)\nINCLUDE ../x.Drawfile\nWRITE TO a.png", "outside the Drawfile's directory"},
		{nil, "FROM scratch (size: 4,4)\nINCLUDE missing.Drawfile\nWRITE TO a.png", "missing.Drawfile"},
		{map[string]string{"a.Drawfile": "INCLUDE b.Drawfile\n", "b.Drawfile": "INCLUDE a.Drawfile\n"}, "FROM scratch (size: 4,4)\nINCLUDE a.Drawfile\nWRITE TO a.png", "a.Drawfile includes itself"},
		{deep, "FROM scratch (size: 4,4)\nINCLUDE f0.Drawfile\nWRITE TO a.png", "more than 8 nested INCLUDEs"},
		{nil, "INCLUDE\nFROM scratch (size: 4,4)\nWRITE TO a.png", "INCLUDE <file>"},
		{nil, "INCLUDE a b\nFROM scratch (size: 4,4)\nWRITE TO a.png", "INCLUDE <file>"},
		{map[string]string{"a.Drawfile": ""}, "INCLUDE a.Drawfile (x: 1)\nFROM scratch (size: 4,4)\nWRITE TO a.png", "INCLUDE <file>"},
		{map[string]string{"many.Drawfile": strings.Repeat("LAYER\nDROP\n", maxInstructions/2)}, "FROM scratch (size: 4,4)\nINCLUDE many.Drawfile\nWRITE TO a.png", "more than 10000 instructions"},
	} {
		if _, _, err := compileIn(t, c.files, c.src, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.src, err, c.want)
		}
	}
}

// A warning in an included file names that file.
func TestIncludeWarning(t *testing.T) {
	var got string
	_, prog, err := compileIn(t, map[string]string{"tail.Drawfile": "LAYER (name: top)\nWRITE TO a.png\n"}, "FROM scratch (size: 4,4)\nINCLUDE tail.Drawfile\n",
		func(file string, line int, msg string) { got = fmt.Sprintf("%s:%d: %s", file, line, msg) })
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if got != "tail.Drawfile:2: 1 layers not merged (top)" {
		t.Errorf("warning %q", got)
	}
}
