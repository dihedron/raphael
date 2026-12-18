# AGENTS.md - Project Guidelines

## Build, Test, and Lint Commands
* **Run Tests:** `go test -v ./...`
* **Run Specific Test:** `go test -v ./pkg/drawfile -run TestRun`
* **Build Binary:** `make` (lint, then build for linux/amd64); `make windows` builds `dist/raphael_windows_amd64_v1/raphael.exe`; `make snapshot` builds every platform.
* **Lint:** `make lint` (gofmt, go vet, golangci-lint; every build runs it first).
* **Fuzz the Drawfile parser:** `go test ./pkg/drawfile -run XXX -fuzz FuzzParse -fuzztime 60s`.
* **Docs:** `make docs` builds the release manual (rule 12) into `build/docs/` with aldvs, which `docs/build.sh` installs into `build/tools`; `go test ./docs -update` regenerates the parameter reference after a change to a command.
* **Try the commands:** `make test-run` renders `_test/card.dro`; `_test/test.mk` has one target per command.
* **Release:** `make release-[major|minor|patch]` depending on whether we are increasing the major, minor or revision level in semantic versioning (e.g. v1.2.3)
* **Other arguments:** run `make help` to get a list of available command line switches.

## Spec-Driven Development (SDD) Workflow
1. **Never code blind:** All new features or non-trivial bug fixes must have an approved specification file in the `.specs/` directory before writing implementation code.
2. **Plan first:** Always use Claude's `/plan` mode to review requirements against the codebase before editing files.
3. **Threat Model:** Whenever developing a complex solution, check that there is a Threat Model in the spec, ask for one otherwise, and take it into account when designing the solution itself and writing the code.
4. **Test-Driven Implementation:** Write unit or integration tests matching the acceptance criteria in the spec *before* writing the implementation code.
5. **Compliance Audit:** Before finishing a task, verify that the implementation matches the API contracts, data models, and edge cases defined in the active spec.
6. **No Secrets in Commits:** Before committing anything, check with all available local tools (e.g. gitleaks, trufflehog) that no secrets are in the sources being committed. 
7. **No vulnerable dependencies in Commits:** Before committing, run govulncheck and check that there are no vulnerable dependencies in `go.mod`.
8. **No unneeded backward compatibility:** Backward compatibility is not necessary (and should be avoided if it complicates code, introduces warts or hinders comprehension of the design and the code) until a product's major version (e.g. v1.0.0) is released, and even then it may be worth evaluating costs and benefits of keeping the product backward-compatible versus bumping the product's major version. Always ask for the user's choice unless the decision is trivial.
9. **Fuzzy Testing and Benchmarking:** Propose fuzzy testing and benchmarking when reasonable.
10. **Lab Testing:** Whenever applicable, propose to set up a lab environment to cover complex integration scenarios; don't shy away from proposing more coverage scenarios, including lengthy stress tests and chaos monkey to check for correctness under random conditions (e.g. race conditions, malfunctions), whenever reasonable.
11. **Up-to-date Documentation:** Always keep documentation up to date and aligned with the code and the product behaviour.
12. **Publish Documentation:** Always produce and attach to the release one manual in PDF format, from AsciiDoc sources set by aldvs: what the program is, getting started, installing, compiling, how it works, and the reference of its commands and Drawfile instructions. Additional documents may be produced on a per-project basis.
13. **Sane Commits:** before every commit, run `go test ./...` (and `make lint`), unless the commit changes no code and no test input (documentation only). Check that everything is still sane.
14. **Overnight Runs:** Any run that takes hours (soak and chaos runs, full lab rebuilds, release-run campaigns) is written up as a plan and run in an overnight, unattended session, never started in the middle of a working day: propose it, say how long it takes, and report the outcome in the morning.
15. **Hourly Checks:** Any soak, campaign or other lengthy test (more than about an hour) is checked every hour while it runs (a scheduled check, not an occasional glance): is it still running, are failures or errors growing, is the lab healthy (nodes, database quorum, disk). On a real product failure, evaluate whether to stop, fix and restart on the fixed code; failures of the lab or tooling are fixed in the lab. Report each check in a line.
16. **Commit and PR names:** New commits and PR/MR titles use Conventional Commits.
17. **README on release:** Before tagging a release (`make release-*`), update README.md's Status section in the tagged tree: the version, a "New in X.Y.Z" list (with "Before upgrading" when the schema or configuration changed) and the known limits, with their backlog numbers.
18. **Up-to-date dependenc## Coding Style & Architecture Standards
* **Language/Framework:** Go (Golang); propose additional libraries where applicable.
* **Error Handling:** Never swallow errors. Wrap errors using `fmt.Errorf("context: %w", err)`. Drawfile errors carry the line (`drawfile.Error`); the command line prints them as `name:line: ...`.
* **Logging:** Use structured logging (with `log/slog`), configured by `RAPHAEL_LOG_LEVEL` and `RAPHAEL_LOG_STREAM`. Logs go to stderr by default, never to stdout: stdout carries images in a pipe.
* **Static text:** Static text (templates, fonts, sample files) lives in its own file next to its package and is loaded with `//go:embed`.
* **Portability:** raphael builds for Linux, macOS and Windows (CI tests on Windows). Use `path/filepath`, not `path`, for file names, and strip `.exe` from the program name.

## Project Structure Overview
* `cmd/raphael` - The program: logging, profiling and the go-flags parser.
* `internal/command` - The command line: one generic `Command[T]` turns each operation in `pkg/ops` into a `raphael <action> <object>` command with `--input` and `--output`; `run` runs a Drawfile; `version`.
* `pkg/value` - The parameter types: lengths with percentages, points, sizes, radii, ranges, colours, paints (solid and gradients) and dashes; each one parses itself as a go-flags `Unmarshaler`.
* `pkg/document` - The layer stack, the compositor (25 blend modes, W3C formulas on straight alpha), the size limits, image decoding and encoding.
* `pkg/ops` - The operations (shapes, text, images, layers, transforms). Each is one struct shared by the command line and the Drawfile, so both accept the same parameters.
* `pkg/drawfile` - The Drawfile parser, checker and runner, and the `os.Root` file access.
* `pkg/metadata` - The build metadata injected at link time.
* `.specs/` - Feature design documents; start from `raphael_specification.md`; the Drawfile language and its order of work are in `raphael-drawfile.md`; the work not yet done is in `raphael-backlog.md`.
* `docs/` - The release manual in AsciiDoc (`manual.adoc`, its chapters in `manual/`), the theme (`theme/`, the Aldine theme of the aldvs manual), the artwork drawn by raphael from Drawfiles (`common/artwork/`) and the generated parameter reference (`common/generated/`); `docs_test.go` fails when the manual misses a command, blend mode, filter or environment variable. See `.specs/raphael-docs.md`.
* `editors/vscode` - A VS Code extension with no code: the TextMate grammar that colours `*.dro` files; `TestGrammar` (pkg/drawfile) fails when it misses a keyword or object of the parser.
* `_test/` - Sample inputs (`test.jpg`, the Economica font), the example Drawfiles (`card.dro`, `showcase.dro`, `redesign.dro`) and `test.mk`, the make targets that run each command.
* `*.mk` - The build: `go.mk`, `help.mk` and `release.mk` are identical in ligo and netcheck (keep them in sync with those copies); `Makefile` and `custom.mk` hold this project's settings and targets. Run `make help`.

## Project Notes
* **Untrusted Drawfiles:** a Drawfile may come from someone else. It reads and writes only inside its directory and `--allow-paths` (`os.Root`), and canvases, decoded images, layers, instructions, substituted values, arc segments and font files are capped (`.specs/raphael-drawfile.md`, threat model). Keep every new file access and allocation behind these checks.
* **Check before drawing:** `drawfile.Compile` checks the whole Drawfile before any step runs; a new instruction must fail there, with its line, rather than half-way through a render.
* **gg quirks (still in v0.52.9):** `DrawEllipticalArc` draws a dot (arcs are built from segments in `pkg/ops/shapes.go`); text is drawn only in a solid colour (gradient text goes through a mask); `DrawStringAnchored` counts the vertical anchor from the top. Recheck them when gg is updated.
* **Blending:** bild's blend functions read premultiplied pixels as straight alpha, so they are wrong on semi-transparent pixels; the compositor in `pkg/document/blend.go` is our own. bild is used for crop, rotate, flip and resize and for the colour and edge filters; blurs, feathers, shadows and `unsharp` use `pkg/blur`.

## Command line
The command line is parsed with `github.com/jessevdk/go-flags` and follows `raphael <action> <object>` (`raphael draw rectangle`, `raphael crop rectangle`, `raphael show size`), the convention the Drawfile mirrors (`DRAW rectangle (...)`). The exceptions are `run` (a Drawfile) and `version`. Compound values stay one flag (`--point=50%,10`, `--size=800,400`). Each command reads one image (`--input`, default stdin) and writes one (`--output`, default stdout), so commands chain in a pipe.
The `version` command has a one-line compact mode and a verbose mode with the application, its version, license, author, build and packaging environments.
