// Package command is raphael's command line: raphael <action> <object>. Each
// command is an operation of package ops with the flags to read and write
// one image (ADR-1).
package command

import (
	"github.com/dihedron/raphael/internal/command/version"
	"github.com/dihedron/raphael/pkg/ops"
)

// Commands is the set of actions.
type Commands struct {
	Draw    Draw            `command:"draw" description:"Draw a canvas, a shape, text or an image"`
	Crop    Crop            `command:"crop" description:"Cut the image to a shape"`
	Rotate  Rotate          `command:"rotate" description:"Rotate the image"`
	Flip    Flip            `command:"flip" description:"Mirror the image"`
	Scale   Scale           `command:"scale" description:"Resize the image"`
	Show    Show            `command:"show" description:"Show facts about an image"`
	Run     Run             `command:"run" description:"Run a Drawfile"`
	Version version.Version `command:"version" description:"Show the version and exit"`
}

// Draw is the draw action.
type Draw struct {
	Canvas    Canvas                                 `command:"canvas" description:"Create a canvas of a size and a paint"`
	Rectangle Command[ops.Rectangle, *ops.Rectangle] `command:"rectangle" description:"Draw a rectangle"`
	Circle    Command[ops.Circle, *ops.Circle]       `command:"circle" description:"Draw a circle"`
	Ellipse   Command[ops.Ellipse, *ops.Ellipse]     `command:"ellipse" description:"Draw an ellipse"`
	Arc       Command[ops.Arc, *ops.Arc]             `command:"arc" description:"Draw an arc of a circle or an ellipse"`
	Text      Command[ops.Text, *ops.Text]           `command:"text" description:"Write text"`
	Image     Command[ops.Image, *ops.Image]         `command:"image" description:"Draw an image file"`
}

// Crop is the crop action.
type Crop struct {
	Rectangle Command[ops.CropRectangle, *ops.CropRectangle] `command:"rectangle" description:"Cut the image to a rectangle"`
}

// Rotate is the rotate action.
type Rotate struct {
	Image Command[ops.RotateImage, *ops.RotateImage] `command:"image" description:"Rotate the image"`
}

// Flip is the flip action.
type Flip struct {
	Image Command[ops.FlipImage, *ops.FlipImage] `command:"image" description:"Mirror the image"`
}

// Scale is the scale action.
type Scale struct {
	Image Command[ops.ScaleImage, *ops.ScaleImage] `command:"image" description:"Resize the image"`
}

// Show is the show action.
type Show struct {
	Size  ShowSize  `command:"size" description:"Show the size of an image, as WIDTHxHEIGHT"`
	Pixel ShowPixel `command:"pixel" description:"Show the colour of a pixel, as #RRGGBBAA"`
}
