package base

import (
	"github.com/jessevdk/go-flags"
	"image"
	"os"
	"testing"
)

func TestWriteOutputReportsAFullDisk(t *testing.T) {
	if _, err := os.Stat("/dev/full"); err != nil {
		t.Skip("no /dev/full")
	}
	// /dev/full has no extension: the format check comes first, so link it.
	path := t.TempDir() + "/full.png"
	if err := os.Symlink("/dev/full", path); err != nil {
		t.Skip(err)
	}
	cmd := OutputCommand{Output: flags.Filename(path)}
	if err := cmd.WriteOutput(image.NewRGBA(image.Rect(0, 0, 64, 64))); err == nil {
		t.Error("no error writing to a full disk")
	}
}
