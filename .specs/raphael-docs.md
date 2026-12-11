# raphael: release documents

**Status:** approved 2026-12-11 (the order of work after `v2.1.0`, item 5). Requirement: `AGENTS.md` rule 12.

## 1. The manual

One document, the **raphael Manual**, built as a PDF from AsciiDoc and attached to every release (2026-12-11: it replaces the three guides first planned, at the user's request). Its chapters, in order:

| Chapter | Answers |
| :--- | :--- |
| What raphael is | What it does, what it is for, what it needs, what a release holds |
| Getting started | The version, a first image, a first Drawfile |
| Installing | Which file to take, how to check it, install, upgrade and remove it |
| Compiling | Building with Go only, and with make as the releases are |
| How it works | Commands, Drawfiles and layers; then, for whoever reads the code, the packages, the document and compositor, the operations and the Drawfile runner |
| Values, Commands and instructions, Drawfiles, Layers and blend modes | The reference: every value, command, instruction (generated), blend mode and filter |
| Running Drawfiles safely | Running other people's Drawfiles, and the threat model |
| Errors and troubleshooting; appendix: environment | What an error means; the environment variables |

The manual stands alone: a reader never needs `.specs/`, which stays the developers' design (its validation and design decisions are not repeated). Out of scope: an HTML site, translations, documentation of the Go API beyond its packages.

## 2. Toolchain

- AsciiDoc, set as tagged PDF (PDF/UA-1) by [aldvs](https://github.com/dihedron/aldvs) at a pinned version, which `docs/build.sh` installs with `go install` into `build/tools`: Go is the only requirement, no docker, no LaTeX. Mermaid diagrams are `[mermaid]` blocks in the text, drawn by aldvs. Output in `build/docs/` (goreleaser cleans `dist/`).
- One master, `docs/manual.adoc`, that includes the chapters, one file per chapter or section (`docs/manual/NN-name.adoc`). The parameter reference is generated from the operations into `docs/common/generated/reference.adoc` by `go test ./docs -update`.
- Look: the Aldine theme of the aldvs manual (`docs/manual/theme` in aldvs, 2026-12-11, at the owner's request), as `raphael-manual` in `docs/theme/` (`theme.yaml`, `pdf.yaml`), packed by the build, on A4 pages (2026-12-11, at the owner's request; the aldvs manual is A5) with 25 mm side margins and 11pt text: Cardo (SIL OFL 1.1, in `docs/theme/fonts` with its licence and `SHA256SUMS`, checked by the build), black ink and a rubric red, the logo in the middle of the running head and the page number at the outer edge. The logo is Raphael's self-portrait as a youth (public domain), cleaned to black pencil on a transparent background and cut around the head: `docs/common/artwork/logo.png` (900 px wide) for the manual and the README, `logo-dark.png` in white for dark backgrounds, and the full-size `logo-full.png` and `logo-dark-full.png`. It is on the title page and in the running head.
- Figures of the manual are drawn by raphael too, from Drawfiles in `docs/common/artwork/`, and committed as PNG.

## 3. Build and publication

- `make docs` builds `raphael-manual-<version>.pdf` into `build/docs/`; `make release` builds it with the release tag first, and goreleaser attaches it to the release and lists it in the checksums file.
- `.github/workflows/docs.yml` builds it on every change to `docs/` and attaches it to the run.

## 4. Kept complete

`docs/docs_test.go` fails when the generated reference is stale (it holds every command and every Drawfile instruction), when the manual does not name every blend mode, filter and environment variable, so that a new operation cannot ship undocumented.
