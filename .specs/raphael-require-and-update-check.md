# raphael: REQUIRE in Drawfiles, and the update check of `raphael version`

- **Status:** Approved by the owner on 2026-12-18, with the decisions of section 4 as proposed (own range parser; development builds skip REQUIRE; `unknown (reason)`); implemented. Backlog items B-13 and B-14.
- **Baseline:** `.specs/raphael-drawfile.md`.
- **Asked by:** the owner, on 2026-12-18.

## 1. REQUIRE: a Drawfile that fails closed

A Drawfile written for a newer raphael may use an instruction or a parameter this one does not know, or know with another meaning. Today the user sees a syntax error, or worse an image that is drawn differently. `REQUIRE` lets the Drawfile say which raphael it needs, and makes raphael refuse the file when it is not one of them.

```
REQUIRE >=3.3.0 <4.0.0
```

### 1.1 Syntax

- `REQUIRE <range>`, Drawfiles only: there is no `raphael require` command and no flag.
- The range is a list of comparators separated by blanks; all of them must hold (AND). A comparator is an operator and a version:
  - `>=`, `>`, `<=`, `<`, `=` (also no operator): `>=3.3.0`, `3.3.0`;
  - `^3.3.0` is `>=3.3.0 <4.0.0`; `~3.3.1` is `>=3.3.1 <3.4.0`;
  - a version is `MAJOR.MINOR.PATCH`, with an optional leading `v`; `MAJOR.MINOR` and `MAJOR` are allowed and complete with 0 (`^3.3` is `>=3.3.0 <4.0.0`).
- The range may be quoted, to be read as one word: `REQUIRE ">=3.3 <4"`.
- A pre-release or build suffix (`3.3.0-rc1`) is an error. No `||`, no ranges with `-`, no `x` wildcards: one way to say each thing.
- `REQUIRE` may only be preceded by comments and blank lines, or by other `REQUIRE`s (they add up). Anywhere else it is an error: a requirement read after the instructions it protects protects nothing.
- An `INCLUDE`d file is a Drawfile: its own `REQUIRE`s are checked when it is read, the same way.

### 1.2 Behaviour

- The running version is `metadata.Version`. If it is outside the range, raphael stops with `file:line: REQUIRE >=3.3.0 <4.0.0: this is raphael 3.2.0` and exit status 1, before anything is drawn and before any other instruction of the file is checked.
- **The requirement comes before the syntax.** Where the rest of the file has a syntax error, an unknown instruction or an unknown parameter, and a `REQUIRE` read earlier is not met, the error reported is the `REQUIRE` one: that error is the likely cause of the others, and the one the user can act on. `Parse` therefore checks each `REQUIRE` as it reads it, and a later error is replaced by an unmet `REQUIRE` that was seen before it.
- A range that does not parse, or that no version can satisfy (`>=4 <3`), is an error at that line, not ignored: failing open is what this feature exists to prevent.
- **Development builds.** A build from a checkout is not stamped and has version `0.0.0`; it would fail every `REQUIRE`. Like aldvs, the check is skipped when the version is `0.0.0`, and `RAPHAEL_ASSUME_VERSION=3.4.0` makes a development build behave as that version, so that a Drawfile can be tried against a version that does not exist yet (a release build ignores the variable).
- `--check` (`raphael run --check`) checks `REQUIRE` too.

### 1.3 Where

`pkg/drawfile`: `REQUIRE` is a keyword of `Parse` (the check of the range is a small `pkg/semver` or a file of `pkg/drawfile`, about 80 lines, no new dependency: see open issue 1). The VS Code grammar (`editors/vscode`) gets the keyword (`TestGrammar` fails without it). The manual's Drawfile chapter, the Drawfile specification and the reference list it.

## 2. `raphael version --check-for-updates`

### 2.1 Behaviour

- `raphael version -u` (`--check-for-updates`) asks GitHub for the latest release and says so when it is newer. It is **off by default**, and it is the only thing in raphael that ever connects to the network on its own: no other command, no environment variable and no configuration turns it on.
- Compact output: the usual line, with ` (3.4.7 available)` added at its end when the latest release is newer than the running version. Up to date, or the check failed: the line is as it is today.
- `--verbose`: the `Version` entry is renamed `Current Version`, and `Latest Version` follows it right below, with the version of the latest release, also when it is the running one. If the check failed, `Latest Version` says `unknown` followed by the reason.
- A check that fails (no network, a timeout, a rate limit, an answer that is not understood) never fails the command: `raphael version` exits 0 and logs the reason at `warn`.
- `PrintFull` writes to `os.Stdout` whatever writer it is given (it uses `fmt.Printf`); it writes to its writer from now on.

### 2.2 How

- `GET https://api.github.com/repos/dihedron/raphael/releases/latest` (the latest release that is not a draft or a pre-release), with `Accept: application/vnd.github+json` and `User-Agent: raphael`. No token, no cookie.
- A client with a timeout of 5 seconds and a `context.Context` from the command; it follows no redirect; the proxy variables of the environment apply; TLS is verified as usual.
- The answer is read to at most 1 MiB (the one for 3.2.0, with its 39 assets, is 68 KB: a first cap of 64 KiB, found too small against the real service on 2026-12-18); only `tag_name` is used. It must be `vMAJOR.MINOR.PATCH` or `MAJOR.MINOR.PATCH`; anything else is a failed check.
- The comparison is the same one as in section 1 (`MAJOR.MINOR.PATCH`, numbers).
- The address is a variable of the package, so that a test can aim it at `httptest`.

## 3. Out of this change

- Downloading or installing an update, caching the answer, a check at every start, a notice on other commands.
- `REQUIRE` of anything but the version of raphael: features, fonts, operating systems.
- `||` and other range forms, and pre-release versions.

## 4. Open issues

1. **A range parser of our own, or a library.** About 80 lines for the forms above, with no dependency; `github.com/Masterminds/semver/v3` (MIT) does all of it, including `||` and pre-releases, for one more dependency to keep up to date. Proposed: our own; releases of raphael are plain `x.y.z`.
2. **Development builds** skip `REQUIRE` and take `RAPHAEL_ASSUME_VERSION`, as aldvs does. The alternative is to fail every `REQUIRE` on a build from a checkout.
3. **`Latest Version` when the check failed** says `unknown (reason)`; the alternative is to leave the line out.

## 5. Threat model

- **A Drawfile is untrusted input** (`raphael-drawfile.md`, section 9). The range is capped at 200 characters and 8 comparators; the numbers at 9 digits, so none overflows; it is parsed by hand, with no regular expression to backtrack. Every problem is an error: nothing is skipped.
- **Failing closed** is the point: a range that is not understood, a version that cannot be read and an unmet requirement all stop the run. The only way past a `REQUIRE` is a development build, which an attacker who can choose the binary does not need.
- **A `REQUIRE` hidden after other instructions** is an error, so a file cannot run part of itself before the check; an `INCLUDE`d file is checked when it is read, before its instructions are.
- **The update check** sends nothing but a plain HTTPS request: the address of the machine reaches GitHub, as for any download, and the `User-Agent` is `raphael`, with no version, user or host name. It runs only when asked with `-u`.
- **The answer is untrusted.** It is size-capped (1 MiB), the only field used is parsed as three numbers, and only those numbers are printed: never the text of the answer, so there is nothing to inject into the terminal. A redirect to another host is not followed. A rate-limited or slow GitHub costs 5 seconds at most, once, and only with `-u`.
- **No downgrade or install:** the check cannot change anything on the machine.

## 6. Acceptance

REQUIRE:

- **AC-1** The running version 3.4.0 against `>=3.3.0`, `^3.3`, `~3.4.0`, `3.4.0`, `>=3 <4` and `>=3.4.0 <=3.4.0` passes; against `>3.4.0`, `<3.4.0`, `^3.5`, `~3.3.0`, `4` and `>=3.3 <3.4` it is refused.
- **AC-2** The refusal names the file, the line, the range and the running version, runs no step, and exits with 1; `raphael run --check` refuses it too.
- **AC-3** `3.4.0-rc1`, `>=`, `>=a.b`, `>=4 <3`, an empty range, a range of more than 200 characters or with more than 8 comparators, and a number of more than 9 digits are errors at the line of the `REQUIRE`.
- **AC-4** A `REQUIRE` after an instruction is an error; after comments, blank lines and other `REQUIRE`s it is not. Two `REQUIRE`s must both hold.
- **AC-5** `REQUIRE >=9.0.0` followed by an unknown instruction and by a syntax error reports the unmet requirement, not those.
- **AC-6** A `REQUIRE` in an `INCLUDE`d file is checked, with its own file and line.
- **AC-7** A build whose version is `0.0.0` skips the check; with `RAPHAEL_ASSUME_VERSION=3.4.0` it behaves as 3.4.0 and a refusal says `(assumed 3.4.0)`; a malformed variable is an error. A stamped build ignores the variable.
- **AC-8** `TestGrammar` and the manual's coverage test pass with the new keyword.

Update check:

- **AC-9** Without `-u`, `raphael version` and `raphael version -v` make no request (a test server counts zero) and print what they print today, except that `Version` reads `Current Version`.
- **AC-10** With `-u`, a server that answers `{"tag_name":"v3.4.7"}` to the running version 3.4.6 gives `... (3.4.7 available)` at the end of the compact line, and with `-v` the entries `Current Version : 3.4.6` and `Latest Version : 3.4.7`, in this order.
- **AC-11** With the same version as the running one, or an older one: no note in the compact line, and `Latest Version` equal to the answer in verbose mode.
- **AC-12** A server that is down, slow (more than 5 seconds), answers 403 or 500, answers more than 1 MiB, an invalid JSON, a `tag_name` that is not a version (`3.4`, `3.4.7-rc1`, `<script>`), or redirects to another host: exit 0, a `warn` in the log, no note, and `Latest Version : unknown (...)` in verbose mode.
- **AC-13** The text of the answer is never printed: a `tag_name` of `v3.4.7\x1b[31m` is a failed check.
- **AC-14** `PrintFull` writes to the writer it is given.
- **AC-15** The manual's reference lists `--check-for-updates` and `-u` (`go test ./docs -update`), and the completion scripts offer them.

## 7. Size

About 1 day for REQUIRE (parser of ranges, `Parse` and `Compile`, grammar, tests, manual) and half a day for the check (client, output, tests with `httptest`).
