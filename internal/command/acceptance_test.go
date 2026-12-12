package command

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessevdk/go-flags"
)

// params gives the parameters each command is tried with, as in a Drawfile;
// %IN% is the input image.
var params = map[string]string{
	"draw rectangle":       "point: 5,5; size: 20,10; fill: #F00; rotate: 10",
	"draw circle":          "point: 30,20; radius: 10; fill: #0F0; stroke: #00F; stroke-width: 2",
	"draw ellipse":         "point: 30,20; radius: 20,8; fill: linear 0,0 100%,0 #F00@0 #00F@1",
	"draw arc":             "point: 30,20; radius: 15; range: 0,200; stroke-width: 3; dash: 4,2; line-cap: round",
	"draw sector":          "point: 30,20; radius: 15,10; range: -90,45; fill: #FF0; opacity: 0.5",
	"draw ring":            "point: 30,20; radius: 15,8; fill: conic 30,20 0 #F00@0 #00F@1",
	"draw line":            "from: 0,0; to: 100%,100%; stroke: #FFF; stroke-width: 2",
	"draw polyline":        "points: 5,5 20,30 50,5; stroke-width: 2; line-join: round",
	"draw polygon":         "points: 5,5 20,30 50,5; fill: #0FF; pivot: 0,0; rotate: 5",
	"draw regular-polygon": "point: 30,20; radius: 15; sides: 6; fill: #F0F",
	"draw star":            "point: 30,20; points: 5; radius: 18,7; fill: #FF0",
	"draw path":            "d: M5 5 L50 5 Q40 30 30 35 A10 10 0 0 1 5 20 Z; fill: #00F",
	"draw text":            "point: 50%,50%; anchor: centre; text: Hi; font: go-bold; font-size: 20; fill: #FFF",
	"draw image":           "path: %IN%; point: 10,10; size: 20,0; opacity: 0.8",
	"mask rectangle":       "point: 10,5; size: 30,20; feather: 3",
	"mask circle":          "point: 30,20; radius: 15; invert: true",
	"mask ellipse":         "point: 30,20; radius: 25,10",
	"mask sector":          "point: 30,20; radius: 18; range: 0,270",
	"mask ring":            "point: 30,20; radius: 18,6",
	"mask polygon":         "points: 0,0 60,0 30,40",
	"mask regular-polygon": "point: 30,20; radius: 18; sides: 5; rotate: 20",
	"mask star":            "point: 30,20; points: 6; radius: 20,8",
	"mask path":            "d: M0 0 H60 V40 Z",
	"mask text":            "point: 0,0; text: MM; font: go-bold; font-size: 30",
	"crop rectangle":       "point: 10,5; size: 30,20",
	"crop circle":          "point: 30,20; radius: 15",
	"crop ellipse":         "point: 30,20; radius: 25,10",
	"crop sector":          "point: 30,20; radius: 18; range: 0,270",
	"crop ring":            "point: 30,20; radius: 18,6",
	"crop polygon":         "points: 5,5 55,5 30,35",
	"crop regular-polygon": "point: 30,20; radius: 18; sides: 8",
	"crop star":            "point: 30,20; points: 5; radius: 20,8",
	"crop path":            "d: M5 5 H55 V35 Z",
	"crop text":            "point: 0,0; text: MM; font: go-bold; font-size: 30",
	"crop auto":            "",
	"apply blur":           "radius: 2",
	"apply sharpen":        "",
	"apply unsharp":        "radius: 2; amount: 1.5",
	"apply brightness":     "amount: 0.2",
	"apply contrast":       "amount: -0.3",
	"apply saturation":     "amount: 0.5",
	"apply hue":            "angle: 90",
	"apply gamma":          "amount: 1.8",
	"apply grayscale":      "",
	"apply sepia":          "",
	"apply invert":         "",
	"apply threshold":      "level: 100",
	"apply emboss":         "",
	"apply edges":          "",
	"apply noise":          "amount: 0.3; monochrome: true; seed: 9",
	"apply tint":           "fill: #F80; amount: 0.4",
	"apply shadow":         "offset: 3,3; radius: 2; fill: #000000C0",
	"move image":           "offset: 10%,-5",
	"rotate image":         "angle: 30; resize: true",
	"flip image":           "axis: vertical",
	"scale image":          "factor: 0.5",
	"shear image":          "angle: 10,5",
	"extend image":         "border: 3,1,2,4; fill: #000",
}

// instruction gives the Drawfile instruction of a command: the image
// transforms that keep the canvas are layer transforms in a Drawfile.
func instruction(cmd string) string {
	switch cmd {
	case "move image":
		return "MOVE layer"
	case "shear image":
		return "SHEAR layer"
	}
	action, object, _ := strings.Cut(cmd, " ")
	return strings.ToUpper(action) + " " + object
}

// flagsOf gives the flags of Drawfile parameters.
func flagsOf(ps string) []string {
	var out []string
	for _, p := range strings.Split(ps, ";") {
		name, val, ok := strings.Cut(strings.TrimSpace(p), ":")
		if !ok {
			continue
		}
		if val = strings.TrimSpace(val); val == "true" {
			out = append(out, "--"+name)
		} else {
			out = append(out, "--"+name+"="+val)
		}
	}
	return out
}

func decode(t *testing.T, path string) *image.NRGBA {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // a test file
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	out := image.NewNRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			out.Set(x, y, color.NRGBAModel.Convert(img.At(x, y)))
		}
	}
	return out
}

// AC-2: every command gives the image of its Drawfile instruction.
func TestCommandsMatchDrawfile(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.png")
	// a gradient with a half-transparent band, so that alpha is exercised
	if _, err := run(t, nil, "draw", "canvas", "--size=60,40", "--fill=linear 0,0 100%,100% #1B2A41@0 #FFC800@1", "-o", in); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(in) //nolint:gosec // a test file
	if _, err := run(t, data, "draw", "rectangle", "--point=0,15", "--size=100%,10", "--fill=#FFFFFF80", "-o", in); err != nil {
		t.Fatal(err)
	}

	// every command that changes an image is in the table
	var options Commands
	p := flags.NewParser(&options, flags.None)
	seen := map[string]bool{}
	for _, action := range p.Commands() {
		switch action.Name {
		case "show", "run", "version":
			continue
		}
		for _, object := range action.Commands() {
			cmd := action.Name + " " + object.Name
			if cmd == "draw canvas" {
				continue
			}
			seen[cmd] = true
			if _, ok := params[cmd]; !ok {
				t.Errorf("%s: no parameters in the table", cmd)
			}
		}
	}
	for cmd, ps := range params {
		if !seen[cmd] {
			t.Errorf("%s: no such command", cmd)
			continue
		}
		ps = strings.ReplaceAll(ps, "%IN%", in)
		viaCmd, viaFile := filepath.Join(dir, "cmd.png"), filepath.Join(dir, "file.png")
		args := append(strings.Fields(cmd), flagsOf(ps)...)
		if msg, err := run(t, nil, append(args, "-i", in, "-o", viaCmd)...); err != nil {
			t.Errorf("%s: %v %s", cmd, err, msg)
			continue
		}
		src := "NEW LAYER In FROM in.png\n" + instruction(cmd)
		if ps != "" {
			src += " (" + ps + ")"
		}
		src += "\nWRITE TO file.png\n"
		df := filepath.Join(dir, "card.dro")
		if err := os.WriteFile(df, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		if msg, err := run(t, nil, "run", df); err != nil {
			t.Errorf("%s: %v %s", src, err, msg)
			continue
		}
		a, b := decode(t, viaCmd), decode(t, viaFile)
		if a.Rect != b.Rect || !bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("%s: the command and the Drawfile differ (%v, %v)", cmd, a.Rect, b.Rect)
		}
		// on an opaque image a shadow is hidden and there is no border to trim
		if c := decode(t, in); cmd != "apply shadow" && cmd != "crop auto" && c.Rect == a.Rect && bytes.Equal(c.Pix, a.Pix) {
			t.Errorf("%s: the image did not change", cmd)
		}
	}
}
