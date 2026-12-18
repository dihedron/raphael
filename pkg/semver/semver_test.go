package semver

import (
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	for in, want := range map[string]string{"3.4.7": "3.4.7", "v3.4.7": "3.4.7", "0.0.0": "0.0.0", "999999999.0.1": "999999999.0.1"} {
		v, err := ParseVersion(in)
		if err != nil || v.String() != want {
			t.Errorf("%q: got %v, %v", in, v, err)
		}
	}
	for _, in := range []string{"", "3.4", "3", "3.4.7-rc1", "3.4.7+b1", "3.4.x", "v", "3..7", "1.2.3.4", "1000000000.0.0", "-1.0.0", " 3.4.7", "3.4.7\x1b[31m", "<script>"} {
		if v, err := ParseVersion(in); err == nil {
			t.Errorf("%q: got %v, want an error", in, v)
		}
	}
}

// AC-1 of REQUIRE: the running version 3.4.0 against ranges.
func TestRange(t *testing.T) {
	v := Version{3, 4, 0}
	for _, in := range []string{">=3.3.0", "^3.3", "~3.4.0", "3.4.0", "=3.4", ">=3 <4", ">=3.4.0 <=3.4.0", "v3.4.0", "^3.3.0 <3.5", ">3.3.9 <3.4.1"} {
		r, err := ParseRange(in)
		if err != nil || !r.Contains(v) {
			t.Errorf("%q: %v, contains %v", in, err, r.Contains(v))
		}
	}
	for _, in := range []string{">3.4.0", "<3.4.0", "^3.5", "~3.3.0", "4", ">=3.3 <3.4", "<=3.3.9", "^2", "~3.4.1"} {
		r, err := ParseRange(in)
		if err != nil || r.Contains(v) {
			t.Errorf("%q: %v, contains %v", in, err, r.Contains(v))
		}
	}
}

func TestRangeString(t *testing.T) {
	r, err := ParseRange("  >=3.3   <4 \t")
	if err != nil || r.String() != ">=3.3 <4" {
		t.Errorf("got %q, %v", r, err)
	}
}

// AC-3 of REQUIRE: what is not a range is an error, never ignored.
func TestRangeErrors(t *testing.T) {
	long := strings.Repeat(">=1 ", 50)
	for _, in := range []string{
		"", "   ", "3.4.0-rc1", ">=", ">=a.b", "^", "~", ">=4 <3", ">3 <=3", "=3 =4", ">=3 || >=5", "3.4.x", "3 - 4",
		long, strings.Repeat("9", 100), "1 2 3 4 5 6 7 8 9", ">=1000000000", "^999999999.1", "~1.999999999", ">==3", "=>3", "<>3", "!3.4", "^3.4\x00",
	} {
		if r, err := ParseRange(in); err == nil {
			t.Errorf("%q: got %q, want an error", in, r)
		}
	}
}

func FuzzParseRange(f *testing.F) {
	for _, s := range []string{">=3.3.0 <4", "^3.3", "~1.2.3", "", "9999999999", ">=", "1 2 3 4 5 6 7 8"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		r, err := ParseRange(s)
		if err != nil {
			return
		}
		// what parses can be written down and read again, to the same range
		again, err := ParseRange(r.String())
		if err != nil || again.String() != r.String() {
			t.Fatalf("%q -> %q -> %q, %v", s, r, again, err)
		}
		r.Contains(Version{3, 4, 0})
	})
}
