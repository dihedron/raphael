package drawfile

import (
	"strings"
	"testing"

	"github.com/dihedron/raphael/pkg/metadata"
)

// parseAs parses src as if the running raphael were version.
func parseAs(t *testing.T, version, src string) error {
	t.Helper()
	t.Setenv("RAPHAEL_ASSUME_VERSION", version)
	_, err := Parse(strings.NewReader(src))
	return err
}

// AC-2 of REQUIRE: a refusal names the line, the range and the running version.
func TestRequire(t *testing.T) {
	for src, want := range map[string]string{
		"REQUIRE >=3.3.0\nNEW LAYER A (size: 2,2)":                         "",
		"# a comment\n\nREQUIRE ^3.4\nREQUIRE <4\nNEW LAYER A (size: 2,2)": "",
		`REQUIRE ">=3.3 <4"`:                       "",
		"require >=3.4.0":                          "",
		"REQUIRE >=3.5.0\nNEW LAYER A (size: 2,2)": "1: REQUIRE >=3.5.0: this is raphael 3.4.0 (assumed 3.4.0)",
		"\n# c\nREQUIRE >3.3 <3.4":                 "3: REQUIRE >3.3 <3.4: this is raphael 3.4.0 (assumed 3.4.0)",
		"REQUIRE >=3\nREQUIRE ^4":                  "2: REQUIRE ^4: this is raphael 3.4.0",
		// AC-3: not a range
		"REQUIRE":              "1: REQUIRE: an empty range",
		"REQUIRE 3.4.0-rc1":    "1: REQUIRE 3.4.0-rc1: ",
		"REQUIRE >=4 <3":       "1: REQUIRE >=4 <3: ",
		"REQUIRE >=3.4 (a: 1)": "1: REQUIRE: takes a range",
		// AC-4: only after comments and other REQUIREs
		"NEW LAYER A (size: 2,2)\nREQUIRE >=1": "2: REQUIRE >=1: must come before",
		"ARG a=1\nREQUIRE >=1":                 "2: REQUIRE >=1: must come before",
		// AC-5: the requirement comes before the syntax
		"REQUIRE >=9.0.0\nFROB the (x: 1)\nDRAW (((":    "1: REQUIRE >=9.0.0: this is raphael 3.4.0",
		"REQUIRE >=3.3\nFROB the (x: 1)\nDRAW (((":      "3: ",
		"REQUIRE >=9.0.0\nNEW LAYER A (size: 2,2) junk": "1: REQUIRE >=9.0.0: this is raphael 3.4.0",
	} {
		err := parseAs(t, "3.4.0", src)
		switch {
		case want == "" && err != nil:
			t.Errorf("%q: %v", src, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%q: got %v, want %q", src, err, want)
		}
	}
	// the range is in the error with the blanks squeezed, and nothing is kept of REQUIRE
	instrs, err := Parse(strings.NewReader("REQUIRE >=3.3\nNEW LAYER A (size: 2,2)"))
	if err != nil || len(instrs) != 1 || instrs[0].Keyword != "NEW" {
		t.Errorf("got %v, %v", instrs, err)
	}
}

// AC-6: a REQUIRE in an INCLUDEd file is checked, with its own file and line.
func TestRequireInclude(t *testing.T) {
	t.Setenv("RAPHAEL_ASSUME_VERSION", "3.4.0")
	files := map[string]string{"frame.dro": "# frame\nREQUIRE >=9.0.0\nNEW LAYER A (size: 2,2)\n"}
	_, _, err := compileIn(t, files, "NEW LAYER Base (size: 4,4)\nINCLUDE frame.dro\nWRITE TO a.png")
	if err == nil || !strings.Contains(err.Error(), "frame.dro:2: REQUIRE >=9.0.0: this is raphael 3.4.0") {
		t.Errorf("got %v", err)
	}
	files["frame.dro"] = "REQUIRE >=3\nNEW LAYER square\nMERGE LAYER\n"
	if _, _, err := compileIn(t, files, "NEW LAYER Base (size: 4,4)\nINCLUDE frame.dro\nWRITE TO a.png"); err != nil {
		t.Errorf("a met requirement in an included file: %v", err)
	}
}

// AC-7: a development build skips REQUIRE or takes the assumed version; a
// stamped build ignores the variable.
func TestRequireVersion(t *testing.T) {
	was := metadata.Version
	t.Cleanup(func() { metadata.Version = was })
	src := "REQUIRE >=9.0.0\nNEW LAYER A (size: 2,2)"
	parse := func() error { _, err := Parse(strings.NewReader(src)); return err }

	metadata.Version = "0.0.0"
	t.Setenv("RAPHAEL_ASSUME_VERSION", "")
	if err := parse(); err != nil {
		t.Errorf("a development build refused: %v", err)
	}
	t.Setenv("RAPHAEL_ASSUME_VERSION", "3.4.0")
	if err := parse(); err == nil || !strings.Contains(err.Error(), "this is raphael 3.4.0 (assumed 3.4.0)") {
		t.Errorf("assumed 3.4.0: got %v", err)
	}
	t.Setenv("RAPHAEL_ASSUME_VERSION", "banana")
	if err := parse(); err == nil || !strings.Contains(err.Error(), "RAPHAEL_ASSUME_VERSION") {
		t.Errorf("a malformed variable: got %v", err)
	}
	// a range that is not one is an error in a development build too
	if _, err := Parse(strings.NewReader("REQUIRE >=")); err == nil {
		t.Error("a bad range passed in a development build")
	}

	metadata.Version = "3.2.1"
	t.Setenv("RAPHAEL_ASSUME_VERSION", "99.0.0")
	if err := parse(); err == nil || !strings.Contains(err.Error(), "this is raphael 3.2.1") || strings.Contains(err.Error(), "assumed") {
		t.Errorf("a stamped build: got %v", err)
	}
	metadata.Version = "v3.4.0"
	if err := parse(); err == nil || !strings.Contains(err.Error(), "this is raphael 3.4.0") {
		t.Errorf("a version with a v: got %v", err)
	}
	metadata.Version = "garbage"
	if err := parse(); err == nil {
		t.Error("an unreadable version of the build passed")
	}
}
