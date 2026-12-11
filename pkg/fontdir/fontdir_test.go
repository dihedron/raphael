package fontdir

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// economica copies the test fonts into dir/sub and gives dir.
func economica(t *testing.T, dir, sub string) string {
	t.Helper()
	files, err := filepath.Glob("../../_test/Economica/*.ttf")
	if err != nil || len(files) != 4 {
		t.Fatalf("test fonts: %v %v", files, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, sub), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f) //nolint:gosec // a test file
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, sub, filepath.Base(f)), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestScan(t *testing.T) {
	first := economica(t, t.TempDir(), "a/b")
	second := economica(t, t.TempDir(), "")
	if err := os.WriteFile(filepath.Join(second, "bad.ttf"), []byte("not a font"), 0o600); err != nil {
		t.Fatal(err)
	}
	var warnings []string
	ix := Scan([]string{first, filepath.Join(t.TempDir(), "missing"), second}, func(msg string) { warnings = append(warnings, msg) })
	defer ix.Close()

	var names []string
	for _, f := range ix.Fonts() {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	if len(names) != 8 {
		t.Errorf("%d fonts, want 8 (two directories)", len(names))
	}
	names = slices.Compact(names)
	if want := []string{"Economica Bold", "Economica Bold Italic", "Economica Italic", "Economica Regular"}; !slices.Equal(names, want) {
		t.Errorf("fonts %v, want %v", names, want)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "bad.ttf") {
		t.Errorf("warnings %v", warnings)
	}
	for name, file := range map[string]string{
		"Economica":             "Economica-Regular.ttf",
		"economica  bold":       "Economica-Bold.ttf",
		"ECONOMICA Bold Italic": "Economica-BoldItalic.ttf",
		"Economica Regular":     "Economica-Regular.ttf",
	} {
		r, path, err := ix.Open(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		data, _ := io.ReadAll(r)
		_ = r.Close()
		// the first directory wins
		if want := filepath.Join(first, "a", "b", file); path != want || len(data) == 0 {
			t.Errorf("%s: %s (%d bytes), want %s", name, path, len(data), want)
		}
	}
	if _, _, err := ix.Open("Helvetica"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Helvetica: %v", err)
	}
}

func TestLimits(t *testing.T) {
	dir := economica(t, t.TempDir(), "1/2/3/4/5/6/7/8/9")
	ix := Scan([]string{dir}, nil)
	defer ix.Close()
	if n := len(ix.Fonts()); n != 0 {
		t.Errorf("%d fonts found deeper than %d levels", n, maxDepth)
	}
	ix = Scan([]string{economica(t, t.TempDir(), "1/2/3/4/5/6/7")}, nil)
	defer ix.Close()
	if n := len(ix.Fonts()); n != 4 {
		t.Errorf("%d fonts at %d levels", n, maxDepth)
	}
}

func TestSystem(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", "")
	t.Setenv("LOCALAPPDATA", `C:\Users\u\AppData\Local`)
	t.Setenv("WINDIR", `C:\Windows`)
	for goos, want := range map[string][]string{
		"linux":   {"/home/u/.local/share/fonts", "/home/u/.fonts", "/usr/local/share/fonts", "/usr/share/fonts"},
		"darwin":  {"/home/u/Library/Fonts", "/Library/Fonts", "/System/Library/Fonts"},
		"windows": {`C:\Users\u\AppData\Local\Microsoft\Windows\Fonts`, `C:\Windows\Fonts`},
	} {
		if got := system(goos); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", goos, got, want)
		}
	}
	t.Setenv("XDG_DATA_HOME", "/x")
	t.Setenv("XDG_DATA_DIRS", "/a:/b")
	if got, want := system("linux"), []string{"/x/fonts", "/home/u/.fonts", "/a/fonts", "/b/fonts"}; !slices.Equal(got, want) {
		t.Errorf("XDG: %q, want %q", got, want)
	}
}

func TestDirs(t *testing.T) {
	t.Setenv(EnvDirs, strings.Join([]string{"/f1", "", "/f2"}, string(os.PathListSeparator)))
	t.Setenv(EnvSystem, "")
	if got := Dirs([]string{"/flag"}, "/df/fonts", false); !slices.Equal(got, []string{"/flag", "/f1", "/f2", "/df/fonts"}) {
		t.Errorf("%q", got)
	}
	t.Setenv(EnvSystem, "true")
	if got := Dirs(nil, "", false); len(got) <= 2 {
		t.Errorf("RAPHAEL_SYSTEM_FONTS=true added nothing: %q", got)
	}
}

func TestKeysAndFinder(t *testing.T) {
	for file, want := range map[string][]string{
		"Economica-Regular.ttf": {"Economica Regular", "Economica"},
		"Economica-Bold.ttf":    {"Economica Bold"},
	} {
		data, err := os.ReadFile("../../_test/Economica/" + file) //nolint:gosec // a test file
		if err != nil {
			t.Fatal(err)
		}
		if got, err := Keys(data); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: %q %v, want %q", file, got, err, want)
		}
	}
	if _, err := Keys([]byte("not a font")); err == nil {
		t.Error("Keys of a non-font")
	}
	f := NewFinder([]string{economica(t, t.TempDir(), "")}, nil)
	defer f.Close()
	r, err := f.Open("ECONOMICA")
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	if _, err := f.Open("Helvetica"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Helvetica: %v", err)
	}
	NewFinder(nil, nil).Close() // never scanned
}
