# raphael: release documents

**Status:** approved 2026-12-11 (the order of work after `v2.1.0`, item 5). Requirement: `AGENTS.md` rule 12.

## 1. Documents

Three documents, built as PDFs from AsciiDoc and attached to every release.

| Document | For | Answers |
| :--- | :--- | :--- |
| **Setup Guide** | Whoever installs raphael | Which package or archive do I take, how do I check it, how do I install, upgrade and remove it, and how do I know it works? |
| **Operator's Guide** | Whoever draws with it, and whoever runs other people's Drawfiles | What does each command and instruction do, with which parameters; how do layers and blend modes work; how do I run a Drawfile I did not write safely; what does an error mean? |
| **Architecture and Design** | Developers, security reviewers | How is raphael built, why this way, what does it protect against, how is it tested? |

The documents stand alone: a reader never needs `.specs/`, which stays the developers' design. Out of scope: an HTML site, translations, documentation of the Go API beyond its packages.

## 2. Toolchain

- AsciiDoc, set as tagged PDF (PDF/UA-1) by [aldvs](https://github.com/dihedron/aldvs) at a pinned version, which `docs/build.sh` installs with `go install` into `build/tools`: Go is the only requirement, no docker, no LaTeX. Mermaid diagrams are `[mermaid]` blocks in the text, drawn by aldvs. Output in `build/docs/` (goreleaser cleans `dist/`).
- One master per document (`docs/setup-guide.adoc`, `docs/operators-guide.adoc`, `docs/architecture.adoc`) that includes its chapters, one file per chapter (`docs/<document>/NN-name.adoc`). The parameter reference of the Operator's Guide is generated from the operations into `docs/common/generated/reference.adoc` by `go test ./docs -update`.
- Look: the aldvs theme `raphael-docs` in `docs/theme/` (`theme.yaml`, `pdf.yaml`), packed by the build; Source Sans 3 and JetBrains Mono (SIL OFL 1.1, in `docs/theme/fonts` with their licences); the colours of the logo. The logo (`docs/common/artwork/logo.png`) is drawn by raphael from `logo.Drawfile` next to it: three paints mixed by `multiply`, and the name in Go Bold. It is on the title page and in the running head.
- Figures of the Operator's Guide are drawn by raphael too, from Drawfiles in `docs/common/artwork/`, and committed as PNG.

## 3. Build and publication

- `make docs` builds `raphael-setup-guide-<version>.pdf`, `raphael-operators-guide-<version>.pdf` and `raphael-architecture-and-design-<version>.pdf` into `build/docs/`; `make release` builds them with the release tag first, and goreleaser attaches them to the release and lists them in the checksums file.
- `.github/workflows/docs.yml` builds them on every change to `docs/` and attaches them to the run.

## 4. Kept complete

`docs/docs_test.go` fails when the generated reference is stale (it holds every command and every Drawfile instruction), when the Operator's Guide does not name every blend mode and every filter, or the Setup Guide every environment variable, so that a new operation cannot ship undocumented.
