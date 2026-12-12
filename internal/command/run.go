package command

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/drawfile"
)

// stderr carries the warnings; tests replace it.
var stderr io.Writer = os.Stderr

// Run runs a Drawfile.
type Run struct {
	Check       bool     `long:"check" description:"Check the Drawfile and stop, without drawing"`
	Args        []string `long:"arg" description:"Set an argument of the Drawfile, as name=value (repeatable)"`
	AllowPaths  []string `long:"allow-paths" description:"Let the Drawfile read and write in this directory too (repeatable)"`
	FontDirs    []string `long:"font-dir" description:"Find fonts by name in this directory too (repeatable; also RAPHAEL_FONT_DIRS)"`
	SystemFonts bool     `long:"system-fonts" description:"Find fonts by name among the system's fonts too (also RAPHAEL_SYSTEM_FONTS=true)"`
	Parents     int      `long:"allow-parents" description:"Let the Drawfile's paths climb up to this many directories above its own with .. (at most 8)" default:"0"`
	MaxPixels   int64    `long:"max-pixels" description:"The largest canvas, and image to decode, in pixels" default:"100000000"`
	MaxLayers   int      `long:"max-layers" description:"The most layers, the base included" default:"32"`
	File        struct {
		Name string `positional-arg-name:"DRAWFILE" description:"The Drawfile, or - for standard input (default the only *.dro in the current directory)"`
	} `positional-args:"yes"`
}

// Execute runs the command.
func (c *Run) Execute([]string) error {
	name := c.File.Name
	if name == "" {
		var err error
		if name, err = only("."); err != nil {
			return err
		}
	}
	opts := drawfile.Options{
		Dir:         filepath.Dir(name),
		Args:        map[string]string{},
		AllowPaths:  c.AllowPaths,
		Parents:     c.Parents,
		FontDirs:    c.FontDirs,
		SystemFonts: c.SystemFonts,
		Limits:      document.Limits{MaxPixels: c.MaxPixels, MaxLayers: c.MaxLayers},
		Stdin:       stdin,
		Stdout:      stdout,
	}
	for _, a := range c.Args {
		k, v, ok := strings.Cut(a, "=")
		if !ok || k == "" {
			return fmt.Errorf("--arg %q: name=value", a)
		}
		opts.Args[k] = v
	}
	var r io.Reader
	if name == "-" {
		name, opts.Dir, opts.Stdin, r = "stdin", ".", nil, stdin
	} else {
		f, err := os.Open(name) //nolint:gosec // the Drawfile the user names
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	located := func(err error) error {
		var e *drawfile.Error
		if errors.As(err, &e) {
			if e.File != "" {
				return err // it names the included file
			}
			return fmt.Errorf("%s:%w", name, err)
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	instrs, err := drawfile.Parse(r)
	if err != nil {
		return located(err)
	}
	prog, err := drawfile.Compile(instrs, opts)
	if err != nil {
		return located(err)
	}
	if c.Check {
		return nil
	}
	if err := prog.Run(); err != nil {
		return located(err)
	}
	return nil
}

// only gives the one Drawfile, *.dro, in dir (D-17).
func only(dir string) (string, error) {
	found, err := filepath.Glob(filepath.Join(dir, "*.dro"))
	switch {
	case err != nil:
		return "", err
	case len(found) == 0:
		return "", errors.New("no Drawfile (*.dro) here: name one")
	case len(found) > 1:
		return "", fmt.Errorf("%d Drawfiles here (%s): name one", len(found), strings.Join(found, ", "))
	}
	return found[0], nil
}
