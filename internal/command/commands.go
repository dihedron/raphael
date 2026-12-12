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
	Draw       Draw            `command:"draw" description:"Draw a canvas, a shape, text or an image"`
	Mask       Mask            `command:"mask" description:"Keep the part of the image inside a shape"`
	Crop       Crop            `command:"crop" description:"Cut the image to a shape"`
	Apply      Apply           `command:"apply" description:"Filter the image"`
	Move       Move            `command:"move" description:"Move the image inside its canvas"`
	Rotate     Rotate          `command:"rotate" description:"Rotate the image"`
	Flip       Flip            `command:"flip" description:"Mirror the image"`
	Scale      Scale           `command:"scale" description:"Resize the image"`
	Shear      Shear           `command:"shear" description:"Slant the image inside its canvas"`
	Extend     Extend          `command:"extend" description:"Grow the canvas"`
	Show       Show            `command:"show" description:"Show facts about an image"`
	Run        Run             `command:"run" description:"Run a Drawfile"`
	Fonts      Fonts           `command:"fonts" description:"List the fonts found by name"`
	Completion Completion      `command:"completion" description:"Print the completion script of a shell: bash, fish, powershell or zsh"`
	Version    version.Version `command:"version" description:"Show the version and exit"`
}

// C is the command of an operation.
type C[T any, P interface {
	*T
	ops.Op
}] = Command[T, P]

// Draw is the draw action.
type Draw struct {
	Canvas         Canvas                                             `command:"canvas" description:"Create a canvas of a size and a paint"`
	Rectangle      C[ops.DrawRectangle, *ops.DrawRectangle]           `command:"rectangle" description:"Draw a rectangle"`
	Circle         C[ops.DrawCircle, *ops.DrawCircle]                 `command:"circle" description:"Draw a circle"`
	Ellipse        C[ops.DrawEllipse, *ops.DrawEllipse]               `command:"ellipse" description:"Draw an ellipse"`
	Arc            C[ops.DrawArc, *ops.DrawArc]                       `command:"arc" description:"Draw an arc of a circle or an ellipse"`
	Sector         C[ops.DrawSector, *ops.DrawSector]                 `command:"sector" description:"Draw a slice of a circle or an ellipse"`
	Ring           C[ops.DrawRing, *ops.DrawRing]                     `command:"ring" description:"Draw a ring"`
	Line           C[ops.DrawLine, *ops.DrawLine]                     `command:"line" description:"Draw a line"`
	Polyline       C[ops.DrawPolyline, *ops.DrawPolyline]             `command:"polyline" description:"Draw a line through points"`
	Polygon        C[ops.DrawPolygon, *ops.DrawPolygon]               `command:"polygon" description:"Draw a polygon"`
	RegularPolygon C[ops.DrawRegularPolygon, *ops.DrawRegularPolygon] `command:"regular-polygon" description:"Draw a polygon with equal sides"`
	Star           C[ops.DrawStar, *ops.DrawStar]                     `command:"star" description:"Draw a star"`
	Path           C[ops.DrawPath, *ops.DrawPath]                     `command:"path" description:"Draw SVG path data"`
	Text           C[ops.DrawText, *ops.DrawText]                     `command:"text" description:"Write text"`
	Image          C[ops.Image, *ops.Image]                           `command:"image" description:"Draw an image file"`
}

// Mask is the mask action.
type Mask struct {
	Rectangle      C[ops.MaskRectangle, *ops.MaskRectangle]           `command:"rectangle" description:"Keep the inside of a rectangle"`
	Circle         C[ops.MaskCircle, *ops.MaskCircle]                 `command:"circle" description:"Keep the inside of a circle"`
	Ellipse        C[ops.MaskEllipse, *ops.MaskEllipse]               `command:"ellipse" description:"Keep the inside of an ellipse"`
	Sector         C[ops.MaskSector, *ops.MaskSector]                 `command:"sector" description:"Keep the inside of a sector"`
	Ring           C[ops.MaskRing, *ops.MaskRing]                     `command:"ring" description:"Keep the inside of a ring"`
	Polygon        C[ops.MaskPolygon, *ops.MaskPolygon]               `command:"polygon" description:"Keep the inside of a polygon"`
	RegularPolygon C[ops.MaskRegularPolygon, *ops.MaskRegularPolygon] `command:"regular-polygon" description:"Keep the inside of a regular polygon"`
	Star           C[ops.MaskStar, *ops.MaskStar]                     `command:"star" description:"Keep the inside of a star"`
	Path           C[ops.MaskPath, *ops.MaskPath]                     `command:"path" description:"Keep the inside of SVG path data"`
	Text           C[ops.MaskText, *ops.MaskText]                     `command:"text" description:"Keep the inside of the letters"`
}

// Crop is the crop action.
type Crop struct {
	Rectangle      C[ops.CropRectangle, *ops.CropRectangle]           `command:"rectangle" description:"Cut the image to a rectangle"`
	Circle         C[ops.CropCircle, *ops.CropCircle]                 `command:"circle" description:"Cut the image to a circle"`
	Ellipse        C[ops.CropEllipse, *ops.CropEllipse]               `command:"ellipse" description:"Cut the image to an ellipse"`
	Sector         C[ops.CropSector, *ops.CropSector]                 `command:"sector" description:"Cut the image to a sector"`
	Ring           C[ops.CropRing, *ops.CropRing]                     `command:"ring" description:"Cut the image to a ring"`
	Polygon        C[ops.CropPolygon, *ops.CropPolygon]               `command:"polygon" description:"Cut the image to a polygon"`
	RegularPolygon C[ops.CropRegularPolygon, *ops.CropRegularPolygon] `command:"regular-polygon" description:"Cut the image to a regular polygon"`
	Star           C[ops.CropStar, *ops.CropStar]                     `command:"star" description:"Cut the image to a star"`
	Path           C[ops.CropPath, *ops.CropPath]                     `command:"path" description:"Cut the image to SVG path data"`
	Text           C[ops.CropText, *ops.CropText]                     `command:"text" description:"Cut the image to the letters"`
	Auto           C[ops.CropAuto, *ops.CropAuto]                     `command:"auto" description:"Trim the transparent border"`
}

// Apply is the apply action.
type Apply struct {
	Blur       C[ops.Blur, *ops.Blur]             `command:"blur" description:"Blur (Gaussian)"`
	Sharpen    C[ops.Sharpen, *ops.Sharpen]       `command:"sharpen" description:"Sharpen"`
	Unsharp    C[ops.Unsharp, *ops.Unsharp]       `command:"unsharp" description:"Sharpen with an unsharp mask"`
	Brightness C[ops.Brightness, *ops.Brightness] `command:"brightness" description:"Change the brightness"`
	Contrast   C[ops.Contrast, *ops.Contrast]     `command:"contrast" description:"Change the contrast"`
	Saturation C[ops.Saturation, *ops.Saturation] `command:"saturation" description:"Change the saturation"`
	Hue        C[ops.Hue, *ops.Hue]               `command:"hue" description:"Turn the hues"`
	Gamma      C[ops.Gamma, *ops.Gamma]           `command:"gamma" description:"Correct the gamma"`
	Grayscale  C[ops.Grayscale, *ops.Grayscale]   `command:"grayscale" description:"Turn grey"`
	Sepia      C[ops.Sepia, *ops.Sepia]           `command:"sepia" description:"Tone in sepia"`
	Invert     C[ops.Invert, *ops.Invert]         `command:"invert" description:"Invert the colours"`
	Threshold  C[ops.Threshold, *ops.Threshold]   `command:"threshold" description:"Turn black and white"`
	Emboss     C[ops.Emboss, *ops.Emboss]         `command:"emboss" description:"Emboss"`
	Edges      C[ops.Edges, *ops.Edges]           `command:"edges" description:"Keep the edges"`
	Noise      C[ops.Noise, *ops.Noise]           `command:"noise" description:"Add noise"`
	Tint       C[ops.Tint, *ops.Tint]             `command:"tint" description:"Mix in a colour"`
	Shadow     C[ops.Shadow, *ops.Shadow]         `command:"shadow" description:"Cast a shadow under the image's shape"`
}

// Move is the move action.
type Move struct {
	Image C[ops.MoveLayer, *ops.MoveLayer] `command:"image" description:"Move the image inside its canvas"`
}

// Rotate is the rotate action.
type Rotate struct {
	Image C[ops.RotateImage, *ops.RotateImage] `command:"image" description:"Rotate the image"`
}

// Flip is the flip action.
type Flip struct {
	Image C[ops.FlipImage, *ops.FlipImage] `command:"image" description:"Mirror the image"`
}

// Scale is the scale action.
type Scale struct {
	Image C[ops.ScaleImage, *ops.ScaleImage] `command:"image" description:"Resize the image"`
}

// Shear is the shear action.
type Shear struct {
	Image C[ops.ShearLayer, *ops.ShearLayer] `command:"image" description:"Slant the image inside its canvas"`
}

// Extend is the extend action.
type Extend struct {
	Image C[ops.ExtendImage, *ops.ExtendImage] `command:"image" description:"Grow the canvas by a border"`
}

// Show is the show action.
type Show struct {
	Size  ShowSize  `command:"size" description:"Show the size of an image, as WIDTHxHEIGHT"`
	Pixel ShowPixel `command:"pixel" description:"Show the colour of a pixel, as #RRGGBBAA"`
}
