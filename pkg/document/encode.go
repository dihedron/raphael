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

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

// Formats are the output formats.
var Formats = []string{"png", "jpeg", "gif", "bmp", "tiff", "webp"}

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
	case ".tif", ".tiff":
		return "tiff", nil
	case ".webp":
		return "webp", nil
	default:
		return "", fmt.Errorf("unsupported output file type %q: .png, .jpg, .jpeg, .gif, .bmp, .tif, .tiff or .webp", ext)
	}
}

// Encode writes img in a format; quality (1 to 100) is for JPEG. WebP is
// lossless (D-20).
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
	case "tiff":
		return tiff.Encode(w, img, &tiff.Options{Compression: tiff.Deflate})
	case "webp":
		return nativewebp.Encode(w, img, nil)
	}
	return fmt.Errorf("unsupported output format %q", format)
}
