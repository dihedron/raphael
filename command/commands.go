package command

import (
	"github.com/dihedron/raphael/command/draw"
	"github.com/dihedron/raphael/command/info"
	"github.com/dihedron/raphael/command/transform"
	"github.com/dihedron/raphael/command/version"
)

// Commands is the set of root command groups.
type Commands struct {
	// Draw is the set of subcommands to create a canvas and to paint images, shapes and text over it.
	Draw draw.Commands `command:"draw" alias:"d" description:"Paint images, shapes and text over a canvas"`
	// Info is the set of subcommands to get information about an image.
	Info info.Commands `command:"info" alias:"i" description:"Get information about an image"`
	// Transform is the set of subcommands to transform images.
	Transform transform.Commands `command:"transform" alias:"x" description:"Transform images"`
	// Version prints raphael version information and exits.
	Version version.Version `command:"version" alias:"v" description:"Show the command version and exit."`
}
