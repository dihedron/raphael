package command

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/fontdir"
	"github.com/dihedron/raphael/pkg/ops"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/jessevdk/go-flags"
)

// stdin and stdout are the standard streams; tests replace them.
var (
	stdin  io.Reader = os.Stdin
	stdout io.Writer = os.Stdout
)

// Input reads the image a command starts from.
type Input struct {
	Input flags.Filename `short:"i" long:"input" description:"The input image, or - for standard input" default:"-"`
}

func (in *Input) read() (*document.Document, error) {
	r := stdin
	if in.Input != "-" {
		f, err := os.Open(string(in.Input))
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	img, err := document.Decode(r, document.DefaultLimits)
	if err != nil {
		return nil, fmt.Errorf("input: %w", err)
	}
	return document.NewFromImage(img, document.DefaultLimits)
}

// Output writes the image a command makes.
type Output struct {
	Output  flags.Filename `short:"o" long:"output" description:"The output image, or - for standard output; the extension gives the format" default:"-"`
	Format  string         `short:"x" long:"format" description:"The format on standard output" choice:"png" choice:"jpeg" choice:"gif" choice:"bmp" choice:"tiff" choice:"webp" default:"png"`
	Quality int            `long:"quality" description:"The quality of a JPEG, from 1 to 100" default:"90"`
}

// write writes img; the error of closing the file is returned too, since a
// full disk may only show there.
func (out *Output) write(img image.Image) (err error) {
	if out.Output == "-" {
		return document.Encode(stdout, img, out.Format, out.Quality)
	}
	format, err := document.FormatOf(string(out.Output))
	if err != nil {
		return err
	}
	f, err := os.Create(string(out.Output))
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return document.Encode(f, img, format, out.Quality)
}

// Command reads an image, applies an operation and writes the result.
type Command[T any, P interface {
	*T
	ops.Op
}] struct {
	Input
	Output
	Op T
}

// Execute runs the command.
func (c *Command[T, P]) Execute([]string) error {
	d, err := c.read()
	if err != nil {
		return err
	}
	// fonts by name: the directories of the environment (§4.11)
	finder := fontdir.NewFinder(fontdir.Dirs(nil, "", false), nil)
	defer finder.Close()
	d.FindFont = finder.Open
	if err := P(&c.Op).Apply(d); err != nil {
		return err
	}
	return c.write(d.Flatten())
}

// Canvas creates an image.
type Canvas struct {
	Output
	ops.Canvas
}

// Execute runs the command.
func (c *Canvas) Execute([]string) error {
	d, err := c.New(document.DefaultLimits)
	if err != nil {
		return err
	}
	return c.write(d.Flatten())
}

// ShowSize prints the size of an image.
type ShowSize struct{ Input }

// Execute runs the command.
func (c *ShowSize) Execute([]string) error {
	d, err := c.read()
	if err != nil {
		return err
	}
	w, h := d.Size()
	_, err = fmt.Fprintf(stdout, "%dx%d\n", w, h)
	return err
}

// ShowPixel prints the colour of a pixel, as --fill takes it.
type ShowPixel struct {
	Input
	Point value.Point `long:"point" description:"The pixel, as x,y" required:"true"`
}

// Execute runs the command.
func (c *ShowPixel) Execute([]string) error {
	d, err := c.read()
	if err != nil {
		return err
	}
	w, h := d.Size()
	fx, fy := c.Point.Resolve(w, h)
	x, y := int(fx), int(fy)
	if x < 0 || y < 0 || x >= w || y >= h {
		return errors.New("the pixel is outside the image")
	}
	p := d.Layers[0].Image.NRGBAAt(x, y)
	_, err = fmt.Fprintf(stdout, "#%02X%02X%02X%02X\n", p.R, p.G, p.B, p.A)
	return err
}
