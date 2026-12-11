package command

import (
	"fmt"

	"github.com/dihedron/raphael/pkg/fontdir"
)

// Fonts lists the fonts that font: finds by name.
type Fonts struct {
	FontDirs    []string `long:"font-dir" description:"Look in this directory too (repeatable; also RAPHAEL_FONT_DIRS)"`
	SystemFonts bool     `long:"system-fonts" description:"Look among the system's fonts too (also RAPHAEL_SYSTEM_FONTS=true)"`
}

// Execute lists the fonts, in the order they are looked up: a name found
// again later is shadowed by the first.
func (c *Fonts) Execute([]string) error {
	ix := fontdir.Scan(fontdir.Dirs(c.FontDirs, "fonts", c.SystemFonts), func(msg string) { _, _ = fmt.Fprintln(stderr, "warning:", msg) })
	defer ix.Close()
	seen := map[string]bool{}
	for _, f := range ix.Fonts() {
		mark := ""
		if seen[fontdir.Norm(f.Name)] {
			mark = " (shadowed)"
		}
		seen[fontdir.Norm(f.Name)] = true
		if _, err := fmt.Fprintf(stdout, "%s\t%s%s\n", f.Name, f.Path, mark); err != nil {
			return err
		}
	}
	return nil
}
