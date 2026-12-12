package drawfile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
)

// _test/showcase.dro holds every construct, and runs.
func TestShowcase(t *testing.T) {
	src := ""
	for _, name := range []string{"showcase.dro", "showcase-style.dro"} {
		data, err := os.ReadFile(filepath.Join("../../_test", name)) //nolint:gosec // a test file
		if err != nil {
			t.Fatal(err)
		}
		src += strings.ReplaceAll(string(data), "\r\n", "\n") // CRLF on a Windows checkout
	}
	lower := strings.ToLower(src)
	have := func(s string) bool {
		s = strings.ToLower(s)
		return strings.Contains(lower, s+" (") || strings.Contains(lower, s+"\n") || strings.Contains(lower, s+" ")
	}
	for key := range registry {
		if !have(key) {
			t.Errorf("the showcase has no %s", key)
		}
	}
	for verb := range layerUsage {
		if !have(verb + " LAYER") {
			t.Errorf("the showcase has no %s LAYER", verb)
		}
	}
	for _, s := range []string{"ARG photo", "INCLUDE", "SET default", "LOAD FONT FROM", "LOAD FONT Caption FROM", "WRITE TO stdout", "WRITE TO ${", "\\$", "linear ", "radial ", "conic ", "%"} {
		if !strings.Contains(src, s) {
			t.Errorf("the showcase has no %q", s)
		}
	}

	f, err := os.Open("../../_test/showcase.dro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	instrs, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	prog, err := Compile(instrs, Options{Dir: "../../_test", AllowPaths: []string{out}, Limits: document.DefaultLimits,
		Args: map[string]string{"out": filepath.Join(out, "showcase.png")}})
	if err != nil {
		t.Fatal(err)
	}
	var badge bytes.Buffer
	prog.opts.Stdout = &badge
	if err := prog.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "showcase.png")); err != nil || !bytes.HasPrefix(badge.Bytes(), []byte("\xFF\xD8")) {
		t.Errorf("the showcase wrote %v and %d bytes of JPEG", err, badge.Len())
	}
}
