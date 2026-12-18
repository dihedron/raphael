<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/common/artwork/logo-dark.png">
    <img alt="raphael: Raphael's self-portrait as a youth, in pencil" src="docs/common/artwork/logo.png" width="220">
  </picture>
</p>

# raphael - draw and edit images from the command line or a Drawfile

Raphael draws shapes, text and images onto a picture, transforms it, and composes layers with blend modes. Use it one command at a time, chained in a shell pipe, or describe a whole image in a **Drawfile**, the way a Dockerfile describes a container.

## Status

Version **3.3.1**.

New in 3.3.1: the baseline x86-64 archives are named `..._x86_64.tar.gz` (no `v1`), as in aldvs; the `v2` and `v3` archives and packages are unchanged.

New in 3.3.0:

- **Text in a box:** `size` on `DRAW text`, `MASK text` and `CROP text` makes `point` the corner of a box and `anchor` the place in it (`anchor: centre` centres the text), so a label shares the numbers of its rectangle (B-12).
- **`REQUIRE <range>`:** a Drawfile says which raphael it needs (`REQUIRE >=3.3.0 <4.0.0`, `^3.3`, `~3.3.1`) and is refused, before anything else is checked, by one outside the range (B-13). A build from a checkout (version 0.0.0) skips it, or takes `RAPHAEL_ASSUME_VERSION`.
- **`raphael version -u` (`--check-for-updates`):** asks GitHub for the latest release and adds `(3.4.0 available)` to the line, or `Latest Version` to `--verbose`. It is off unless asked for: it is the only thing raphael does on the network (B-14).

Before upgrading: Drawfiles of 3.2.0 work as before. `raphael version --verbose` names its first entry `Current Version`. Go API: `metadata.Print` and `metadata.PrintFull` take a second argument (the newer or latest version, or an empty string); `PrintFull` writes to its writer; the new package `pkg/semver` reads versions and ranges.

Known limits (items of `.specs/raphael-backlog.md`):

- Blurs and feathers fade slightly (by about 2/255) near the edge of the canvas (B-8).
- `unsharp` blurs at five times its radius, so its limit is 250 (B-7).
- WebP is written lossless only.
- Text in a box is not wrapped (`size` and `width` do not go together), and `centre` centres the line box, so capitals sit slightly high.
- `REQUIRE` has no `||`, wildcards or pre-release versions, and a build whose version is not `MAJOR.MINOR.PATCH` fails every `REQUIRE`.

See 3.0.0's release notes for the move from 2.x, and 2.0.0's for the move from 1.x.

## Commands

The command line is `raphael <action> <object>`. Each command reads one image (`--input`, a file or `-` for standard input, the default) and writes one (`--output`, a file whose extension gives the format, or `-` for standard output with `--format`).

| Action | Objects |
| :--- | :--- |
| `draw` | `canvas`, `rectangle`, `circle`, `ellipse`, `arc`, `sector`, `ring`, `line`, `polyline`, `polygon`, `regular-polygon`, `star`, `path` (SVG path data), `text`, `image` |
| `mask` | the closed shapes and `text`: keep what is inside (`--invert`: outside; `--feather`) |
| `crop` | `rectangle`, the other closed shapes and `text` (outside becomes transparent), `auto` (trim the transparent border) |
| `apply` | `blur`, `sharpen`, `unsharp`, `brightness`, `contrast`, `saturation`, `hue`, `gamma`, `grayscale`, `sepia`, `invert`, `threshold`, `emboss`, `edges`, `noise`, `tint`, `shadow` |
| `rotate`, `flip`, `scale`, `extend` | `image`: the canvas follows |
| `move`, `shear` | `image`: inside its canvas |
| `show` | `size`, `pixel` |
| `run` | a Drawfile |
| `fonts` | lists the fonts found by name |
| `completion` | `bash`, `zsh`, `fish`, `powershell`: the shell's completion script |
| `version` | |

Values:

- **Points, sizes and radii** are `x,y`, `width,height`, `r` or `rx,ry`, in pixels or in percentages of the canvas: `--point=50%,10`.
- **Colours** are `#RGB`, `#RGBA`, `#RRGGBB` or `#RRGGBBAA`.
- **Paints** (`--fill`, `--stroke`) are `none`, a colour, or a gradient: `"linear 0,0 100%,0 #FF8800@0 #8800FF@1"`, `"radial 50%,50% 40% #FFF@0 #FFF0@1"`, `"conic 50%,50% 90 #F00@0 #00F@1"`.
- **Shapes** also take `--stroke-width`, `--dash`, `--line-cap`, `--line-join`, `--rotate`, `--pivot` and `--opacity`.
- **Text** uses a font file or a built-in Go font (`--font=go-bold`).

```bash
raphael draw canvas --size=800,400 --fill=#1B2A41 \
  | raphael draw text --point=50%,50% --anchor=centre --font-size=72 --fill=#F4F1EA --text="Hello" \
  | raphael draw circle --point=90%,20% --radius=30 --fill=#FFC80099 --output=card.png
```

`raphael <action> <object> --help` lists every flag.

## Drawfiles

```dockerfile
ARG title="Hello, world"
NEW LAYER Card (size: 800,400; fill: "linear 0,0 100%,100% #1B2A41@0 #3E5C76@1")

NEW LAYER Photo FROM photo.jpg (point: 4%,10%; size: 0,320)
MASK circle (point: 24%,50%; radius: 150)
APPLY shadow (offset: 10,10; radius: 12)
MERGE LAYER

NEW LAYER Glow (blend: screen; opacity: 0.6)
DRAW circle (point: 24%,50%; radius: 180; fill: "radial 24%,50% 180 #FFFFFF@0 #FFFFFF00@1")
MERGE LAYER Glow ONTO Card

DRAW text (point: 50%,22%; text: ${title}; font: go-bold; font-size: 72; fill: #F4F1EA)
WRITE TO card.png
```

```bash
raphael run card.dro --arg title=Ada
raphael run --check card.dro      # check it, draw nothing
```

[`_test/showcase.dro`](_test/showcase.dro) uses every instruction, shape, filter, mask and form of value in one sheet; [`_test/redesign.dro`](_test/redesign.dro) every instruction on layers.

- The first `NEW LAYER <name> (size: ...)`, or `NEW LAYER <name> FROM <file>` (or `stdin`), sets the canvas.
- Layers have names; one is active. `DRAW`, `MASK`, `CROP`, `APPLY` and `ROTATE`, `FLIP`, `SCALE`, `EXTEND IMAGE` take the same parameters as the commands, as `name: value`. `DRAW`, `MASK` and `APPLY` act on the active layer; `CROP` and the image transforms on every layer.
- `NEW LAYER <name>` adds a layer, `FROM <file>` with an image; `DUPLICATE LAYER [<name>] AS <new>` copies one; `PICK LAYER` makes one active; `STACK LAYER [<name>] ABOVE|BELOW <other>` or `TO TOP|BOTTOM` reorders; `SET LAYER (opacity; blend)`, `RENAME LAYER ... AS`, `HIDE LAYER`, `SHOW LAYER`, `DELETE LAYER`; `MOVE`, `ROTATE`, `SCALE`, `FLIP`, `SHEAR LAYER [<name>]` transform a layer's content.
- `MERGE LAYER [<name>] [ONTO <other>]` composites a layer onto another, with its `opacity` and one of 25 blend modes (`multiply`, `screen`, `overlay`, `soft-light`, `difference`, `hue`, `erase`, ...); `FLATTEN` merges every visible layer. At each `WRITE` one layer is visible: the others are merged or hidden, which the check enforces.
- `font: DejaVu Sans Bold` finds a font by name in `--font-dir`, `RAPHAEL_FONT_DIRS`, `fonts/` next to the Drawfile and, with `--system-fonts`, the system's fonts; `raphael fonts` lists them. `LOAD FONT ["my font"] FROM my-font.ttf` loads one from elsewhere.
- `SET default (font: Economica Bold; fill: #1B2A41; stroke-width: 2)` gives defaults to the `DRAW`, `MASK` and `CROP` lines that follow.
- `INCLUDE <file>` puts the instructions of another Drawfile where it stands, to share arguments and steps.
- `ARG name=default` declares an argument; `${name}` uses it; `--arg name=value` sets it.
- `WRITE TO <file>` or `WRITE TO stdout (format: jpeg)` writes the image; there may be several.

A Drawfile reads and writes only inside its own directory, unless `--allow-paths` adds another or `--allow-parents=N` lets its paths climb up to N levels with `..`. Canvases and images are limited to 100 megapixels (`--max-pixels`), and there are at most 32 layers (`--max-layers`). The whole Drawfile is checked before anything is drawn; errors name the line. See `.specs/raphael-drawfile.md` for the full language, and `_test/card.dro` for an example.

Syntax colouring for VS Code: [`editors/vscode`](editors/vscode/README.md).

## Go packages

The engine is a library:

| Package | Contents |
| :--- | :--- |
| `pkg/drawfile` | Parse, check and run Drawfiles. |
| `pkg/document` | Layers, the compositor and image limits. |
| `pkg/ops` | The operations. |
| `pkg/value` | The parameter types. |

The command line is in `internal/command`, and the program in `cmd/raphael`.

## Build

You need Go (the version in `go.mod`), GoReleaser and golangci-lint.

```bash
make            # lint, then build dist/raphael_linux_amd64_v1/raphael
make windows    # build dist/raphael_windows_amd64_v1/raphael.exe
make snapshot   # build for every platform (Linux, macOS, Windows)
make test-run   # run the example Drawfile (see _test/test.mk for the others)
make docs       # build the manual as a PDF into build/docs (needs Go only)
make help       # list the targets
```

Logging: `RAPHAEL_LOG_LEVEL=debug` (also `info`, `warn`, `error`, `off`), `RAPHAEL_LOG_STREAM=stderr|stdout|file`.

## Documentation

Every release carries the **raphael Manual** in PDF: what raphael is, getting started, installing, compiling, how it works, and every value, command and Drawfile instruction, with running Drawfiles safely and the errors. Its AsciiDoc source is in `docs/`; `make docs` sets it with [aldvs](https://github.com/dihedron/aldvs).

## Licences

The tests use the `Economica` font (Copyright (c) 2012, Vicente Lamonaca). The built-in Go fonts are under the BSD licence of `golang.org/x/image`. The logo is Raphael's self-portrait as a youth (black chalk, about 1499, Ashmolean Museum, Oxford; public domain, from [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Raphael_colonna_01.jpg)), cleaned up and cut around the head; `docs/common/artwork/logo-full.png` and `logo-dark-full.png` (white, for dark backgrounds) are the full-size versions, `logo.png` and `logo-dark.png` the reduced ones. The manual is set in the Aldine theme of the [aldvs](https://github.com/dihedron/aldvs) manual, in Cardo (SIL Open Font License 1.1, licence in `docs/theme/fonts`).
