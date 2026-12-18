// Package drawfile reads and runs a Drawfile: a list of instructions that
// build an image, as a Dockerfile builds a container (.specs/raphael-drawfile.md).
package drawfile

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// The limits of a Drawfile (T-3).
const (
	maxSize         = 1 << 20
	maxInstructions = 10_000
	maxValue        = 64 << 10
)

// Instruction is one instruction as written: KEYWORD words (params).
type Instruction struct {
	File    string // the INCLUDEd file it comes from; "" for the Drawfile itself
	Line    int
	Keyword string // in capitals
	Words   []string
	Quoted  []bool // which words were quoted, wholly or in part: a quoted word is never a keyword
	Params  []Param
}

// Param is name: value.
type Param struct {
	Name, Value string
}

// Error is an error at a line of the Drawfile.
type Error struct {
	File string // the INCLUDEd file; "" for the Drawfile itself
	Line int
	What string // the instruction, if known: "DRAW rectangle"
	Err  error
}

func (e *Error) Error() string {
	at := fmt.Sprint(e.Line)
	if e.File != "" {
		at = e.File + ":" + at
	}
	if e.What != "" {
		return fmt.Sprintf("%s: %s: %v", at, e.What, e.Err)
	}
	return fmt.Sprintf("%s: %v", at, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// lexer walks the text of a Drawfile.
type lexer struct {
	s    string
	i    int
	line int
}

func (l *lexer) eof() bool  { return l.i >= len(l.s) }
func (l *lexer) peek() byte { return l.s[l.i] }

func (l *lexer) next() byte {
	c := l.s[l.i]
	l.i++
	if c == '\n' {
		l.line++
	}
	return c
}

// blanks skips spaces and tabs (and newlines, if lines).
func (l *lexer) blanks(lines bool) {
	for !l.eof() {
		switch l.peek() {
		case ' ', '\t', '\r':
		case '\n':
			if !lines {
				return
			}
		default:
			return
		}
		l.next()
	}
}

func (l *lexer) fail(format string, args ...any) error {
	return &Error{Line: l.line, Err: fmt.Errorf(format, args...)}
}

// quoted reads "..." (the opening quote is next): \" and \\ are unescaped,
// \$ is kept for the substitution of arguments.
func (l *lexer) quoted() (string, error) {
	l.next()
	var b strings.Builder
	for !l.eof() {
		c := l.next()
		switch c {
		case '"':
			return b.String(), nil
		case '\n':
			return "", l.fail("a quoted value is not closed on its line")
		case '\\':
			if l.eof() {
				return "", l.fail("a quoted value is not closed")
			}
			switch e := l.next(); e {
			case '"', '\\':
				b.WriteByte(e)
			default:
				b.WriteByte('\\')
				b.WriteByte(e)
			}
			continue
		}
		b.WriteByte(c)
	}
	return "", l.fail("a quoted value is not closed")
}

// word reads a word after the keyword, up to a blank or "(": quoted parts
// may hold either (name="Hello, world"); quoted tells whether there was one.
func (l *lexer) word() (w string, quoted bool, err error) {
	var b strings.Builder
	for !l.eof() && !strings.ContainsRune(" \t\r\n(", rune(l.peek())) {
		if l.peek() == '"' {
			q, err := l.quoted()
			if err != nil {
				return "", false, err
			}
			b.WriteString(q)
			quoted = true
			continue
		}
		b.WriteByte(l.next())
	}
	return b.String(), quoted, nil
}

// params reads (name: value; ...); "(" is next.
func (l *lexer) params() ([]Param, error) {
	l.next()
	var out []Param
	for {
		l.blanks(true)
		if l.eof() {
			return nil, l.fail("the parameters are not closed with )")
		}
		if l.peek() == ')' {
			l.next()
			return out, nil
		}
		start := l.i
		for !l.eof() && !strings.ContainsRune(":;)\n", rune(l.peek())) {
			l.next()
		}
		name := strings.TrimSpace(l.s[start:l.i])
		if l.eof() || l.peek() != ':' || name == "" {
			return nil, l.fail("a parameter is name: value")
		}
		l.next()
		l.blanks(true)
		var value string
		if !l.eof() && l.peek() == '"' {
			v, err := l.quoted()
			if err != nil {
				return nil, err
			}
			value = v
			l.blanks(true)
		} else {
			start := l.i
			for !l.eof() && !strings.ContainsRune(";)", rune(l.peek())) {
				l.next()
			}
			value = strings.TrimSpace(l.s[start:l.i])
		}
		out = append(out, Param{Name: name, Value: value})
		if l.eof() {
			return nil, l.fail("the parameters are not closed with )")
		}
		switch l.peek() {
		case ';':
			l.next()
		case ')':
		default:
			return nil, l.fail("expected ; or ) after the value of %s", name)
		}
	}
}

// Parse reads the instructions of a Drawfile.
func Parse(r io.Reader) ([]Instruction, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSize {
		return nil, fmt.Errorf("the Drawfile is larger than %d bytes", maxSize)
	}
	l := &lexer{s: string(data), line: 1}
	var out []Instruction
	required := false // an instruction other than REQUIRE has been read
	for {
		l.blanks(true)
		if l.eof() {
			return out, nil
		}
		if l.peek() == '#' {
			for !l.eof() && l.peek() != '\n' {
				l.next()
			}
			continue
		}
		if len(out) == maxInstructions {
			return nil, l.fail("more than %d instructions", maxInstructions)
		}
		in := Instruction{Line: l.line}
		start := l.i
		for !l.eof() && (l.peek() >= 'A' && l.peek() <= 'Z' || l.peek() >= 'a' && l.peek() <= 'z') {
			l.next()
		}
		in.Keyword = strings.ToUpper(l.s[start:l.i])
		if in.Keyword == "" {
			return nil, l.fail("an instruction starts with a keyword")
		}
		for {
			l.blanks(false)
			if l.eof() || l.peek() == '\n' {
				break
			}
			if l.peek() == '(' {
				if in.Params, err = l.params(); err != nil {
					return nil, err
				}
				if in.Params == nil {
					in.Params = []Param{}
				}
				l.blanks(false)
				if !l.eof() && l.peek() != '\n' {
					return nil, l.fail("nothing may follow the parameters")
				}
				break
			}
			w, quoted, err := l.word()
			if err != nil {
				return nil, err
			}
			in.Words = append(in.Words, w)
			in.Quoted = append(in.Quoted, quoted)
		}
		if in.Keyword == "REQUIRE" {
			// checked now, before the rest is read: an unmet requirement is the
			// likely cause of whatever is wrong later, and the one to act on
			if err := require(in, !required); err != nil {
				return nil, err
			}
			continue
		}
		required = true
		out = append(out, in)
	}
}

// substitute replaces ${name} with the value of an argument; \$ is a $. The
// replacement is not read again, so arguments cannot expand without end.
func substitute(s string, value func(name string) (string, error)) (string, error) {
	if !strings.Contains(s, "$") {
		return s, nil
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], `\$`):
			b.WriteByte('$')
			i++
		case strings.HasPrefix(s[i:], "${"):
			end := strings.IndexByte(s[i:], '}')
			if end < 0 {
				return "", errors.New("${ is not closed with }")
			}
			v, err := value(s[i+2 : i+end])
			if err != nil {
				return "", err
			}
			b.WriteString(v)
			i += end
		default:
			b.WriteByte(s[i])
		}
		if b.Len() > maxValue {
			return "", fmt.Errorf("a value is longer than %d bytes", maxValue)
		}
	}
	return b.String(), nil
}
