package sample

import (
	"fmt"
	"image/color"
	"log/slog"

	"github.com/dihedron/raphael/command/base"
)

type Sample struct {
	base.InputCommand
	// Point is the point to sample at.
	Point base.Size `short:"p" long:"point" description:"The coordinates where the pixel will be sampled, as an (x,y) point" required:"true"`
}

// Execute is the implementation of the sample command.
func (cmd *Sample) Execute(args []string) error {
	slog.Debug("running sample command")

	img, err := cmd.ReadInput()
	if err != nil {
		slog.Error("error reading input stream", "name", cmd.Input, "error", err)
		return err
	}

	// the colour as written (#RRGGBBAA), not premultiplied by alpha
	c := color.NRGBAModel.Convert(img.At(cmd.Point.X, cmd.Point.Y)).(color.NRGBA)
	fmt.Printf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)

	return nil
}
