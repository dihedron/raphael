// Package fontdir finds font files by their family and style names in
// directories: the ones the user names and, by choice, the system's
// (.specs/raphael-drawfile.md §4.11, T-6).
package fontdir

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/image/font/sfnt"
)

// The environment: more font directories, as a list like PATH, and whether
// to look among the system's fonts.
const (
	EnvDirs   = "RAPHAEL_FONT_DIRS"
	EnvSystem = "RAPHAEL_SYSTEM_FONTS"
)

// The limits of a scan (T-6).
const (
	maxDepth = 8        // directories below each root
	maxFiles = 20_000   // files looked at, in all
	maxSize  = 32 << 20 // bytes of a font
)

// Font is a font file found in a directory.
type Font struct {
	Name, Family, Style string
	Path                string
	root                *os.Root
	rel                 string
}

// Index holds the fonts of some directories by name; the first font of a
// name wins.
type Index struct {
	fonts  []Font
	byName map[string]int
	roots  []*os.Root
}

// norm folds case and spaces: "Economica  BOLD" is "economica bold".
func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// Scan reads the names of the .ttf and .otf files in dirs, in order. A
// directory that does not exist is passed over; a file that is not a font,
// or is too large, is passed over with a warning (warn may be nil).
func Scan(dirs []string, warn func(msg string)) *Index {
	if warn == nil {
		warn = func(string) {}
	}
	ix := &Index{byName: map[string]int{}}
	files := 0
	var b sfnt.Buffer
	for _, dir := range dirs {
		root, err := os.OpenRoot(dir)
		if err != nil {
			continue
		}
		ix.roots = append(ix.roots, root)
		_ = fs.WalkDir(root.FS(), ".", func(p string, e fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return nil //nolint:nilerr // an unreadable entry is passed over
			case files >= maxFiles:
				return fs.SkipAll
			case e.IsDir():
				if p != "." && strings.Count(p, "/")+1 > maxDepth {
					return fs.SkipDir
				}
				return nil
			}
			files++
			if ext := strings.ToLower(filepath.Ext(p)); ext != ".ttf" && ext != ".otf" {
				return nil
			}
			path := filepath.Join(dir, filepath.FromSlash(p))
			family, style, err := names(root, p, &b)
			if err != nil {
				warn(fmt.Sprintf("font %s skipped: %v", path, err))
				return nil
			}
			ix.add(Font{Name: family + " " + style, Family: family, Style: style, Path: path, root: root, rel: p})
			return nil
		})
	}
	return ix
}

// names reads the family and style of a font file.
func names(root *os.Root, rel string, b *sfnt.Buffer) (family, style string, err error) {
	f, err := root.Open(rel)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", "", err
	}
	if info.Size() > maxSize {
		return "", "", fmt.Errorf("larger than %d bytes", maxSize)
	}
	font, err := sfnt.ParseReaderAt(f)
	if err != nil {
		return "", "", err
	}
	return familyStyle(font, b)
}

// familyStyle reads a font's typographic family and style, else its family
// and subfamily.
func familyStyle(font *sfnt.Font, b *sfnt.Buffer) (family, style string, err error) {
	name := func(ids ...sfnt.NameID) string {
		for _, id := range ids {
			if n, err := font.Name(b, id); err == nil && strings.TrimSpace(n) != "" {
				return strings.TrimSpace(n)
			}
		}
		return ""
	}
	family = name(sfnt.NameIDTypographicFamily, sfnt.NameIDFamily)
	style = name(sfnt.NameIDTypographicSubfamily, sfnt.NameIDSubfamily)
	if family == "" {
		return "", "", fmt.Errorf("no family name")
	}
	if style == "" {
		style = "Regular"
	}
	return family, style, nil
}

// keys gives the names a font answers to: "Economica Bold", and the family
// alone for a regular style.
func keys(family, style string) []string {
	out := []string{family + " " + style}
	switch norm(style) {
	case "regular", "normal", "book", "roman":
		out = append(out, family)
	}
	return out
}

func (ix *Index) add(f Font) {
	ix.fonts = append(ix.fonts, f)
	for _, k := range keys(f.Family, f.Style) {
		if _, taken := ix.byName[norm(k)]; !taken {
			ix.byName[norm(k)] = len(ix.fonts) - 1
		}
	}
}

// Fonts gives the fonts found, in the order of the scan.
func (ix *Index) Fonts() []Font { return ix.fonts }

// Open opens the font of a name ("Economica Bold", or "economica" for the
// regular style) and gives its path; fs.ErrNotExist if there is none.
func (ix *Index) Open(name string) (io.ReadCloser, string, error) {
	i, ok := ix.byName[norm(name)]
	if !ok {
		return nil, "", fmt.Errorf("font %q: %w", name, fs.ErrNotExist)
	}
	f := ix.fonts[i]
	r, err := f.root.Open(f.rel)
	return r, f.Path, err
}

// Close closes the directories.
func (ix *Index) Close() {
	for _, r := range ix.roots {
		_ = r.Close()
	}
}

// Dirs gives the font directories, in the order they are looked in: the
// ones of the command line, those of RAPHAEL_FONT_DIRS, local (the fonts
// directory next to a Drawfile, if not ""), then the system's, with system
// or RAPHAEL_SYSTEM_FONTS=true.
func Dirs(flags []string, local string, system bool) []string {
	out := append([]string{}, flags...)
	for _, d := range filepath.SplitList(os.Getenv(EnvDirs)) {
		if d != "" {
			out = append(out, d)
		}
	}
	if local != "" {
		out = append(out, local)
	}
	if on, err := strconv.ParseBool(os.Getenv(EnvSystem)); system || (err == nil && on) {
		out = append(out, systemDirs(runtime.GOOS)...)
	}
	return out
}

// systemDirs is system; a variable so that tests on one system see the
// others'.
var systemDirs = system

// system gives the directories of the system's fonts, the user's first.
func system(goos string) []string {
	home := os.Getenv("HOME")
	switch goos {
	case "windows":
		var out []string
		if l := os.Getenv("LOCALAPPDATA"); l != "" {
			out = append(out, l+`\Microsoft\Windows\Fonts`)
		}
		if w := os.Getenv("WINDIR"); w != "" {
			out = append(out, w+`\Fonts`)
		}
		return out
	case "darwin":
		return []string{home + "/Library/Fonts", "/Library/Fonts", "/System/Library/Fonts"}
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = home + "/.local/share"
	}
	out := []string{data + "/fonts", home + "/.fonts"}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	for _, d := range strings.Split(dirs, ":") {
		if d != "" {
			out = append(out, d+"/fonts")
		}
	}
	return out
}

// Norm is how font names compare: case and runs of spaces aside.
func Norm(name string) string { return norm(name) }

// Keys gives the names a font file answers to, from its own name table:
// "Economica Bold", and the family alone for a regular style.
func Keys(data []byte) ([]string, error) {
	font, err := sfnt.Parse(data)
	if err != nil {
		return nil, err
	}
	family, style, err := familyStyle(font, &sfnt.Buffer{})
	if err != nil {
		return nil, err
	}
	return keys(family, style), nil
}

// Finder scans its directories the first time a font is asked for.
type Finder struct {
	dirs []string
	warn func(string)
	ix   *Index
}

// NewFinder gives a finder on dirs; warn (or nil) hears of skipped files.
func NewFinder(dirs []string, warn func(string)) *Finder { return &Finder{dirs: dirs, warn: warn} }

// Open opens the font of a name; fs.ErrNotExist if there is none.
func (f *Finder) Open(name string) (io.ReadCloser, error) {
	if f.ix == nil {
		f.ix = Scan(f.dirs, f.warn)
	}
	r, _, err := f.ix.Open(name)
	return r, err
}

// Close closes the directories, if they were scanned.
func (f *Finder) Close() {
	if f.ix != nil {
		f.ix.Close()
	}
}
