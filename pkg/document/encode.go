package document

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"path/filepath"
	"strings"

	"golang.org/x/image/bmp"
)

// Formats are the output formats.
var Formats = []string{"png", "jpeg", "gif", "bmp"}

// FormatOf gives the format of a file name from its extension.
func FormatOf(name string) (string, error) {
	switch ext := strings.ToLower(filepath.Ext(name)); ext {
	case ".png":
		return "png", nil
	case ".jpg", ".jpeg":
		return "jpeg", nil
	case ".gif":
		return "gif", nil
	case ".bmp":
		return "bmp", nil
	default:
		return "", fmt.Errorf("unsupported output file type %q: .png, .jpg, .jpeg, .gif or .bmp", ext)
	}
}

// Encode writes img in a format; quality (1 to 100) is for JPEG.
func Encode(w io.Writer, img image.Image, format string, quality int) error {
	switch format {
	case "png":
		return png.Encode(w, img)
	case "jpeg", "jpg":
		if quality < 1 || quality > 100 {
			return fmt.Errorf("JPEG quality %d: from 1 to 100", quality)
		}
		return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
	case "gif":
		return gif.Encode(w, img, nil)
	case "bmp":
		return bmp.Encode(w, img)
	}
	return fmt.Errorf("unsupported output format %q", format)
}
