# raphael - backlog

- **Status:** Started on 2026-12-12, asked by the owner: the work not yet done, from the open issues of the specifications and what was found while building. An item is numbered `B-n` once and keeps its number; a done item says where it was done and stays, so the numbers in README.md's Status section still lead somewhere.
- **How to use it:** a new item goes at the end; an item that is taken up gets its design in a specification (`.specs/`), which names it, before code (AGENTS.md rule 2). README.md's known limits name their item.

## Open

- **B-5 A language server.** `raphael lsp`, over the standard streams: the checker's errors as diagnostics while typing, completion of keywords, objects, parameters, layer and `ARG` names, hover with the parameter's description, go to the `ARG` or the `INCLUDE`d file; semantic tokens would also colour unquoted layer names and `ARG` defaults, which the grammar cannot (D-19). Its own JSON-RPC or a protocol library (a new dependency)? About 5 days for the diagnostics and completion, 10 with the rest. Was OI-11.
- **B-6 A published VS Code extension.** `editors/vscode` with a client for B-5 (about 100 lines of TypeScript), on the VS Code Marketplace and Open VSX: does it find `raphael` on the `PATH` or bundle it for each platform? Was OI-12.
- **B-7 The radius of `unsharp` escapes the blur limit.** `unsharp` blurs with a Gaussian of `5 × radius` (sigma √(10 × radius)), so the limit of 250 on its radius allows the cost of a 1250 blur, five times what T-2 of `raphael-drawfile.md` measured. Cap the radius of `unsharp` at 50, or count `5 × radius` against the limit.
- **B-8 Blurs fade near the edge.** Blurs, feathers and shadows lose about 2/255 near the edge of the canvas (the edge is read as transparent). Known limit of 2.2.0.
- **B-13 REQUIRE in Drawfiles.** `REQUIRE <semantic version range>` makes a Drawfile fail closed on a raphael that cannot run it, before any other instruction is checked. Design in `raphael-require-and-update-check.md` (draft). About 1 day.
- **B-14 Update check.** `raphael version -u` (`--check-for-updates`), off by default, asks GitHub for the latest release and adds `(3.4.7 available)` to the line, or `Latest Version` in verbose mode. Same specification. About half a day.

## Done

- **B-12** Text centred in a box, on 2026-12-18: `size` on `DRAW text`, `MASK text` and `CROP text` (`raphael-text-box.md`). Wrapping inside a box and centring on the cap height are not done.
- 2026-12-18 B-11, blurs are slow: `pkg/blur`, bild's Gaussian cut at 4σ with both passes along rows and a SIMD loop (AVX2 on amd64, NEON on arm64, release builds): blur/4MP/r250 from 2.69 s to 0.19 s (scalar) and 0.09 s (SIMD) (`.specs/raphael-blur.md`).

- **B-2, B-3, B-4** TIFF and WebP, read and written, WebP written lossless only (`raphael-drawfile.md` 1.3.0, D-20). Lossy WebP is not written.
- **B-1** Release v3.0.0, on 2026-12-12: named layers, `*.dro`, `LOAD FONT`, the VS Code grammar, TIFF and WebP.
- **B-9** Half-transparent colours no longer drift, and edges are anti-aliased (`raphael-drawfile.md` 1.4.0, D-21).
- **B-10** Release v3.1.0, on 2026-12-12: B-9 (drawing keeps half-transparent pixels, anti-aliased edges) and shell completions (`raphael-drawfile.md` 1.5.0, D-22).
