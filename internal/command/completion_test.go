package command

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// D-22: each shell gets a script with every command path and its options.
func TestCompletion(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "fish", "powershell"} {
		out, err := run(t, nil, "completion", sh)
		if err != nil {
			t.Fatalf("%s: %v", sh, err)
		}
		for _, w := range []string{"draw circle", "mask circle", "--radius", "completion", "--allow-parents"} {
			if sh == "fish" {
				w = strings.Replace(w, "--", "-l ", 1)
			}
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q", sh, w)
			}
		}
	}
	if _, err := run(t, nil, "completion", "tcsh"); err == nil || !strings.Contains(err.Error(), "bash, fish, powershell, zsh") {
		t.Errorf("tcsh: %v", err)
	}
}

// The bash script completes the objects of an action, and the options of a
// command after its values (--size 4,4 is not a command word).
func TestCompletionBash(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	script, err := run(t, nil, "completion", "bash")
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "raphael.bash")
	if err := os.WriteFile(f, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{
		"raphael dr":                        "draw",
		"raphael draw ci":                   "circle",
		"raphael mask circle --rad":         "--radius",
		"raphael draw canvas --size 4,4 --": "--fill",
		"raphael run --allow-p":             "--allow-parents",
	} {
		words := strings.Fields(line)
		if strings.HasSuffix(line, " ") {
			words = append(words, "")
		}
		cmd := `source "$1"; COMP_WORDS=(` + strings.Join(words, " ") + `); COMP_CWORD=$((${#COMP_WORDS[@]}-1)); _raphael; printf '%s\n' "${COMPREPLY[@]}"`
		out, err := exec.Command(bash, "-c", cmd, "x", f).CombinedOutput()
		if err != nil || !strings.Contains("\n"+string(out), "\n"+want+"\n") {
			t.Errorf("%q: %v\n%s", line, err, out)
		}
	}
}
