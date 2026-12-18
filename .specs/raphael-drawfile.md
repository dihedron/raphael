# raphael: the Drawfile, and one command line for every operation

- **Document version:** `1.1.0`
- **Status:** Approved by the owner on 2026-12-11, with `LOAD` (§4.6) added; built in the order of OI-7: steps 1 to 3 in `v2.0.0`, step 4 (every group of §4) in `v2.1.0`. 0.4.0 gives `LOWER` and `RAISE` a `steps` count (D-8). 0.5.0 adds `INCLUDE` (§4.10, D-9), asked by the owner on 2026-12-11. 0.6.0 adds `--allow-parents` (T-1, D-10). 0.7.0 adds named fonts (§4.6, D-12). 0.8.0 finds fonts by family name in font directories and, on request, among the system's fonts (§4.11, D-13; closes OI-10), and writes the font `LOAD` as `LOAD FROM <file> [AS <name>]`, the name optional (D-14). 0.9.0 adds `SET default (...)` (§4.12, D-15), asked by the owner on 2026-12-11. 0.9.1 states what a blur radius is: a Gaussian of sigma √(2 × radius) (§4.7), asked by the owner on 2026-12-12. 1.0.0 replaces the stack of layers with named layers and an active one (§4.2, §4.6, §5; D-16), designed with the owner on 2026-12-12 in `_test/redesign.dro`: `FROM`, `LAYER`, `LOAD <file>`, `DUPLICATE`, `LOWER`, `RAISE`, `DROP` and `SET layer` go, with no aliases; `CROP` takes `invert`. 1.1.0, asked by the owner on 2026-12-12: Drawfiles are `*.dro` files, and `raphael run` without a name runs the only one in the directory (D-17); the font `LOAD` is `LOAD FONT [<name>] FROM <file>`, like the layers (D-18). 1.2.0, asked by the owner on 2026-12-12: syntax colouring of `*.dro` files in VS Code (§7.1, D-19); a language server and a published extension are in the backlog (`.specs/raphael-backlog.md`, B-5 and B-6); OI-8 goes there too (B-2 to B-4). 1.3.0, asked by the owner on 2026-12-12: TIFF and WebP are read and written, WebP written lossless only (§4.9, D-20). 1.4.0, asked by the owner on 2026-12-12: drawing keeps half-transparent pixels and is anti-aliased (ADR-2, D-21; B-9). 1.5.0, asked by the owner on 2026-12-12: `raphael completion <shell>` (§7, D-22).
- **Baseline:** `.specs/raphael_specification.md`, `.specs/raphael-fixes.md`.
- **Version:** the command line changes (§7), so the release is `v2.0.0`; 1.0.0 changes the Drawfile's layer instructions, so its release is `v3.0.0`.

## 1. What it is

A **Drawfile** describes an image the way a Dockerfile describes a container: arguments (`ARG`), a first layer (`NEW LAYER`), a list of steps, and one or more ends (`WRITE TO`). `raphael run` reads it, checks every step, then runs them in order.

```dockerfile
# a card with a round photo, a shadow and a caption
ARG name="Hello"
ARG photo=portrait.jpg
ARG brand="linear 0%,0% 100%,100% #FF8800@0 #8800FF@1"

NEW LAYER Card (size: 800,400; fill: #F4F1EA)

NEW LAYER Photo FROM ${photo} (point: 5%,10%; size: 320,320)
MASK circle (point: 25%,50%; radius: 160)
APPLY shadow (offset: 8,8; radius: 12; fill: #00000080)
MERGE LAYER

NEW LAYER Glow (blend: screen; opacity: 0.6)
DRAW circle (point: 25%,50%; radius: 200; fill: "radial 25%,50% 200 #FFFFFF@0 #FFFFFF00@1")
MERGE LAYER Glow ONTO Card

DRAW text (point: 50%,30%; text: ${name}; font: go-bold; font-size: 72; fill: #1B2A41)
DRAW rectangle (point: 75%,50%; size: 100,350; rotate: 45; fill: ${brand}; stroke: #112233AA; stroke-width: 4)
DRAW star (point: 90%,15%; points: 5; radius: 40,16; fill: #FFC800)

WRITE TO card.png
WRITE TO stdout (format: jpeg; quality: 85)
```

`raphael run --arg name=Ada --arg photo=ada.jpg` renders the same card for someone else.

Every step that makes sense on a single image is also a command, with the same name and the same parameters as flags (§7): `DRAW rectangle (size: 100,350; rotate: 45)` is `raphael draw rectangle --size=100,350 --rotate=45`.

## 2. Requirements

- **FR-1** `raphael run [FILE]` runs a Drawfile. A Drawfile is a `*.dro` file; FILE may be any file, but without FILE `raphael run` runs the only `*.dro` in the current directory, and with none or several it is an error that names them. `-` reads the Drawfile from standard input.
- **FR-2** `raphael run --check [FILE]` reads and checks the Drawfile, then stops without drawing.
- **FR-3** The whole Drawfile is read, its arguments substituted and every step checked before the first step runs: unknown instructions, objects or parameters, bad values, missing required parameters, undefined arguments and a broken layer sequence (§5) are reported with the line. Nothing is drawn or written.
- **FR-4** One canvas size for the whole run, set by the first `NEW LAYER`. Every layer has that size. Only `CROP` and the image-wide transforms (§4.8) change it, for all layers at once.
- **FR-5** Layers have names and an order (§4.6); one of them is the active layer. Drawing, masking and filters act on the active layer; the layer instructions act on the active layer or on one they name. `WRITE` writes the one visible layer; the run is not changed.
- **FR-6** At least one `WRITE`, after the first `NEW LAYER`; each writes the image as it is at that point. At most one `WRITE TO stdout`.
- **FR-7** At each `WRITE`, and at the end of the Drawfile, every layer but one is merged or hidden: one visible layer is left. Otherwise it is an error of the check, which names the visible layers: `card.dro:31: WRITE TO card.png: 2 visible layers (Photo, Shadow): merge or hide all but one`.
- **FR-8** Each instruction that changes one image has a command (§7), with parameters equal to the flags.
- **FR-9** Arguments: `ARG name[=default]` declares one; `${name}` in a value is replaced by it; `raphael run --arg name=value` (repeatable) sets it. An argument used but neither declared with a default nor set is an error; `--arg` for an undeclared name is an error.
- **FR-10** Errors name the file, the line and the instruction: `card.dro:12: DRAW rectangle: unknown parameter "colur"`.

## 3. Syntax

```ebnf
drawfile    = { line } .
line        = [ instruction ] NEWLINE | comment NEWLINE .
comment     = "#" { any character } .          (* only as the first non-blank character *)
instruction = KEYWORD { word } [ params ] .
params      = "(" [ param { ";" param } [ ";" ] ] ")" .
param       = name ":" value .
value       = quoted | bare .
quoted      = '"' { character | '\"' | '\\' | '\$' } '"' .
bare        = text up to the next ";" or ")", trimmed .
```

- Keywords and objects are case-insensitive: `DRAW TEXT` is `draw text`. Keywords are written in capitals and objects in lower case by convention. Parameter names are lower case.
- A **layer name** is one word or a quoted string (`Title`, `"My Background"`); names compare as font names do, case and runs of spaces aside, so `title` is `Title`. Where the grammar of §4.6 expects a name or a keyword (`DUPLICATE LAYER AS Copy`), an unquoted keyword is the keyword and a quoted one the name: `DUPLICATE LAYER "AS" AS Copy`. A word that comes from `${...}` is a name.
- A `#` starts a comment only at the start of a line, so `fill: #112233` needs no quotes. A value with `;`, `)` or a leading or trailing space is quoted.
- The parameters may span several lines; nothing else does.
- `${name}` is replaced in values and in the words after a keyword (`WRITE TO ${out}`), never in keywords or parameter names. `\$` is a literal `$`. The replacement is text and is not read again for `${`.
- Paths are relative to the Drawfile's directory (to the current directory when the Drawfile comes from standard input).

### 3.1 Values

The Drawfile and the flags use the same types, parsed by the same code (ADR-1).

| Type | Form | Examples |
| :--- | :--- | :--- |
| length | a number of pixels, or a percentage | `120`, `12.5`, `50%` |
| point | `x,y`, two lengths; `x` from the left, `y` from the top | `600,200`, `50%,50%` |
| size | `width,height`, two lengths | `100,350`, `100%,25%` |
| radius | one length, or `rx,ry` | `40`, `40,16` |
| angle | degrees, clockwise | `45`, `-90` |
| range | `start,end`, two angles | `0,270` |
| colour | `#RGB`, `#RGBA`, `#RRGGBB`, `#RRGGBBAA` | `#112233AA` |
| paint | `none`, a colour, or a gradient (§3.2) | `#FFF`, `none` |
| number, boolean, text, path | as written | `0.5`, `true`, `"Hello"`, `fonts/a.ttf` |

A percentage is of the canvas: of its width for `x` and widths, of its height for `y` and heights, of the shorter side for a single radius and for a stroke width. Percentages are resolved when the step runs, so they follow the canvas after a `CROP` or a `SCALE image`.

### 3.2 Gradients

A gradient is a paint, written in one value (quoted, because it has spaces):

| Form | Meaning |
| :--- | :--- |
| `linear <point> <point> <stop>...` | from the first point to the second |
| `radial <point> <length> <stop>...` | from the centre out to the radius |
| `conic <point> <angle> <stop>...` | around the centre, starting at the angle |

A stop is `colour@offset`, the offset from 0 to 1 or a percentage: `"radial 50%,50% 40% #FFFFFF@0 #FFFFFF00@100%"`. At least two stops. An `ARG` holding a gradient gives it a name: `fill: ${brand}`.

## 4. Instructions

### 4.1 `ARG`

`ARG name[=default]`, one per line, before or after `FROM`. The name is letters, digits, `-` and `_`.

### 4.2 The first layer

The first `NEW LAYER` (§4.6) sets the canvas; it comes before every other instruction that draws, but after `ARG`, `INCLUDE`, `LOAD FONT` and `SET default`, which may come first.

| Form | Meaning |
| :--- | :--- |
| `NEW LAYER <name> (size; fill; opacity; blend)` | A new canvas of `size`. `fill` (a paint) defaults to `none` (transparent). |
| `NEW LAYER <name> FROM <path> (opacity; blend)` | An image file; its size is the canvas size. |
| `NEW LAYER <name> FROM stdin (opacity; blend)` | An image from standard input (not with `raphael run -`); once in a Drawfile. |

A file named `stdin` is written `./stdin`.

### 4.3 `DRAW <object> (...)`

Every shape takes:

| Parameter | Default | Meaning |
| :--- | :--- | :--- |
| `fill` | `#000000` | paint inside the shape; `none` for no fill |
| `stroke` | `none` | paint of the outline |
| `stroke-width` | `1` | width of the outline |
| `dash` | none | dash pattern, lengths: `10,4` or `10,4,2,4` |
| `line-cap` | `butt` | `butt`, `round`, `square` |
| `line-join` | `miter` | `miter`, `round`, `bevel` |
| `rotate` | `0` | angle about the shape's centre (`pivot` moves it) |
| `pivot` | the centre | point to rotate about |
| `opacity` | `1` | 0 to 1, for this shape |

| Object | Own parameters |
| :--- | :--- |
| `line` | `from`, `to` (points); `fill` is ignored, `stroke` defaults to `#000000` |
| `polyline` | `points` (`x,y x,y ...`, at least 2); as `line` |
| `polygon` | `points` (at least 3) |
| `regular-polygon` | `point` (centre), `radius`, `sides` (at least 3) |
| `star` | `point` (centre), `points` (at least 3), `radius` (`outer,inner`) |
| `rectangle` | `point` (top-left), `size`, `corner` (corner radius) |
| `circle` | `point` (centre), `radius` |
| `ellipse` | `point` (centre), `radius` (`rx,ry`) |
| `arc` | `point` (centre), `radius`, `range`; an open curve, as `line` |
| `sector` | `point` (centre), `radius`, `range`; a pie slice |
| `ring` | `point` (centre), `radius` (`outer,inner`) |
| `path` | `d`: SVG path data (`M L H V C S Q T A Z`, absolute and relative) |
| `text` | `point`, `text`, `font`, `font-size`, `anchor` (`top-left` ... `bottom-right`, `centre`), `size` (a box: `point` is its corner and `anchor` the place in it; not with `width`), `width` (wraps the text), `align` (`left`, `centre`, `right`), `line-spacing` |
| `image` | `path`, `point` (top-left), `size` (scaled to it; one side `0` keeps the ratio) |

`font` is a path, or one of the built-in Go fonts (`go`, `go-bold`, `go-italic`, `go-mono`, ...; BSD licence, already in `golang.org/x/image`). Default `go`. Today's `circular-arc` and `elliptical-arc` become `arc`.

### 4.4 `MASK <shape> (...)`

The active layer keeps only what lies inside the shape; the rest becomes transparent. The size does not change. The shapes and their geometry are the closed shapes of §4.3 (`rectangle`, `circle`, `ellipse`, `sector`, `ring`, `polygon`, `regular-polygon`, `star`, `path`) and `text` (the outlines of the letters), with `rotate` and `pivot`; `invert: true` keeps the outside; `feather` (a length) softens the edge with a Gaussian blur, as `blur` with that radius. This is how a shape cuts one layer: `NEW LAYER Photo FROM photo.jpg`, `MASK circle`, `MERGE LAYER`.

### 4.5 `CROP <shape> (...)`

The whole image (every layer, hidden ones too) is cut to the shape's bounding box; pixels outside the shape become transparent, so `CROP circle` gives a round image on a transparent square. `invert: true` clears the inside of the shape on every layer instead, and keeps the size, since the outside's bounding box is the whole canvas. `CROP rectangle` is today's `transform crop`. `CROP auto` trims the border that is transparent in the visible layers. To cut one layer, `MASK` it.

### 4.6 Layers

Every layer has a name, unique in the Drawfile at any time, an opacity (0 to 1, default 1), a blend mode (default `normal`) and a visibility; layers are in an order, the lowest first. One layer is the **active** one: `DRAW`, `MASK` and `APPLY` act on it. `<VERB> LAYER (...)` acts on the active layer, `<VERB> LAYER <name> (...)` on the named one, which does not become active.

| Instruction | Meaning |
| :--- | :--- |
| `NEW LAYER <name> (fill; opacity; blend)` | A new transparent layer, or filled with the paint `fill`, right above the active one; it becomes active. The first `NEW LAYER` takes `size` instead and sets the canvas (§4.2). |
| `NEW LAYER <name> FROM <path> (point; size; rotate; opacity; blend)` | A new layer holding the image, its top-left corner at `point` (default `0,0`), scaled to `size` if given (one side `0` keeps the ratio), right above the active one; it becomes active. `FROM stdin` reads standard input. |
| `DUPLICATE LAYER [<name>] AS <new> (opacity; blend)` | A copy of the layer, right above it, with its opacity and blend mode unless given; the copy becomes active. |
| `PICK LAYER <name>` | Make the layer active. |
| `STACK LAYER [<name>] ABOVE <other>`, `... BELOW <other>`, `... TO TOP`, `... TO BOTTOM` | Move the layer in the order; the active layer stays the same layer. |
| `SET LAYER [<name>] (opacity; blend)` | Change the layer's settings; what is not given stays. |
| `RENAME LAYER [<name>] AS <new>` | Give the layer another name. |
| `HIDE LAYER [<name>]`, `SHOW LAYER [<name>]` | A hidden layer is left out of `MERGE`, `FLATTEN`, `WRITE` and `CROP auto`; image-wide transforms and `CROP` still change it. |
| `DELETE LAYER [<name>]` | Discard the layer. The only layer cannot be deleted. |
| `MERGE LAYER [<name>] ONTO <other>` | Composite the layer onto the other, with its opacity and blend mode, wherever the two are in the order; the other keeps its name, place, opacity and blend mode, and becomes active. Layers between the two are not part of it. |
| `MERGE LAYER [<name>]` | Merge the layer onto the one right below it. |
| `FLATTEN` | Composite every visible layer, from the lowest up, into the lowest visible one, which becomes active, with opacity 1 and blend `normal`; hidden layers stay. |
| `LOAD FONT [<name>] FROM <path>` | Load a font file (TrueType or OpenType), which `font:` of `DRAW text`, `MASK text` and `CROP text` then uses: by the names in its file (`font: Economica Bold`, and the family alone for a regular style), or by the name given only (`LOAD FONT Caption FROM x.ttf`, `font: caption`); the name is one word or quoted (§3), as a layer's: `LOAD FONT "My Font" FROM x.ttf`. That name is not one of the built-in Go fonts and is given once; the step may come before the first layer, like `ARG`. The file is read and checked when the step runs, through the same confinement as every path (T-1), at most 32 MiB. |

When the active layer is deleted or hidden, the layer right below it becomes active, or the one right above if it was the lowest. A hidden layer cannot be merged, or merged onto: `SHOW` it first. Every layer, hidden ones too, counts toward the limit of layers (T-2). To draw an image into the active layer, `DRAW image (path: ...)`.

**Blend modes**, as in the W3C Compositing and Blending Level 1 (CSS `mix-blend-mode`) unless noted:

| Group | Modes |
| :--- | :--- |
| normal | `normal` |
| darken | `multiply`, `darken`, `colour-burn`, `linear-burn` (Photoshop) |
| lighten | `screen`, `lighten`, `colour-dodge`, `add` (linear dodge) |
| contrast | `overlay`, `soft-light`, `hard-light`, `linear-light`, `vivid-light`, `pin-light` (Photoshop) |
| comparison | `difference`, `exclusion`, `subtract`, `divide` |
| component | `hue`, `saturation`, `colour`, `luminosity` |
| alpha | `erase` (destination-out: the layer cuts holes below), `inside` (source-atop: the layer shows only where the layer below has pixels) |

### 4.7 Layer transforms and filters

Layer transforms move a layer's content inside the canvas, the active one or the one they name (`MOVE LAYER Title (offset: 4,4)`); what leaves the canvas is lost. Filters act on the active layer.

| Instruction | Parameters |
| :--- | :--- |
| `MOVE LAYER [<name>]` | `offset` (`dx,dy`, lengths) |
| `ROTATE LAYER [<name>]` | `angle`, `pivot` (default the centre) |
| `SCALE LAYER [<name>]` | `factor` (one number, or `fx,fy`), `pivot` |
| `FLIP LAYER [<name>]` | `axis` (`horizontal`, `vertical`) |
| `SHEAR LAYER [<name>]` | `angle` (`ax,ay` in degrees, less than 89; one angle for both), about the centre |

`APPLY <filter> (...)` filters the active layer:

| Filter | Parameters |
| :--- | :--- |
| `blur` | `radius`: a Gaussian of sigma √(2 × radius), so 250, the largest, is a sigma of about 22; blurring again adds the sigmas as squares |
| `sharpen`, `unsharp` | `unsharp`: `radius` (a Gaussian of sigma √(10 × radius)), `amount` |
| `brightness`, `contrast`, `saturation` | `amount` (-1 to 1) |
| `hue` | `angle` |
| `gamma` | `amount` (> 0) |
| `grayscale`, `sepia`, `invert` | none |
| `threshold` | `level` (0 to 255) |
| `emboss`, `edges` | none |
| `noise` | `amount`, `monochrome`, `seed` (the same seed gives the same noise) |
| `tint` | `fill` (a colour), `amount` |
| `shadow` | `offset`, `radius` (as `blur`), `fill` (a colour): a blurred, tinted copy of the layer's alpha, drawn under it |

### 4.8 Image-wide transforms

| Instruction | Parameters |
| :--- | :--- |
| `ROTATE IMAGE` | `angle`, `resize` (grow the canvas to fit, default `false`) |
| `FLIP IMAGE` | `axis` |
| `SCALE IMAGE` | `factor`, or `size` (one side `0` keeps the ratio) |
| `EXTEND IMAGE` | `border` (`top,right,bottom,left`, or one length), `fill`: grows the canvas |

They act on every layer, hidden ones too. `EXTEND IMAGE` paints its `fill` into the new border of the lowest layer.

### 4.9 `WRITE TO`

- `WRITE TO <path> (quality)`: the format comes from the extension (`.png`, `.jpg`, `.jpeg`, `.gif`, `.bmp`, `.tif`, `.tiff`, `.webp`); `quality` is for JPEG (1 to 100, default 90). TIFF is written with Deflate compression; WebP lossless (VP8L), so `quality` does not apply to it. Images are read in the same formats (WebP lossy or lossless).
- `WRITE TO stdout (format; quality)`: `format` defaults to `png`.

### 4.10 `INCLUDE`

`INCLUDE <file>` puts the instructions of another Drawfile where it stands, as if they were written there: they share the arguments, the layers and the rules of §5 with the including file, so a shared file of `ARG`s, a frame of steps or a whole tail of `MERGE`s and `WRITE`s can be included.

- The path is literal (no `${...}`), relative to the directory of the Drawfile that runs, and confined like every other path (T-1, `--allow-paths`). An included file may include others.
- Included files are read when the Drawfile is checked, not when it runs, so that `--check` and §5 see every step.
- Errors and warnings in an included file name that file and its line: `frame.dro:3: DRAW rectangle: unknown parameter "colur"`.
- Limits (T-3): at most 8 nested includes; a file that includes itself, directly or through others, is an error; each file at most 1 MiB, and at most 10,000 instructions in all, includes counted.

### 4.11 Fonts by family name

`font:` (in `DRAW text`, `MASK text`, `CROP text` and `raphael draw text`) is looked up in this order:

1. a font loaded with `LOAD FONT [<name>] FROM <file>` (§4.6);
2. a built-in Go font (`go`, `go-bold`, ...);
3. a value with a `/` or `\`, or ending in `.ttf` or `.otf`, is a file, opened as every path (T-1);
4. otherwise a family name, `font: DejaVu Sans Bold` or `font: dejavu sans` (the regular style), case and spaces aside, found in the font directories, in order: each `--font-dir` (repeatable; also `RAPHAEL_FONT_DIRS`, a list like `PATH`), then a `fonts` directory next to the Drawfile, then, with `--system-fonts` (or `RAPHAEL_SYSTEM_FONTS=true`), the system's: on Linux `$XDG_DATA_HOME/fonts` (`~/.local/share/fonts`), `~/.fonts` and `fonts` in each of `$XDG_DATA_DIRS` (`/usr/local/share`, `/usr/share`); on macOS `~/Library/Fonts`, `/Library/Fonts`, `/System/Library/Fonts`; on Windows `%LOCALAPPDATA%\Microsoft\Windows\Fonts` and `%WINDIR%\Fonts`. The first font of a name wins;
5. a name not found there is tried as a file, as before 0.8.0; if there is no such file, the error names the font and points to `raphael fonts`.

The directories are scanned once, when a name first needs them: `.ttf` and `.otf` files (font collections, `.ttc`, are not read), at most 8 levels deep and 20,000 files in all, each through an `os.Root` on its directory, so that a link does not lead out of it; a file over 32 MiB or that is not a font is skipped. A font's name is its typographic family and style from its `name` table (IDs 16 and 17), else its family and subfamily (1 and 2). `raphael fonts [--font-dir DIR]... [--system-fonts]` lists the names it finds, with their files.

The system's fonts are off by default: with them, the same Drawfile draws differently on two machines, and someone else's Drawfile could choose among the fonts installed on yours (T-6).

### 4.13 `REQUIRE <range>`

Specified in `raphael-require-and-update-check.md` (B-13): the Drawfile needs a raphael inside the range (`>=3.3.0 <4.0.0`, `^3.3`, `~3.3.1`), read before any other instruction; an unmet or unreadable one stops the run, with its line, ahead of any other error. Development builds (0.0.0) skip it, or take `RAPHAEL_ASSUME_VERSION`.

### 4.12 `SET default (...)`

`SET default (name: value; ...)` gives defaults to the parameters of the `DRAW`, `MASK` and `CROP` lines that follow it: `SET default (font: Economica Bold; font-size: 24; fill: #1B2A41; stroke-width: 2)`.

- A line that gives a parameter itself keeps its own value; a line whose step has no parameter of that name is not touched (`font` does not reach `DRAW circle`).
- The defaults hold from the line on, through and after `INCLUDE`s (an included file can hold them); a later `SET default` changes the names it gives and keeps the others.
- Each name is a parameter of some `DRAW`, `MASK` or `CROP` step, and its value is checked on the `SET default` line, against such a step: an unknown name or a bad value is an error with that line. `SET default` takes at least one parameter and no word after `default`.
- It may come before the first layer, like `ARG`; `${...}` is substituted in its values as in every parameter.
- It does not reach `APPLY`, `LOAD FONT`, the layer instructions or the image transforms, whose parameters (`fill` of `EXTEND IMAGE`, `opacity` of `NEW LAYER`) mean other things.

## 5. The layer sequence, checked before the run

A Drawfile has no branches, its `INCLUDE`s are expanded and its arguments substituted when it is checked, so the checker knows every layer's name, place and visibility, and which is active, at every line: it runs the layer instructions of §4.6 on layers without pixels, with the same code as the run. These are errors, with the line: a step that draws, masks, filters, crops or transforms before the first `NEW LAYER`, or a first `NEW LAYER` without `size` or `FROM`; `size` on a later `NEW LAYER`; a name that is not a layer, or that is taken; `MERGE` of a layer onto itself, of the lowest layer without `ONTO`, of or onto a hidden layer; `STACK` of a layer above or below itself; `DELETE` of the only layer; `FLATTEN` with no visible layer; more layers than the limit (T-2); at a `WRITE` or at the end of the Drawfile, more or fewer than one visible layer (FR-7); no `WRITE`; two `WRITE TO stdout`; two `FROM stdin`.

## 6. Operations by group

| Group | Drawfile | Command |
| :--- | :--- | :--- |
| start | the first `NEW LAYER <name> (size; fill)` | `raphael draw canvas --size --fill` |
| draw | `DRAW <object> (...)` | `raphael draw <object> ...` |
| mask | `MASK <shape> (...)` | `raphael mask <shape> ...` |
| crop | `CROP <shape> (...)` | `raphael crop <shape> ...` |
| filter | `APPLY <filter> (...)` | `raphael apply <filter> ...` |
| transform | `MOVE`, `ROTATE`, `SCALE`, `FLIP`, `SHEAR LAYER` | `raphael move image`, `raphael shear image`; `rotate`, `flip` and `scale image` cover the others on a single image |
| transform | `ROTATE`, `FLIP`, `SCALE`, `EXTEND IMAGE` | `raphael <action> image ...` |
| crop | `CROP auto` | `raphael crop auto` |
| layers | `NEW`, `DUPLICATE`, `PICK`, `STACK`, `SET`, `RENAME`, `HIDE`, `SHOW`, `DELETE`, `MERGE LAYER`, `FLATTEN` | none: a single image has one layer |
| arguments, output | `ARG`, `WRITE` | none: `--output` is `WRITE` |

## 7. The command line

`raphael <action> <object>`; each command reads one image and writes one image (`--input`, `--output`, `-` for the standard streams), as today. The flags are the parameters of §4, with the types of §3.1: `--point=600,200`, `--size=100,350`, `--fill=#112233AA`. Besides §6:

- `raphael run [FILE] [--check] [--arg name=value]... [--allow-paths DIR]... [--allow-parents N] [--max-pixels N] [--max-layers N]`
- `raphael show size`, `raphael show pixel --point` (today's `info`), `raphael version`
- `raphael completion bash|zsh|fish|powershell` prints the shell's completion script: commands, objects and options, with their descriptions where the shell shows them; files elsewhere. The scripts are static, generated from the go-flags parser, so pressing TAB never runs raphael. The release archives hold them (`completions/`), and the Linux packages install bash's, zsh's and fish's.

What changes from today: `transform` and `info` go; `zoom` becomes `scale image`; `circular-arc` and `elliptical-arc` become `arc`; `--colour`, `--fill` (a flag) and `--stroke` (a width) become `--fill`, `--stroke` (paints) and `--stroke-width`; `draw image --image` becomes `--path`; the corner radius of `rectangle` becomes `--corner`. `--point`, `--size` and `--radius` stay, and accept percentages.

### 7.1 Editors

`editors/vscode` is a VS Code extension with no code: it makes `*.dro` files the language `drawfile` and colours them with a TextMate grammar (`syntaxes/drawfile.tmLanguage.json`), which other editors (Sublime Text, TextMate, Zed, GitHub's linguist) can read too. It colours comments, keywords, objects, the words `FROM`, `AS`, `TO`, `ONTO`, `ABOVE`, `BELOW`, `TOP` and `BOTTOM`, `ARG` names, `${...}`, quoted strings, parameter names, colours, numbers and percentages, `true`, `false`, `none` and the gradient forms. The comment is `#` at the start of a line; brackets and quotes close themselves. A test checks that the grammar knows every keyword and object of the parser, so the two cannot drift.

## 8. Design

- **ADR-1 One definition per operation.** Each operation is the go-flags struct of its command, plus `Apply(*Document) error`. The command's `Execute` reads the input, calls `Apply` on a one-layer document and writes the output. The Drawfile parser turns `name: value` into `--name=value` and parses it into the same struct with go-flags: names, defaults, choices and required parameters are the same in both. The value types of §3.1 (`Length`, `Point`, `Size`, `Radius`, `Range`, `Colour`, `Paint`) are go-flags `Unmarshaler`s in `pkg/value`; a `Length` keeps its unit and is resolved against the canvas in `Apply`.
- **ADR-2 The document** is the canvas size, an ordered list of layers, each an `*image.NRGBA` with its name, opacity, blend mode and visibility, and the active layer. Shapes, gradients, dashes, clips and paths are drawn with `gg`, anti-aliased, on a blank context of the layer's size; what it drew is composited over the layer in straight alpha, and a solid fill of a whole layer is set without `gg`. `gg` keeps 8-bit premultiplied pixels, so drawing on the layer itself would round every half-transparent pixel at each step (B-9). The layer instructions are methods of the document that skip the pixels of a layer that has none, so the checker runs them on layers without pixels (§5) and cannot disagree with the run.
- **ADR-3 Our own compositor.** `MERGE`, `FLATTEN` and `WRITE` use one function with the W3C formulas (separable modes per channel, the four component modes through luminosity and saturation), on straight alpha. Not `gg`: its drawing context exposes four modes. Not `bild/blend`: it reads premultiplied pixels as straight alpha, which is wrong for semi-transparent layers. About 200 lines, each mode tested against values computed by hand (AC-4).
- **ADR-4 Filters from `bild`** (`blur`, `adjust`, `effect`, `noise`, `segment`), already a dependency; colour filters run on straight-alpha pixels, convolutions on premultiplied ones, so that a transparent edge does not turn dark (AC-6).
- **ADR-5 Check, then run.** The parser substitutes the arguments, builds the list of operations with every parameter parsed, and checks the layer sequence (§5) before the first `Apply`. Files are opened when their step runs.
- **ADR-6 File access through `os.Root`**, opened on the Drawfile's directory, on each `--allow-paths` and, with `--allow-parents N`, on the directory N levels above the Drawfile's (T-1).
- **ADR-7 SVG path data** is parsed by a small parser of our own (the `d` grammar of SVG 1.1, about 250 lines), fuzzed (AC-11).
- **Packages** (the layout of `AGENTS.md`): `pkg/drawfile` (lexer, parser, checker, runner), `pkg/document` (layers, compositor, limits, encoders), `pkg/ops` (the operations), `pkg/value` (the parameter types), `pkg/metadata` (build metadata); `internal/command` (the command line, one generic `Command[T]` over the operations); `cmd/raphael` (the program). The engine is public, so that Go programs can run Drawfiles.
- **ADR-8 One geometry per shape.** A shape's geometry (`ops.Rectangle`, `ops.Star`, `ops.Text`, ...) is one struct; `Draw[S]`, `Mask[S]` and `Crop[S]` add the paint, the mask or the crop to it, so the three accept the same geometry parameters. Masks fill the shape on a blank canvas and use its coverage. Layer transforms are affine maps of a layer (`golang.org/x/image/draw`, bilinear).
- **Found while building:** `gg`'s `DrawEllipticalArc` (still in v0.52.9) leaves its scale out of the path (it draws a dot), so arcs are built from segments; `gg` writes text in a solid colour only, so a gradient fills the text through a mask; `gg`'s text anchor counts from the top (`ay=0` is the top).

## 9. Threat model

A Drawfile may come from someone else, like a Dockerfile from the Internet. `raphael run` must not let it do more than draw.

| Threat | What can happen | Answer |
| :--- | :--- | :--- |
| **T-1** A path in the Drawfile (`WRITE TO ../../.bashrc`, `DRAW image (path: /etc/shadow)`), also through an `ARG` | Overwrite or probe files outside the project. | All paths are opened through `os.Root` on the Drawfile's directory: absolute paths and `..` that leave it are errors. `--allow-paths=DIR` (repeatable) adds a directory; `--allow-parents=N` (0 to 8, default 0) lets paths climb at most N levels with `..`, by adding the directory N levels above the Drawfile's; a climb that reaches the root of the file system is refused, since it would open everything. |
| **T-2** A huge canvas, many layers, a decompression bomb, a large blur or many points | Memory or CPU exhaustion. | Limits, each with a flag: canvas at most 100 megapixels (`--max-pixels`), checked again after every `SCALE`, `EXTEND` and `ROTATE image`; at most 32 layers (`--max-layers`); an image's size is read with `image.DecodeConfig` and checked before it is decoded; radius of a blur, shadow or feather at most 1000, of `unsharp` at most 250 (its blur is 5 × radius); at most 10,000 points in `points` and `d`. Measured by `BenchmarkLimits` (pkg/ops): a 1000-pixel blur, feather or shadow costs about 0.02–0.05 s and 15–20 MB per megapixel with the SIMD loop of release builds, about 0.03–0.09 s without it (16 cores; `.specs/raphael-blur.md`), so up to about 5 s (9 s without SIMD) and 2 GB at the canvas limit; the time of a whole Drawfile is bounded by the caller. |
| **T-3** A huge or hostile Drawfile or argument | The parser loops or allocates without bound. | At most 1 MiB a Drawfile and 10,000 instructions in all, `INCLUDE`d files counted; at most 8 nested `INCLUDE`s, and none that loops; a value after substitution at most 64 KiB; the replacement is not read again, so arguments cannot expand recursively; the parser is fuzzed (AC-11). |
| **T-4** A crafted image or font | The decoder or the font parser panics. | Dependencies kept current (`govulncheck`); a panic in a step is recovered and reported as that step's error. |
| **T-5** Error messages | Quoting a file's content. | Messages name the path and the error, never the content. |
| **T-6** Font directories and the system's fonts | A Drawfile picks among the fonts installed on the machine, so its image depends on it (and tells what is installed); a font directory holds many or huge files. | The font directories are only read, each through an `os.Root`, and only what the user names (`--font-dir`, `RAPHAEL_FONT_DIRS`) or the `fonts` directory next to the Drawfile; the system's are read only with `--system-fonts` or `RAPHAEL_SYSTEM_FONTS=true`; at most 8 levels and 20,000 files, a font at most 32 MiB; fonts that do not parse are skipped. |

## 10. Acceptance

- **AC-1** The example of §1 writes `card.png` and a JPEG to standard output; the PNG matches a committed golden image within ±2 per channel. With `--arg name=Ada` the text differs and nothing else.
- **AC-2** For every instruction of §6 that has a command, the Drawfile and the command give the same image from the same input (one table test walks all of them).
- **AC-3** `--check` reports a typo in a parameter, an undefined `${x}` and a `MERGE LAYER` of the lowest layer, each with its line; nothing is drawn; exit 1.
- **AC-4** Each blend mode, for a set of colour pairs and alphas, gives the W3C value within ±1 (a table of values computed by hand); `NEW LAYER Red (opacity: 0.5; fill: #F00)` over a white layer gives `#FF8080` after `MERGE LAYER`.
- **AC-5** `point: 50%,50%` on an 800×400 canvas is `400,200`; after `SCALE image (factor: 0.5)` the same step draws at `200,100`.
- **AC-6** `APPLY blur` on a layer with a red disc on transparent gives no dark fringe (no pixel darker than the disc's colour, alpha ignored).
- **AC-7** `MASK circle` keeps the inside and clears the corners; `invert: true` the reverse; `CROP circle (point: 50,50; radius: 50)` gives a 100×100 image with transparent corners.
- **AC-8** `WRITE TO ../x.png`, `DRAW image (path: /etc/passwd)` and the same through an `ARG` fail with a path error; with `--allow-paths=..` the first works, and so it does with `--allow-parents=1`, which still refuses `../../x.png`; `--allow-parents=9` and a climb to the root of the file system are errors.
- **AC-9** `NEW LAYER A (size: 20000,20000)` fails with the pixel limit; so does `SCALE IMAGE (factor: 100)` on a 2000×2000 canvas; a PNG header claiming 100,000×100,000 fails before decoding.
- **AC-10** Two visible layers at a `WRITE`, or at the end of the Drawfile, are an error of the check that names them; with one of them hidden, the image is the other.
- **AC-12** `NEW LAYER A FROM a.png (point: 10,10)` adds a layer with the image at `10,10`, the rest transparent, right above the active layer.
- **AC-13** A Drawfile that `INCLUDE`s a file of `ARG`s and one of steps gives the same image as the same instructions written out; a typo in the included file is reported with its name and line; an include outside the directory, one that includes itself, and nesting deeper than 8 fail at `--check`.
- **AC-14** `LOAD FONT Economica FROM economica.ttf` then `DRAW text (font: Economica)` gives the image of `DRAW text (font: economica.ttf)`; a name loaded twice, the name of a built-in font, `LOAD FONT` without `FROM` or without a file, and a file that is not a font are errors with their line.
- **AC-15** `font: Economica` and `font: economica bold` find the fonts of `_test/Economica` given with `--font-dir`, and in a `fonts` directory next to the Drawfile, and draw as the same files by path; the first directory wins a name found twice; a file that is not a font is skipped; an unknown name is an error that names it; `LOAD FONT FROM economica-bold.ttf` without a name answers to `font: economica bold`; `raphael fonts --font-dir _test/Economica` lists the four styles.
- **AC-11** Fuzz targets for the Drawfile parser and the SVG path parser; their seeds (the Drawfiles and paths in `testdata/`) run in `go test`.
- **AC-17** The layer instructions of §4.6 (`_test/redesign.dro` uses each): `NEW LAYER` and `DUPLICATE LAYER` put the layer right above, and make it active; `STACK`, `RENAME`, `SET`, `HIDE`, `SHOW` and `DELETE` act on the layer named, or on the active one; deleting or hiding the active layer makes the one below active, or the one above for the lowest; `MERGE LAYER A ONTO B` with a layer between them gives `B` with `A` composited and the layer between untouched; `FLATTEN` leaves hidden layers; names ignore case; `CROP circle (invert: true)` clears the inside on every layer and keeps the size; every error of §5 is reported with its line before anything runs.
- **AC-16** `SET default (font: economica.ttf; font-size: 30; fill: #F00)` then `DRAW text (point: 0,0; text: Hi)` gives the image of `DRAW text (point: 0,0; text: Hi; font: economica.ttf; font-size: 30; fill: #F00)`; a parameter given on the line wins; a later `SET default` overrides one name and keeps the others; a default in an included file holds after the `INCLUDE`; `DRAW circle` is not touched by `font`; an unknown name, a bad value and `SET default` without parameters are errors with their line.

## 11. Decisions and open issues

Open issues still open are in `.specs/raphael-backlog.md`.

Decided by the owner on 2026-12-11, for 0.1.0's open issues:

- **D-1** (OI-1) The command line changes, `v2.0.0`, no aliases; `--point`, `--size` and `--colour`-style compound flags keep their parsed types.
- **D-2** (OI-2) `fill`, `stroke` and `stroke-width`, as paints.
- **D-3** (OI-3) `ARG` from the first version.
- **D-4** (OI-4) The blend modes and the larger palette of §4.3 to §4.8.
- **D-5** (OI-5) Percentages.
- **D-6** (OI-6) Unmerged layers are a warning. Changed by D-16: an error.

- **D-16** Named layers, designed by the owner on 2026-12-12 (`_test/redesign.dro`): layers have names and one is active, as in an image editor, in place of a stack whose top is drawn on. The old layer instructions go without aliases (the owner: not used for anything serious yet), so the release is `v3.0.0`. `CROP` acts on every layer and `MASK` on one, so there is no `CROP` of one layer (it would be `MASK`); `CROP` takes `invert`. A layer left over at a `WRITE` is an error, no longer a warning (D-6 changes): a hidden layer is the way to keep one. New layers go right above the one they come from, as in GIMP. A layer named in an instruction does not become active.

- **D-17** Drawfiles are `*.dro` files, decided by the owner on 2026-12-12, so that a directory holds several: `raphael run` without a name runs the only `*.dro` in the current directory, and refuses none or several, naming them; a plain `./Drawfile` is no longer found. Any file can still be named (`raphael run x.txt`), and `INCLUDE` takes any path. The examples of the repository are renamed (`_test/showcase.dro`, `_test/card.dro`, ...). "Drawfile" stays the name of the language.
- **D-18** The font `LOAD` is `LOAD FONT [<name>] FROM <file>`, asked by the owner on 2026-12-12: the same shape as `NEW LAYER <name> FROM <file>`, the name before `FROM`, one word or quoted. `LOAD FROM <file> [AS <name>]` goes without an alias, in the same release as D-16.

- **D-8** (step 4, gone with D-16) As written in 0.3.0, `LOWER` and `RAISE` did the same thing (both swap the top two layers). They now take `steps` and are inverse rotations of the top `steps + 1` layers; with `steps: 1` both swap.
- **D-7** (OI-7) Order of work, approved: (1) value types, the compositor and the document; (2) the Drawfile parser, checker and runner with `ARG`, `FROM`, `DRAW` of today's shapes, `LAYER`, `MERGE`, `WRITE`; (3) the commands moved to `<action> <object>`; (4) the rest of §4, a group at a time. `v2.0.0` after (3); the groups of (4) in minor releases. Step 2 also has `LOAD`, and the ported transforms (`CROP rectangle`, `ROTATE`, `FLIP`, `SCALE image`).
- **D-22** Shell completions, asked by the owner on 2026-12-12: the generator of aldvs (`internal/command/completion` there), ported; the scripts follow the whole command path (`draw circle` and `mask circle` differ), where aldvs's fish script followed the last word.
- **D-21** Drawing (B-9), decided by the owner on 2026-12-12: on a blank `gg` context, composited over the layer (ADR-2). Until 3.0.0 raphael drew on `gg.NewContextForImage`, which loses about 2/255 of a half-transparent colour per step and, in `gg` v0.52.9, leaves anti-aliasing off (only `NewContext` turns it on): edges were jagged. Edges are now anti-aliased, so images of 3.0.0 change at the edges of shapes and strokes; the golden image was rewritten. A half-transparent colour drawn by `gg` is still rounded once, in its premultiplied 8 bits (at most about 1/255 at an alpha of one half, more at low alphas, where it hardly shows).
- **D-20** TIFF and WebP (B-2 to B-4), asked by the owner on 2026-12-12: TIFF read and written by `golang.org/x/image/tiff` (Deflate, no parameter), WebP read by `golang.org/x/image/webp` and written by `github.com/HugoSmits86/nativewebp` (MIT, pure Go, its only dependency `golang.org/x/image`), lossless only: no lossy WebP for now, so no cgo.
- **D-19** Syntax colouring, asked by the owner on 2026-12-12: a TextMate grammar in a VS Code extension of its own, with no code (§7.1); installed by hand for now (`editors/vscode/README.md`). A grammar cannot tell an unquoted layer name from a word such as `AS`, so names are coloured only when quoted.
- **D-15** `SET default (...)`, asked by the owner on 2026-12-11: defaults for `DRAW`, `MASK` and `CROP` only, applied when the Drawfile is checked (each line is then filled as if it gave them), so `--check` sees the values and a run does nothing new. No way to unset a default: a later `SET default` gives another value.
- **D-14** (changed by D-18) The font `LOAD` is `LOAD FROM <file> [AS <name>]`, asked by the owner on 2026-12-11: it starts with `FROM`, so it never reads as an image `LOAD`, and without `AS` the font answers to its own names. `LOAD "name" FROM` was never released, so it is dropped.
- **D-13** (OI-10) Fonts by family name, asked by the owner on 2026-12-11: font directories (`--font-dir`, `RAPHAEL_FONT_DIRS`, `fonts` next to the Drawfile) and, by choice, the system's (`--system-fonts`, `RAPHAEL_SYSTEM_FONTS`), as in §4.11; no new dependency (`golang.org/x/image/font/sfnt` reads the names).
- **D-12** Named fonts, asked by the owner on 2026-12-11: then `LOAD "name" FROM <file>` (D-14 changes it); the name is looked up before the built-in fonts and the paths. It answers part of OI-10 (fonts by name, without a system lookup).
- **D-11** The file is called `Drawfile` (owner, 2026-12-11): `raphael run` without a name reads `./Drawfile`; another Drawfile is named on the command line, by convention `name.Drawfile`. A `.raph` extension was tried and reverted before any release. Changed by D-17.
- **D-10** `--allow-parents N`, asked by the owner on 2026-12-11: a Drawfile may read and write up to N directories above its own (siblings included, as `../shared/x.png`), at most 8, never the root of the file system.
- **D-9** (OI-9) `INCLUDE <file>` (§4.10), decided by the owner on 2026-12-11: a literal path, expanded at the check, the rest of the rules unchanged.
