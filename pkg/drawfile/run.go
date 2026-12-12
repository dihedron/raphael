package drawfile

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/fontdir"
	"github.com/dihedron/raphael/pkg/ops"
	"github.com/jessevdk/go-flags"
)

// Options are how a Drawfile runs.
type Options struct {
	Dir         string            // the base of relative paths
	Args        map[string]string // raphael run --arg
	AllowPaths  []string          // more directories the Drawfile may read and write
	Parents     int               // how many levels above Dir paths may climb (--allow-parents)
	FontDirs    []string          // where fonts are found by name, before the fonts directory next to the Drawfile (--font-dir)
	SystemFonts bool              // and then among the system's fonts (--system-fonts)
	Limits      document.Limits
	Stdin       io.Reader // nil when the Drawfile itself came from standard input
	Stdout      io.Writer
}

// state is a Drawfile as it runs.
type state struct {
	doc    *document.Document
	fonts  map[string][]byte // LOAD FROM, by fontdir.Norm of the name
	finder *fontdir.Finder
	files  *files
	opts   *Options
}

// step is a checked instruction.
type step struct {
	file string
	line int
	what string
	run  func(s *state) error
}

// Program is a checked Drawfile, ready to run.
type Program struct {
	steps []step
	opts  Options
}

// ops gives the operation of an instruction and its object.
var registry = map[string]func() ops.Op{
	"DRAW rectangle":       func() ops.Op { return &ops.DrawRectangle{} },
	"DRAW circle":          func() ops.Op { return &ops.DrawCircle{} },
	"DRAW ellipse":         func() ops.Op { return &ops.DrawEllipse{} },
	"DRAW arc":             func() ops.Op { return &ops.DrawArc{} },
	"DRAW sector":          func() ops.Op { return &ops.DrawSector{} },
	"DRAW ring":            func() ops.Op { return &ops.DrawRing{} },
	"DRAW line":            func() ops.Op { return &ops.DrawLine{} },
	"DRAW polyline":        func() ops.Op { return &ops.DrawPolyline{} },
	"DRAW polygon":         func() ops.Op { return &ops.DrawPolygon{} },
	"DRAW regular-polygon": func() ops.Op { return &ops.DrawRegularPolygon{} },
	"DRAW star":            func() ops.Op { return &ops.DrawStar{} },
	"DRAW path":            func() ops.Op { return &ops.DrawPath{} },
	"DRAW text":            func() ops.Op { return &ops.DrawText{} },
	"DRAW image":           func() ops.Op { return &ops.Image{} },

	"MASK rectangle":       func() ops.Op { return &ops.MaskRectangle{} },
	"MASK circle":          func() ops.Op { return &ops.MaskCircle{} },
	"MASK ellipse":         func() ops.Op { return &ops.MaskEllipse{} },
	"MASK sector":          func() ops.Op { return &ops.MaskSector{} },
	"MASK ring":            func() ops.Op { return &ops.MaskRing{} },
	"MASK polygon":         func() ops.Op { return &ops.MaskPolygon{} },
	"MASK regular-polygon": func() ops.Op { return &ops.MaskRegularPolygon{} },
	"MASK star":            func() ops.Op { return &ops.MaskStar{} },
	"MASK path":            func() ops.Op { return &ops.MaskPath{} },
	"MASK text":            func() ops.Op { return &ops.MaskText{} },

	"CROP rectangle":       func() ops.Op { return &ops.CropRectangle{} },
	"CROP circle":          func() ops.Op { return &ops.CropCircle{} },
	"CROP ellipse":         func() ops.Op { return &ops.CropEllipse{} },
	"CROP sector":          func() ops.Op { return &ops.CropSector{} },
	"CROP ring":            func() ops.Op { return &ops.CropRing{} },
	"CROP polygon":         func() ops.Op { return &ops.CropPolygon{} },
	"CROP regular-polygon": func() ops.Op { return &ops.CropRegularPolygon{} },
	"CROP star":            func() ops.Op { return &ops.CropStar{} },
	"CROP path":            func() ops.Op { return &ops.CropPath{} },
	"CROP text":            func() ops.Op { return &ops.CropText{} },
	"CROP auto":            func() ops.Op { return &ops.CropAuto{} },

	"APPLY blur":       func() ops.Op { return &ops.Blur{} },
	"APPLY sharpen":    func() ops.Op { return &ops.Sharpen{} },
	"APPLY unsharp":    func() ops.Op { return &ops.Unsharp{} },
	"APPLY brightness": func() ops.Op { return &ops.Brightness{} },
	"APPLY contrast":   func() ops.Op { return &ops.Contrast{} },
	"APPLY saturation": func() ops.Op { return &ops.Saturation{} },
	"APPLY hue":        func() ops.Op { return &ops.Hue{} },
	"APPLY gamma":      func() ops.Op { return &ops.Gamma{} },
	"APPLY grayscale":  func() ops.Op { return &ops.Grayscale{} },
	"APPLY sepia":      func() ops.Op { return &ops.Sepia{} },
	"APPLY invert":     func() ops.Op { return &ops.Invert{} },
	"APPLY threshold":  func() ops.Op { return &ops.Threshold{} },
	"APPLY emboss":     func() ops.Op { return &ops.Emboss{} },
	"APPLY edges":      func() ops.Op { return &ops.Edges{} },
	"APPLY noise":      func() ops.Op { return &ops.Noise{} },
	"APPLY tint":       func() ops.Op { return &ops.Tint{} },
	"APPLY shadow":     func() ops.Op { return &ops.Shadow{} },

	"MOVE layer":   func() ops.Op { return &ops.MoveLayer{} },
	"ROTATE layer": func() ops.Op { return &ops.RotateLayer{} },
	"SCALE layer":  func() ops.Op { return &ops.ScaleLayer{} },
	"FLIP layer":   func() ops.Op { return &ops.FlipLayer{} },
	"SHEAR layer":  func() ops.Op { return &ops.ShearLayer{} },

	"ROTATE image": func() ops.Op { return &ops.RotateImage{} },
	"FLIP image":   func() ops.Op { return &ops.FlipImage{} },
	"SCALE image":  func() ops.Op { return &ops.ScaleImage{} },
	"EXTEND image": func() ops.Op { return &ops.ExtendImage{} },

	"FLATTEN": func() ops.Op { return &ops.Flatten{} },
}

var (
	flagName   = regexp.MustCompile("`(?:[-/]\\w, )?(?:--|/)([\\w-]+)'") // "/name" on Windows
	expected   = regexp.MustCompile(`\s*\(expected [^)]*\)`)
	argName    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
	errNoValue = errors.New("no value")
)

// fill parses the parameters into op, as the command line parses flags.
func fill(op any, params []Param) error { return parse(flags.NewParser(op, flags.None), params) }

// optional makes every parameter of a group optional.
func optional(g *flags.Group) {
	for _, o := range g.Options() {
		o.Required = false
	}
	for _, sub := range g.Groups() {
		optional(sub)
	}
}

func parse(p *flags.Parser, params []Param) error {
	seen := map[string]bool{}
	var args []string
	for _, prm := range params {
		opt := p.FindOptionByLongName(prm.Name)
		if opt == nil {
			return fmt.Errorf("unknown parameter %q", prm.Name)
		}
		if seen[prm.Name] {
			return fmt.Errorf("parameter %q given twice", prm.Name)
		}
		seen[prm.Name] = true
		if _, ok := opt.Value().(bool); ok {
			switch prm.Value {
			case "true":
				args = append(args, "--"+prm.Name)
			case "false":
			default:
				return fmt.Errorf("parameter %q is true or false", prm.Name)
			}
			continue
		}
		args = append(args, "--"+prm.Name+"="+prm.Value)
	}
	if _, err := p.ParseArgs(args); err != nil {
		msg := flagName.ReplaceAllString(expected.ReplaceAllString(err.Error(), ""), "$1")
		return errors.New(strings.NewReplacer("argument for flag", "value for", "flags", "parameters", "flag", "parameter").Replace(msg))
	}
	return nil
}

// writeParams are the parameters of WRITE.
type writeParams struct {
	Format  string `long:"format" choice:"png" choice:"jpeg" choice:"gif" choice:"bmp"`
	Quality int    `long:"quality" default:"90"`
}

// Compile substitutes the arguments, parses every instruction's parameters
// and checks the layer sequence (FR-3), before anything is drawn.
func Compile(instrs []Instruction, opts Options) (*Program, error) {
	if opts.Parents < 0 || opts.Parents > maxParents {
		return nil, fmt.Errorf("--allow-parents: 0 to %d levels", maxParents)
	}
	instrs, err := expand(instrs, opts)
	if err != nil {
		return nil, err
	}
	prog := &Program{opts: opts}
	args := map[string]*string{} // declared; nil: no value
	used := map[string]bool{}
	value := func(name string) (string, error) {
		v, ok := args[name]
		switch {
		case !ok:
			return "", fmt.Errorf("argument %s is not declared with ARG", name)
		case v == nil:
			return "", fmt.Errorf("argument %s has %w: give it a default, or set it with --arg %s=VALUE", name, errNoValue, name)
		}
		return *v, nil
	}
	// the layers, without pixels: the layer instructions run on them now (§5)
	chk := document.Empty(opts.Limits)
	chk.Checking = true
	writes, stdout, stdin := 0, false, false
	oneVisible := func(what string) error {
		if v := chk.Visible(); len(v) != 1 {
			return fmt.Errorf("%d visible layers (%s): merge or hide all but one", len(v), strings.Join(v, ", "))
		}
		return nil
	}
	fontNames := map[string]bool{}
	defaults := map[string]string{} // of SET default
	for _, in := range instrs {
		fail := func(what string, err error) error { return &Error{File: in.File, Line: in.Line, What: what, Err: err} }
		what := in.Keyword
		if len(in.Words) > 0 && in.Keyword != "ARG" {
			what += " " + in.Words[0]
		}
		words := make([]string, len(in.Words))
		params := make([]Param, len(in.Params))
		if in.Keyword != "ARG" {
			for i, w := range in.Words {
				v, err := substitute(w, value)
				if err != nil {
					return nil, fail(what, err)
				}
				words[i] = v
			}
			for i, p := range in.Params {
				v, err := substitute(p.Value, value)
				if err != nil {
					return nil, fail(what, err)
				}
				params[i] = Param{Name: p.Name, Value: v}
			}
		}
		// LOAD FROM <file> [AS <name>] loads a font; it may come before FROM.
		// Without a name, the font answers to the names in its file.
		if in.Keyword == "LOAD" && len(words) >= 1 && strings.EqualFold(words[0], "FROM") {
			name, file, named := "", "", len(words) >= 3 && strings.EqualFold(words[2], "AS")
			switch {
			case len(words) == 2:
				file = words[1]
			case named:
				file, name = words[1], strings.Join(words[3:], " ")
			}
			what = "LOAD " + strings.Join(words, " ")
			switch {
			case file == "" || in.Params != nil:
				return nil, fail(what, errors.New("LOAD FROM <file> [AS <name>], without parameters"))
			case named && strings.TrimSpace(name) == "":
				return nil, fail(what, errors.New("a font name is needed"))
			case ops.BuiltinFont(name):
				return nil, fail(what, fmt.Errorf("%s is a built-in font", name))
			case name != "" && fontNames[fontdir.Norm(name)]:
				return nil, fail(what, fmt.Errorf("the font %s is loaded twice", name))
			}
			if name != "" {
				fontNames[fontdir.Norm(name)] = true
			}
			prog.steps = append(prog.steps, step{file: in.File, line: in.Line, what: what, run: func(s *state) error { return s.loadFont(name, file) }})
			continue
		}
		// SET default (...) gives defaults to the DRAW, MASK and CROP lines
		// that follow (§4.12); it may come before FROM.
		if in.Keyword == "SET" && len(words) >= 1 && strings.EqualFold(words[0], "default") {
			if len(words) != 1 || len(params) == 0 {
				return nil, fail(what, errors.New("SET default (name: value; ...)"))
			}
			for _, p := range params {
				if err := checkDefault(p); err != nil {
					return nil, fail(what, err)
				}
				defaults[p.Name] = p.Value
			}
			continue
		}
		// objects are case-insensitive: DRAW TEXT is DRAW text
		switch in.Keyword {
		case "DRAW", "MASK", "CROP", "APPLY", "ROTATE", "FLIP", "SCALE", "EXTEND":
			if len(words) > 0 && !strings.EqualFold(words[0], "LAYER") {
				words[0] = strings.ToLower(words[0])
				what = in.Keyword + " " + words[0]
			}
		}
		if op, ok, err := compileLayer(in, words, params); ok {
			what = in.Keyword + " LAYER"
			if err == nil {
				err = checkLayer(chk, op)
			}
			if err != nil {
				return nil, fail(what, err)
			}
			if f, ok := op.(*ops.LayerFrom); ok && f.Path == "stdin" {
				if stdin {
					return nil, fail(what, errors.New("standard input is read once: one NEW LAYER ... FROM stdin"))
				}
				stdin = true
			}
			prog.steps = append(prog.steps, step{file: in.File, line: in.Line, what: what, run: func(s *state) error { return s.apply(op) }})
			continue
		}
		if in.Keyword != "ARG" && len(chk.Layers) == 0 {
			return nil, fail(what, errors.New("no layer yet: the first instruction that draws is NEW LAYER <name> (size: ...) or NEW LAYER <name> FROM <file>"))
		}
		switch in.Keyword {
		case "ARG":
			if len(in.Words) != 1 || in.Params != nil {
				return nil, fail(what, errors.New("ARG name or ARG name=default"))
			}
			name, def, hasDefault := strings.Cut(in.Words[0], "=")
			if !argName.MatchString(name) {
				return nil, fail(what, fmt.Errorf("invalid argument name %q", name))
			}
			if _, dup := args[name]; dup {
				return nil, fail(what, fmt.Errorf("argument %s declared twice", name))
			}
			used[name] = true
			if v, ok := opts.Args[name]; ok {
				args[name] = &v
			} else if hasDefault {
				d, err := substitute(def, value)
				if err != nil {
					return nil, fail(what, err)
				}
				args[name] = &d
			} else {
				args[name] = nil
			}
		case "WRITE":
			if len(words) != 2 || !strings.EqualFold(words[0], "TO") {
				return nil, fail(what, errors.New("WRITE TO <file> or WRITE TO stdout"))
			}
			what = "WRITE TO " + words[1]
			if err := oneVisible(what); err != nil {
				return nil, fail(what, err)
			}
			var wp writeParams
			if err := fill(&wp, params); err != nil {
				return nil, fail(what, err)
			}
			target := words[1]
			if target == "stdout" {
				if stdout {
					return nil, fail(what, errors.New("WRITE TO stdout appears twice"))
				}
				stdout = true
				if wp.Format == "" {
					wp.Format = "png"
				}
			} else {
				if wp.Format != "" {
					return nil, fail(what, errors.New("the format of a file comes from its extension"))
				}
				f, err := document.FormatOf(target)
				if err != nil {
					return nil, fail(what, err)
				}
				wp.Format = f
			}
			writes++
			file, line := in.File, in.Line
			prog.steps = append(prog.steps, step{file: file, line: line, what: what, run: func(s *state) error { return s.write(file, line, target, wp) }})
		default:
			switch in.Keyword {
			case "DRAW", "MASK", "CROP":
				params = withDefaults(in.Keyword, words, params, defaults)
			}
			op, err := compileOp(in.Keyword, words, params)
			if err == nil {
				err = checkLayer(chk, op)
			}
			if err != nil {
				return nil, fail(what, err)
			}
			prog.steps = append(prog.steps, step{file: in.File, line: in.Line, what: what, run: func(s *state) error { return s.apply(op) }})
		}
	}
	for name := range opts.Args {
		if !used[name] {
			return nil, fmt.Errorf("--arg %s: no ARG %s in the Drawfile", name, name)
		}
	}
	switch {
	case len(chk.Layers) == 0:
		return nil, errors.New("no layer: the first is NEW LAYER <name> (size: ...) or NEW LAYER <name> FROM <file>")
	case writes == 0:
		return nil, errors.New("no WRITE: the image would go nowhere")
	}
	if err := oneVisible(""); err != nil {
		return nil, fmt.Errorf("at the end of the Drawfile, %w", err)
	}
	return prog, nil
}

// maxIncludes bounds the nesting of INCLUDE (T-3).
const maxIncludes = 8

// expand puts the instructions of every INCLUDE where it stands (§4.10). The
// included files are read now, through the same confinement as every path
// (T-1), so that the check sees every step.
func expand(instrs []Instruction, opts Options) ([]Instruction, error) {
	if !slices.ContainsFunc(instrs, func(in Instruction) bool { return in.Keyword == "INCLUDE" }) {
		return instrs, nil
	}
	f, err := newFiles(opts.Dir, opts.AllowPaths, opts.Parents)
	if err != nil {
		return nil, err
	}
	defer f.close()
	var out []Instruction
	var walk func(instrs []Instruction, chain []string) error
	walk = func(instrs []Instruction, chain []string) error {
		for _, in := range instrs {
			if in.Keyword != "INCLUDE" {
				if len(out) == maxInstructions {
					return &Error{File: in.File, Line: in.Line, Err: fmt.Errorf("more than %d instructions, included files counted", maxInstructions)}
				}
				out = append(out, in)
				continue
			}
			fail := func(what string, err error) error { return &Error{File: in.File, Line: in.Line, What: what, Err: err} }
			if len(in.Words) != 1 || in.Params != nil {
				return fail("INCLUDE", errors.New("INCLUDE <file>"))
			}
			name := filepath.ToSlash(filepath.Clean(in.Words[0]))
			what := "INCLUDE " + name
			switch {
			case slices.Contains(chain, name):
				return fail(what, fmt.Errorf("%s includes itself", name))
			case len(chain) == maxIncludes:
				return fail(what, fmt.Errorf("more than %d nested INCLUDEs", maxIncludes))
			}
			r, err := f.open(name)
			if err != nil {
				return fail(what, err)
			}
			sub, err := Parse(r)
			_ = r.Close()
			if err != nil {
				var e *Error
				if errors.As(err, &e) {
					return fail(what, fmt.Errorf("%s:%w", name, err))
				}
				return fail(what, fmt.Errorf("%s: %w", name, err))
			}
			for i := range sub {
				sub[i].File = name
			}
			if err := walk(sub, append(slices.Clone(chain), name)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(instrs, nil); err != nil {
		return nil, err
	}
	return out, nil
}

// shaping reports whether a registry key is a DRAW, MASK or CROP step,
// the ones SET default reaches.
func shaping(key string) bool {
	return strings.HasPrefix(key, "DRAW ") || strings.HasPrefix(key, "MASK ") || strings.HasPrefix(key, "CROP ")
}

// checkDefault checks a parameter of SET default: some DRAW, MASK or CROP
// step takes it, with that value.
func checkDefault(p Param) error {
	var first error
	for _, key := range slices.Sorted(maps.Keys(registry)) {
		parser := flags.NewParser(registry[key](), flags.None)
		if !shaping(key) || parser.FindOptionByLongName(p.Name) == nil {
			continue
		}
		optional(parser.Group) // the step's other parameters do not matter here
		err := parse(parser, []Param{p})
		if err == nil {
			return nil
		}
		if first == nil {
			first = err
		}
	}
	if first == nil {
		first = fmt.Errorf("%q is not a parameter of DRAW, MASK or CROP", p.Name)
	}
	return first
}

// withDefaults adds to params the defaults that the step has a parameter
// for and that params does not give.
func withDefaults(keyword string, words []string, params []Param, defaults map[string]string) []Param {
	if len(defaults) == 0 || len(words) != 1 {
		return params
	}
	mk, ok := registry[keyword+" "+words[0]]
	if !ok {
		return params
	}
	p := flags.NewParser(mk(), flags.None)
	out := slices.Clone(params)
	for _, name := range slices.Sorted(maps.Keys(defaults)) {
		given := slices.ContainsFunc(params, func(q Param) bool { return q.Name == name })
		if !given && p.FindOptionByLongName(name) != nil {
			out = append(out, Param{Name: name, Value: defaults[name]})
		}
	}
	return out
}

func compileOp(keyword string, words []string, params []Param) (ops.Op, error) {
	if keyword == "LOAD" {
		return nil, errors.New("LOAD FROM <file> [AS <name>] loads a font; an image is NEW LAYER <name> FROM <file>, or DRAW image (path: ...)")
	}
	key := keyword
	switch {
	case len(words) == 1:
		key += " " + words[0]
	case len(words) > 1:
		return nil, errors.New("too many words")
	}
	mk, ok := registry[key]
	if !ok {
		return nil, fmt.Errorf("unknown instruction %q", key)
	}
	op := mk()
	return op, fill(op, params)
}

// Run runs the program; the Drawfile's files are opened only now.
func (p *Program) Run() (err error) {
	f, err := newFiles(p.opts.Dir, p.opts.AllowPaths, p.opts.Parents)
	if err != nil {
		return err
	}
	defer f.close()
	local := ""
	if p.opts.Dir != "" {
		local = filepath.Join(p.opts.Dir, "fonts")
	}
	// skipped font files are for the debug log: a system has many
	finder := fontdir.NewFinder(fontdir.Dirs(p.opts.FontDirs, local, p.opts.SystemFonts), func(msg string) { slog.Debug(msg) })
	defer finder.Close()
	s := &state{files: f, opts: &p.opts, finder: finder, doc: document.Empty(p.opts.Limits)}
	for _, st := range p.steps {
		slog.Debug("drawfile step", "file", st.file, "line", st.line, "instruction", st.what)
		if err := s.step(st); err != nil {
			return &Error{File: st.file, Line: st.line, What: st.what, Err: err}
		}
	}
	return nil
}

// step runs one step; a panic in a decoder or a font parser is its error
// (T-4).
func (s *state) step(st step) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("internal error: %v", r)
		}
	}()
	s.doc.Open = s.files.open
	s.doc.Fonts = s.fonts
	s.doc.FindFont = s.finder.Open
	return st.run(s)
}

// loadFont reads a font file, through the Drawfile's confinement (T-1), and
// gives it a name.
func (s *state) loadFont(name, file string) error {
	f, err := s.files.open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	data, err := ops.ReadFont(f, file)
	if err != nil {
		return err
	}
	keys := []string{name}
	if name == "" {
		if keys, err = fontdir.Keys(data); err != nil {
			return fmt.Errorf("font %s: %w", file, err)
		}
	}
	if s.fonts == nil {
		s.fonts = map[string][]byte{}
	}
	for _, k := range keys {
		if ops.BuiltinFont(k) {
			return fmt.Errorf("%s is a built-in font", k)
		}
		if _, dup := s.fonts[fontdir.Norm(k)]; dup {
			return fmt.Errorf("the font %s is loaded twice", k)
		}
		s.fonts[fontdir.Norm(k)] = data
	}
	return nil
}

func (s *state) write(file string, line int, target string, wp writeParams) (err error) {
	img := s.doc.Flatten()
	if target == "stdout" {
		return document.Encode(s.opts.Stdout, img, wp.Format, wp.Quality)
	}
	f, err := s.files.create(target)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return document.Encode(f, img, wp.Format, wp.Quality)
}

// checkLayer runs a layer instruction on the checker's layers, which have
// no pixels, or checks that a step has the layer it acts on (§5).
func checkLayer(chk *document.Document, op ops.Op) error {
	switch o := op.(type) {
	case *ops.NewLayer, *ops.LayerFrom, *ops.DuplicateLayer, *ops.PickLayer, *ops.StackLayer, *ops.SetLayer,
		*ops.RenameLayer, *ops.HideLayer, *ops.ShowLayer, *ops.DeleteLayer, *ops.MergeLayer, *ops.Flatten:
		return op.Apply(chk)
	case interface {
		Check(*document.Document) error
	}:
		return o.Check(chk)
	}
	return nil
}

// apply runs a step's operation; NEW LAYER ... FROM stdin reads standard
// input.
func (s *state) apply(op ops.Op) error {
	if f, ok := op.(*ops.LayerFrom); ok && f.Path == "stdin" {
		s.doc.Open = func(string) (io.ReadCloser, error) {
			if s.opts.Stdin == nil {
				return nil, errors.New("standard input carries the Drawfile")
			}
			return io.NopCloser(s.opts.Stdin), nil
		}
	}
	return op.Apply(s.doc)
}
