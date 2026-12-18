package drawfile

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/dihedron/raphael/pkg/metadata"
	"github.com/dihedron/raphael/pkg/semver"
)

// assumeVersion names the variable that makes a development build behave as
// another version: to try a Drawfile that needs a version that does not exist
// yet. A stamped build ignores it.
const assumeVersion = "RAPHAEL_ASSUME_VERSION"

// running gives the version REQUIREs are checked against. skip is true for a
// development build (version 0.0.0) that is not told to assume another one:
// it would fail every REQUIRE.
func running() (v semver.Version, assumed, skip bool, err error) {
	if metadata.Version == "0.0.0" {
		a := os.Getenv(assumeVersion)
		if a == "" {
			return v, false, true, nil
		}
		if v, err = semver.ParseVersion(a); err != nil {
			return v, false, false, fmt.Errorf("%s: %w", assumeVersion, err)
		}
		return v, true, false, nil
	}
	if v, err = semver.ParseVersion(metadata.Version); err != nil {
		return v, false, false, fmt.Errorf("the version of this build: %w", err)
	}
	return v, false, false, nil
}

// require reads a REQUIRE and checks it against the running version. first
// says that no instruction came before it: a requirement read after what it
// protects protects nothing, so it is an error.
func require(in Instruction, first bool) error {
	fail := func(what string, err error) error { return &Error{Line: in.Line, What: what, Err: err} }
	if in.Params != nil {
		return fail("REQUIRE", errors.New("takes a range, not parameters: REQUIRE >=3.3.0 <4.0.0"))
	}
	text := strings.Join(in.Words, " ")
	what := "REQUIRE " + strings.Join(strings.Fields(text), " ")
	if len(in.Words) == 0 {
		what = "REQUIRE"
	}
	r, err := semver.ParseRange(text)
	if err != nil {
		return fail(what, err)
	}
	if !first {
		return fail(what, errors.New("must come before the other instructions of the Drawfile"))
	}
	v, assumed, skip, err := running()
	switch {
	case err != nil:
		return fail(what, err)
	case skip || r.Contains(v):
		return nil
	case assumed:
		return fail(what, fmt.Errorf("this is raphael %s (assumed %s)", v, v))
	}
	return fail(what, fmt.Errorf("this is raphael %s", v))
}
