# raphael: the "must fix" and "should fix" findings of the first audit

- **Status:** Approved by the owner on 2026-12-11 (the audit's findings 1 to 12).
- **Baseline:** `.specs/raphael_specification.md`.

## 1. Colours (findings 1, 2)

The draw commands passed channels of 0 to 255 to `gg`, which wants 0 to 1, so any non-zero channel became full and alpha was always opaque. The short forms (`#RGB`, `#RGBA`) did not double their digits.

- `base.Colour` is a `gg.RGBA` (0 to 1); `UnmarshalFlag` uses `gg.ParseHex` and keeps the rule that the value starts with `#`. The 125-line parser goes.
- Every draw command passes the channels to `gg` as they are.
- **AC-1** `#808080` parses to 128/255 for R, G and B and 1 for A; `#F80` equals `#FF8800`; `#F808` equals `#FF880088`; `FF0000`, `#GG0000`, `#12345` and the empty string are errors.
- **AC-2** `draw canvas --size=4,4 --colour=#336699` gives pixels `#336699FF`; `--colour=#FF000080` gives red at alpha 128 (±1).
- **AC-3** `draw rectangle --colour=#00FF00 --fill` on a white canvas gives green pixels inside the rectangle.

## 2. Vulnerable decoders (finding 3)

- `golang.org/x/image` at v0.45.0 or later; `govulncheck ./...` reports no vulnerability reached by the code.

## 3. Windows names and `off` (findings 4, 5)

- The prefix of the environment variables (FR-6) is computed once: `filepath.Base`, `.exe` trimmed, upper case, `-` as `_`.
- `LOG_LEVEL=off` installs the silent logger, as an unset variable does.
- A profile file that cannot be created disables that profile; profiling never starts with a nil file.
- **AC-4** `envPrefix` gives `RAPHAEL` for `/usr/bin/raphael`, `raphael.exe`, `C:\bin\raphael.exe` (on Windows) and `RAPH_AEL` for `raph-ael`.

## 4. Output and errors (findings 9, 10)

- `WriteOutput` closes the file and returns the close error when the encode succeeded.
- `draw image` returns the decode error of the overlay; no command calls `os.Exit`.
- `main` runs `cleanup` (the profiles) before it exits with an error.
- **AC-5** Writing to `/dev/full` fails with a non-zero exit status.

## 5. Flags (findings 8, 12)

- Required: `transform crop --rectangle`, `draw text --text` and `--font`, `draw image --image`. The crop default `0,0,0,0` goes.
- `--dpi` goes: no code reads it.
- **AC-6** Each command above, run without its flag, fails with go-flags' "the required flag ... was not specified".

## 6. Dead code and recipes (findings 7, 11)

- `pipeline/` is deleted (nothing imports it).
- `draw elliptical-arc` is enabled: the code is complete; the `TODO` was the only thing that hid it.
- `_test/test.mk` uses `--resize-bounds`.
- **AC-7** Every target of `_test/test.mk` runs without an error.

## 7. Tests (finding 6)

- Table tests for `Colour`, `Size`, `Point` and `Rectangle` flags, `envPrefix`, and the draw tests of AC-2 and AC-3; they run in `go test ./...`.

## 8. Found while fixing

- **F-1 Option values after a space were dropped.** Every option was tagged `optional:"true"`, which in go-flags makes the option's *value* optional: `--output a.png` wrote to standard output and left `a.png` as a stray argument; only `--output=a.png` worked. The tag goes: go-flags options are optional by default. **AC-8** `draw canvas --size 4,4 --output a.png` and `-s 4,4 -o b.png` write the files.
- **F-2 `info sample` printed premultiplied channels.** A red pixel at alpha 128 was `#80000080`; it is `#FF000080`, the form `--colour` takes.
- **F-3 Fill and stroke errors were ignored** in `rectangle`, `circle`, `ellipse` and the arcs; they are returned.
- **F-4 `--help` exited with status 1**; it exits with 0.
