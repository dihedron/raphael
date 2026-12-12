package drawfile

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dihedron/raphael/pkg/ops"
)

// The layer instructions, <VERB> LAYER [<name>] ... (.specs/raphael-drawfile.md
// §4.6), and how each is written.
var layerUsage = map[string]string{
	"NEW":       "NEW LAYER <name> [FROM <file>] (...)",
	"DUPLICATE": "DUPLICATE LAYER [<name>] AS <new> (...)",
	"PICK":      "PICK LAYER <name>",
	"STACK":     "STACK LAYER [<name>] ABOVE <other>, BELOW <other>, TO TOP or TO BOTTOM",
	"SET":       "SET LAYER [<name>] (opacity; blend)",
	"RENAME":    "RENAME LAYER [<name>] AS <new>",
	"HIDE":      "HIDE LAYER [<name>]",
	"SHOW":      "SHOW LAYER [<name>]",
	"DELETE":    "DELETE LAYER [<name>]",
	"MERGE":     "MERGE LAYER [<name>] [ONTO <other>]",
	"MOVE":      "MOVE LAYER [<name>] (...)",
	"ROTATE":    "ROTATE LAYER [<name>] (...)",
	"SCALE":     "SCALE LAYER [<name>] (...)",
	"FLIP":      "FLIP LAYER [<name>] (...)",
	"SHEAR":     "SHEAR LAYER [<name>] (...)",
}

// layerWords reads the words of a layer instruction: words are after
// substitution; a word quoted, or from ${...}, is never a keyword.
type layerWords struct {
	in    Instruction
	words []string
	i     int
}

// is reports whether the next word is the keyword k.
func (w *layerWords) is(k string) bool {
	return w.i < len(w.words) && !w.in.Quoted[w.i] && !strings.Contains(w.in.Words[w.i], "$") && strings.EqualFold(w.words[w.i], k)
}

// name reads a name, unless the next word is one of the keywords stops.
func (w *layerWords) name(stops ...string) string {
	for _, k := range stops {
		if w.is(k) {
			return ""
		}
	}
	if w.i == len(w.words) {
		return ""
	}
	w.i++
	return w.words[w.i-1]
}

// keyword reads the keyword k, if it is next.
func (w *layerWords) keyword(k string) bool {
	if w.is(k) {
		w.i++
		return true
	}
	return false
}

// compileLayer reads a layer instruction; ok is false if in is not one.
func compileLayer(in Instruction, words []string, params []Param) (op ops.Op, ok bool, err error) {
	usage, ok := layerUsage[in.Keyword]
	w := &layerWords{in: in, words: words}
	if !ok || !w.keyword("LAYER") {
		return nil, false, nil
	}
	bad := errors.New(usage)
	switch in.Keyword {
	case "NEW":
		name := w.name()
		if name == "" {
			return nil, true, bad
		}
		if w.keyword("FROM") {
			if w.i == len(words) {
				return nil, true, bad
			}
			for _, p := range params {
				if p.Name == "path" {
					return nil, true, errors.New("the file of NEW LAYER is the word after FROM, not a parameter")
				}
			}
			o := &ops.LayerFrom{Name: name}
			op, err = o, fill(o, append([]Param{{Name: "path", Value: words[w.i]}}, params...))
			w.i++
		} else {
			o := &ops.NewLayer{Name: name}
			op, err = o, fill(o, params)
		}
	case "DUPLICATE":
		o := &ops.DuplicateLayer{}
		o.Layer = w.name("AS")
		if !w.keyword("AS") || w.i == len(words) {
			return nil, true, bad
		}
		o.As = w.name()
		op, err = o, fill(o, params)
	case "PICK":
		o := &ops.PickLayer{}
		if o.Layer = w.name(); o.Layer == "" {
			return nil, true, bad
		}
		op = o
	case "STACK":
		o := &ops.StackLayer{}
		o.Layer = w.name("ABOVE", "BELOW", "TO")
		switch {
		case w.keyword("ABOVE"), w.keyword("BELOW"):
			o.Where = strings.ToLower(words[w.i-1])
			if o.Other = w.name(); o.Other == "" {
				return nil, true, bad
			}
		case w.keyword("TO"):
			switch {
			case w.keyword("TOP"):
				o.Where = "top"
			case w.keyword("BOTTOM"):
				o.Where = "bottom"
			default:
				return nil, true, bad
			}
		default:
			return nil, true, bad
		}
		op = o
	case "SET":
		o := &ops.SetLayer{}
		o.Layer = w.name()
		if len(params) == 0 {
			return nil, true, bad
		}
		op, err = o, fill(o, params)
	case "RENAME":
		o := &ops.RenameLayer{}
		o.Layer = w.name("AS")
		if !w.keyword("AS") || w.i == len(words) {
			return nil, true, bad
		}
		o.As = w.name()
		op = o
	case "HIDE", "SHOW", "DELETE":
		t := ops.Target{Layer: w.name()}
		op = map[string]ops.Op{"HIDE": &ops.HideLayer{Target: t}, "SHOW": &ops.ShowLayer{Target: t}, "DELETE": &ops.DeleteLayer{Target: t}}[in.Keyword]
	case "MERGE":
		o := &ops.MergeLayer{}
		o.Layer = w.name("ONTO")
		if w.keyword("ONTO") {
			if o.Onto = w.name(); o.Onto == "" {
				return nil, true, bad
			}
		}
		op = o
	default: // the layer transforms
		op = registry[in.Keyword+" layer"]()
		op.(interface{ SetTarget(string) }).SetTarget(w.name())
		err = fill(op, params)
	}
	if err != nil {
		return nil, true, err
	}
	if w.i != len(words) {
		return nil, true, fmt.Errorf("%s: %q is one word too many", usage, words[w.i])
	}
	if in.Params != nil && !takesParams(op) {
		return nil, true, fmt.Errorf("%s, without parameters", usage)
	}
	return op, true, nil
}

// takesParams reports whether a layer instruction has parameters.
func takesParams(op ops.Op) bool {
	switch op.(type) {
	case *ops.PickLayer, *ops.StackLayer, *ops.RenameLayer, *ops.HideLayer, *ops.ShowLayer, *ops.DeleteLayer, *ops.MergeLayer:
		return false
	}
	return true
}
