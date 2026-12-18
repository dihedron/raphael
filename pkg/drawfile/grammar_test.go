package drawfile

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// §7.1: the TextMate grammar of editors/vscode knows every keyword and
// object of the parser, in any case.
func TestGrammar(t *testing.T) {
	b, err := os.ReadFile("../../editors/vscode/syntaxes/drawfile.tmLanguage.json")
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Repository map[string]struct{ Match string }
	}
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	re, err := regexp.Compile(g.Repository["instruction"].Match)
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{"ARG", "INCLUDE", "WRITE", "SET default", "LOAD font", "FLATTEN", "REQUIRE"}
	for k := range registry {
		lines = append(lines, k)
	}
	for k := range layerUsage {
		lines = append(lines, k+" layer")
	}
	for _, l := range lines {
		kw, obj, _ := strings.Cut(l, " ")
		for _, s := range []string{l, strings.ToLower(l), kw + " " + strings.ToUpper(obj)} {
			m := re.FindStringSubmatch("  " + s + " (x: 1)")
			if m == nil || !strings.EqualFold(m[1], kw) || !strings.EqualFold(m[2], obj) {
				t.Errorf("the grammar does not colour %q: %q", s, m)
			}
		}
	}
}
