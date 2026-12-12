// Package docs holds the tests that keep the release manual complete
// (.specs/raphael-docs.md §4): the manual is AsciiDoc, set as PDF by
// aldvs through build.sh. The parameter reference is generated from the operations
// themselves; go test ./docs -update rewrites it.
package docs

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/dihedron/raphael/internal/command"
	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/ops"
	"github.com/jessevdk/go-flags"
)

var update = flag.Bool("update", false, "rewrite the generated reference")

const reference = "common/generated/reference.adoc"

// common are the flags of every command that reads and writes an image,
// described once in the guide.
var common = []string{"input", "output", "format", "quality"}

// types name the Go types of the parameters as the guide does.
var types = map[string]string{
	"value.Length": "length", "value.Point": "point", "value.Size": "size", "value.Radius": "radius",
	"value.Range": "range", "value.Colour": "colour", "value.Paint": "paint", "value.Dash": "dash",
	"value.Points": "points", "value.Pair": "pair", "value.Border": "border", "value.PathData": "path data",
	"document.Blend": "blend mode", "float64": "number", "int": "integer", "uint64": "integer",
	"bool": "true or false", "string": "text", "flags.Filename": "path", "[]string": "text, repeatable", "int64": "integer",
}

// options gives the options of a group and of the groups inside it.
func options(g *flags.Group) []*flags.Option {
	out := slices.Clone(g.Options())
	for _, sub := range g.Groups() {
		out = append(out, options(sub)...)
	}
	return out
}

// table writes the parameters of a command or an operation.
func table(b *strings.Builder, opts []*flags.Option, skip ...string) {
	var rows []string
	for _, o := range opts {
		if o.LongName == "" || slices.Contains(skip, o.LongName) || o.LongName == "help" {
			continue
		}
		typ := strings.TrimPrefix(reflect.TypeOf(o.Value()).String(), "*")
		name, ok := types[typ]
		if !ok {
			panic("no name for the type " + typ)
		}
		if len(o.Choices) > 0 {
			name = strings.Join(o.Choices, ", ")
		}
		def := strings.Join(o.Default, ",")
		switch {
		case o.Required:
			def = "required"
		case def == "":
			def = "—"
		default:
			def = "`+" + def + "+`"
		}
		// the description as plain text: no AsciiDoc markup in it
		rows = append(rows, fmt.Sprintf("|`%s`\n|%s\n|%s\n|+%s+", o.LongName, name, def, o.Description))
	}
	if len(rows) == 0 {
		b.WriteString("No parameters.\n\n")
		return
	}
	b.WriteString("[cols=\"4,3,2,5\",options=\"header\"]\n|===\n|Parameter |Value |Default |Meaning\n\n")
	b.WriteString(strings.Join(rows, "\n\n") + "\n|===\n\n")
}

// Instruction gives the Drawfile instruction of a command.
func Instruction(action, object string) string {
	switch action + " " + object {
	case "draw canvas":
		return "NEW LAYER <name> (size; fill)"
	case "move image":
		return "MOVE LAYER"
	case "shear image":
		return "SHEAR LAYER"
	case "show size", "show pixel", "run ", "fonts ", "version ":
		return ""
	}
	return strings.TrimSpace(strings.ToUpper(action) + " " + object)
}

// drawfileOnly are the instructions without a command: a single image has
// one layer.
var drawfileOnly = []struct {
	name, about string
	op          any
	skip        []string
}{
	{"INCLUDE <file>", "Put the instructions of another Drawfile here.", &struct{}{}, nil},
	{"SET default (...)", "Give defaults to the parameters of the `DRAW`, `MASK` and `CROP` lines that follow; it may come before the first layer.", &struct{}{}, nil},
	{"LOAD FROM <file> [AS <name>]", "Load a font file, by the names in it or under the name after `AS`, for the `font` of `DRAW text`, `MASK text` and `CROP text`; it may come before the first layer.", &struct{}{}, nil},
	{"NEW LAYER <name> (...)", "Add a layer right above the active one, and make it active; the first sets the canvas, with `size`.", &ops.NewLayer{}, nil},
	{"NEW LAYER <name> FROM <file> (...)", "Add a layer holding an image file (`stdin`: standard input) right above the active one, and make it active; the first takes the image's size.", &ops.LayerFrom{}, []string{"path"}},
	{"DUPLICATE LAYER [<name>] AS <new> (...)", "Put a copy of the layer right above it, and make it active.", &ops.DuplicateLayer{}, nil},
	{"PICK LAYER <name>", "Make the layer active.", &struct{}{}, nil},
	{"STACK LAYER [<name>] ABOVE <other>", "Move the layer in the order: `ABOVE <other>`, `BELOW <other>`, `TO TOP` or `TO BOTTOM`.", &struct{}{}, nil},
	{"SET LAYER [<name>] (...)", "Change the layer's settings; what is not given stays.", &ops.SetLayer{}, nil},
	{"RENAME LAYER [<name>] AS <new>", "Give the layer another name.", &struct{}{}, nil},
	{"HIDE LAYER [<name>]", "Leave the layer out of merges, `FLATTEN`, `WRITE` and `CROP auto`; `SHOW LAYER` undoes it.", &struct{}{}, nil},
	{"DELETE LAYER [<name>]", "Discard the layer.", &struct{}{}, nil},
	{"MERGE LAYER [<name>] [ONTO <other>]", "Composite the layer onto the other, or onto the one right below it; the other stays, and becomes active.", &struct{}{}, nil},
	{"FLATTEN", "Composite every visible layer into the lowest visible one.", &ops.Flatten{}, nil},
	{"ROTATE LAYER [<name>]", "Turn the layer's content inside the canvas.", &ops.RotateLayer{}, nil},
	{"SCALE LAYER [<name>]", "Resize the layer's content inside the canvas.", &ops.ScaleLayer{}, nil},
	{"FLIP LAYER [<name>]", "Mirror the layer.", &ops.FlipLayer{}, nil},
}

// generate gives the parameter reference.
func generate(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("// Generated by go test ./docs -update from the operations: do not edit.\n\n")
	var cmds command.Commands
	p := flags.NewParser(&cmds, flags.None)
	for _, action := range p.Commands() {
		for _, object := range append(action.Commands(), action) {
			if object != action && len(object.Commands()) > 0 {
				continue
			}
			if object == action && len(action.Commands()) > 0 {
				continue
			}
			name := "raphael " + action.Name
			obj := ""
			if object != action {
				name += " " + object.Name
				obj = object.Name
			}
			head := fmt.Sprintf("==== `%s`", name)
			if in := Instruction(action.Name, obj); in != "" {
				head += fmt.Sprintf(" · `%s`", in)
			}
			b.WriteString(head + "\n\n" + object.ShortDescription + ".\n\n")
			table(&b, options(object.Group), common...)
		}
	}
	b.WriteString("==== Instructions without a command\n\n")
	for _, in := range drawfileOnly {
		fp := flags.NewParser(in.op, flags.None)
		fmt.Fprintf(&b, "===== `%s`\n\n%s\n\n", in.name, in.about)
		table(&b, options(fp.Group), in.skip...)
	}
	return b.String()
}

func TestReference(t *testing.T) {
	got := generate(t)
	if *update {
		if err := os.MkdirAll(filepath.Dir(reference), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(reference, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(reference)
	// a Windows checkout may end the lines with CRLF
	if err != nil || strings.ReplaceAll(string(want), "\r\n", "\n") != got {
		t.Fatalf("%s is not up to date: go test ./docs -update", reference)
	}
}

// read gives the text of a document's chapters.
func read(t *testing.T, doc string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(doc, "[0-9][0-9]-*.adoc"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s: no chapters", doc)
	}
	var all strings.Builder
	for _, f := range files {
		data, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			t.Fatal(err)
		}
		all.Write(data)
	}
	return all.String()
}

// The manual names every blend mode, filter and environment variable.
func TestComplete(t *testing.T) {
	guide := read(t, "manual")
	for _, b := range document.Blends() {
		if !strings.Contains(guide, "`"+b+"`") {
			t.Errorf("the manual does not describe the blend mode %s", b)
		}
	}
	var cmds command.Commands
	apply := flags.NewParser(&cmds, flags.None).Find("apply")
	for _, f := range apply.Commands() {
		if !strings.Contains(guide, "`"+f.Name+"`") {
			t.Errorf("the manual does not describe the filter %s", f.Name)
		}
	}
	for _, in := range []string{"ARG", "WRITE TO", "INCLUDE", "SET default", "LOAD FROM", "NEW LAYER", "DUPLICATE LAYER", "PICK LAYER", "STACK LAYER", "SET LAYER", "RENAME LAYER", "HIDE LAYER", "SHOW LAYER", "DELETE LAYER", "MERGE LAYER", "FLATTEN", "DRAW", "MASK", "CROP", "APPLY"} {
		if !strings.Contains(guide, "`"+in) {
			t.Errorf("the manual does not describe %s", in)
		}
	}
	if !strings.Contains(guide, "include::../"+reference+"[]") {
		t.Error("the manual does not include the reference")
	}
	for _, v := range []string{"RAPHAEL_LOG_LEVEL", "RAPHAEL_LOG_STREAM", "RAPHAEL_FONT_DIRS", "RAPHAEL_SYSTEM_FONTS", "RAPHAEL_CPU_PROFILE", "RAPHAEL_MEM_PROFILE"} {
		if !strings.Contains(guide, v) {
			t.Errorf("the manual does not describe %s", v)
		}
	}
}
