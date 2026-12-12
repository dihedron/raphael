# Specification: `raphael`, a command-line image editor

- **Document version:** `0.2.0`
- **Status:** Draft, written on 2026-12-11 from the code as it is (the baseline for later work). The fixes of the first audit are in `.specs/raphael-fixes.md`.
- **Module:** `github.com/dihedron/raphael` (was `github.com/dihedron/overlay`)
- **Target stack:** Go 1.27.5+, no cgo, `github.com/jessevdk/go-flags`, `log/slog`, `github.com/gogpu/gg` (drawing), `github.com/anthonynsimon/bild` (transforms), `golang.org/x/image` (BMP, TIFF, WebP), `github.com/HugoSmits86/nativewebp` (WebP written)

## 0. Document conventions

**MUST**, **SHOULD** and **MAY** are used as in RFC 2119 / RFC 8174.

| Prefix | Meaning |
| :--- | :--- |
| `FR-nn` | Functional requirement |
| `T-nn` | Threat |
| `AC-nn` | Acceptance scenario |
| `OI-nn` | Open issue |

## 1. What it is

`raphael` reads one image, changes it, and writes one image. Commands chain in a shell pipe: each one reads a file or standard input and writes a file or standard output.

```bash
raphael draw canvas --size=400,300 --colour=#336699 \
  | raphael draw text --font=Roboto.ttf --text=Hello --point=20,40 \
  | raphael transform rotate --angle=10 --output=card.png
```

## 2. Commands

Since `v2.0.0` the command line is `raphael <action> <object>`, and `raphael run` runs a Drawfile: see `.specs/raphael-drawfile.md` (§6, §7), which replaces the command list of this section.

| Action | Objects |
| :--- | :--- |
| `draw` | `canvas`, `rectangle`, `circle`, `ellipse`, `arc`, `text`, `image` |
| `crop` | `rectangle` |
| `rotate`, `flip`, `scale` | `image` |
| `show` | `size`, `pixel` |
| `run`, `version` | |

- **FR-1** Input: `--input`, a file or `-` (standard input, the default). Formats: PNG, JPEG, GIF, BMP, TIFF and WebP (the decoders linked in).
- **FR-2** Output: `--output`, a file or `-` (standard output, the default). For a file, the extension picks the format (`.png`, `.jpg`, `.jpeg`, `.gif`, `.bmp`, `.tif`, `.tiff`, `.webp`; WebP lossless); for standard output, `--format` does (PNG by default).
- **FR-3** Colours (in `--fill`, `--stroke` and gradients) take `#RGB`, `#RGBA`, `#RRGGBB` or `#RRGGBBAA`. A short form doubles each digit (`#F80` is `#FF8800`). The alpha channel is honoured: `#FF000080` is red at half opacity.
- **FR-4** A flag without which a command cannot work is required, and go-flags reports it by name.
- **FR-5** Exit status 0 on success; non-zero, with the error on standard error, on any failure, including a failure to write or close the output file.
- **FR-6** Logging: `<BINARY>_LOG_LEVEL` (`debug`, `info`, `warn`, `error`, `off`; unset means off) and `<BINARY>_LOG_STREAM` (`stderr`, `stdout`, `file`). `<BINARY>` is the program name without directory and `.exe`, in upper case, with `-` as `_`: `RAPHAEL_LOG_LEVEL` on every platform. `<BINARY>_CPU_PROFILE` and `<BINARY>_MEM_PROFILE` name profile files.

## 3. Threat model

`raphael` runs as the user who starts it, on one machine, with no network. It is often fed images from elsewhere (downloads, uploads in a script).

| Threat | What can happen | Answer |
| :--- | :--- | :--- |
| **T-1** A crafted input or overlay image | The decoder allocates without bound or crashes (seven such advisories reached `golang.org/x/image` v0.39.0). | Keep `golang.org/x/image` and the standard library current; `govulncheck` before each commit (`AGENTS.md`, rule 7). |
| **T-2** A huge image, or `canvas --size=100000,100000` | A large allocation, then the process is killed. | Accepted: a local tool, the user's own memory. See OI-1. |
| **T-3** A crafted font file | The font parser crashes. | Same as T-1, for `gg/text`. |
| **T-4** The output path | `raphael` overwrites the file it is told to write. | Accepted: the user names the file. |

## 4. Open issues

- **OI-1** Should there be a limit on the pixels of an input or a canvas (for example 100 megapixels), checked with `image.DecodeConfig` before decoding? Not needed for one local user; needed if `raphael` ever runs behind a service. Answered by T-2 of `raphael-drawfile.md` (`--max-pixels`).
