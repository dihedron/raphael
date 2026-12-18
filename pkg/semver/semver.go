// Package semver reads the versions of raphael (MAJOR.MINOR.PATCH, numbers
// only) and the ranges a Drawfile REQUIREs. It is deliberately small: no
// pre-release or build suffix, no "||", no wildcards.
package semver

import (
	"errors"
	"fmt"
	"strings"
)

const (
	maxDigits      = 9 // a part fits a uint32
	maxPart        = 999999999
	maxRangeLen    = 200
	maxComparators = 8
)

// Version is MAJOR.MINOR.PATCH.
type Version struct{ Major, Minor, Patch uint32 }

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// Compare gives -1, 0 or 1.
func (v Version) Compare(o Version) int {
	for _, p := range [][2]uint32{{v.Major, o.Major}, {v.Minor, o.Minor}, {v.Patch, o.Patch}} {
		switch {
		case p[0] < p[1]:
			return -1
		case p[0] > p[1]:
			return 1
		}
	}
	return 0
}

// part reads one number of at most nine digits.
func part(s string) (uint32, error) {
	if s == "" || len(s) > maxDigits {
		return 0, fmt.Errorf("%q is not a number of 1 to %d digits", s, maxDigits)
	}
	var n uint32
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%q is not a number of 1 to %d digits", s, maxDigits)
		}
		n = n*10 + uint32(c-'0')
	}
	return n, nil
}

// parse reads one to three parts, after an optional "v"; the missing ones are 0.
func parse(s string, partial bool) (Version, error) {
	t := strings.TrimPrefix(s, "v")
	parts := strings.Split(t, ".")
	if len(parts) > 3 || len(parts) < 3 && !partial {
		return Version{}, fmt.Errorf("invalid version %q: MAJOR.MINOR.PATCH", s)
	}
	var n [3]uint32
	for i, p := range parts {
		v, err := part(p)
		if err != nil {
			return Version{}, fmt.Errorf("invalid version %q: %w", s, err)
		}
		n[i] = v
	}
	return Version{n[0], n[1], n[2]}, nil
}

// ParseVersion reads MAJOR.MINOR.PATCH, with an optional leading "v".
func ParseVersion(s string) (Version, error) { return parse(s, false) }

type comparator struct {
	op string // ">=", ">", "<=", "<", "="
	v  Version
}

func (c comparator) holds(v Version) bool {
	n := v.Compare(c.v)
	switch c.op {
	case ">=":
		return n >= 0
	case ">":
		return n > 0
	case "<=":
		return n <= 0
	case "<":
		return n < 0
	}
	return n == 0
}

// Range is a list of comparators that must all hold.
type Range struct {
	cmps []comparator
	text string // as written, the blanks squeezed: what String gives
}

func (r Range) String() string { return r.text }

// Contains says whether v satisfies every comparator.
func (r Range) Contains(v Version) bool {
	for _, c := range r.cmps {
		if !c.holds(v) {
			return false
		}
	}
	return true
}

// ParseRange reads blank-separated comparators: an operator (">=", ">",
// "<=", "<", "=" or none, "^" for the same major, "~" for the same minor) and
// a version of one to three parts. A range no version can satisfy is an error.
func ParseRange(s string) (Range, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return Range{}, errors.New("an empty range")
	case len(s) > maxRangeLen:
		return Range{}, fmt.Errorf("a range of more than %d characters", maxRangeLen)
	}
	fields := strings.Fields(s)
	if len(fields) > maxComparators {
		return Range{}, fmt.Errorf("more than %d comparators", maxComparators)
	}
	r := Range{text: strings.Join(fields, " ")}
	for _, f := range fields {
		op := ""
		for _, o := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
			if strings.HasPrefix(f, o) {
				op = o
				break
			}
		}
		v, err := parse(f[len(op):], true)
		if err != nil {
			return Range{}, fmt.Errorf("comparator %q: %w", f, err)
		}
		if (op == "^" && v.Major == maxPart) || (op == "~" && v.Minor == maxPart) {
			return Range{}, fmt.Errorf("comparator %q: the upper bound has more than %d digits", f, maxDigits)
		}
		switch op {
		case "", "=":
			r.cmps = append(r.cmps, comparator{"=", v})
		case "^":
			r.cmps = append(r.cmps, comparator{">=", v}, comparator{"<", Version{v.Major + 1, 0, 0}})
		case "~":
			r.cmps = append(r.cmps, comparator{">=", v}, comparator{"<", Version{v.Major, v.Minor + 1, 0}})
		default:
			r.cmps = append(r.cmps, comparator{op, v})
		}
	}
	if !r.satisfiable() {
		return Range{}, fmt.Errorf("no version satisfies %q", s)
	}
	return r, nil
}

// satisfiable says whether the lowest bound does not pass the highest.
func (r Range) satisfiable() bool {
	var lo, hi Version
	var loSet, hiSet, loInc, hiInc bool
	for _, c := range r.cmps {
		if c.op == ">=" || c.op == ">" || c.op == "=" {
			inc := c.op != ">"
			if n := c.v.Compare(lo); !loSet || n > 0 || n == 0 && loInc && !inc {
				lo, loInc, loSet = c.v, inc, true
			}
		}
		if c.op == "<=" || c.op == "<" || c.op == "=" {
			inc := c.op != "<"
			if n := c.v.Compare(hi); !hiSet || n < 0 || n == 0 && hiInc && !inc {
				hi, hiInc, hiSet = c.v, inc, true
			}
		}
	}
	if !loSet || !hiSet {
		return true
	}
	n := lo.Compare(hi)
	return n < 0 || n == 0 && loInc && hiInc
}
