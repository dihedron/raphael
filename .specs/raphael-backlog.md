# raphael - backlog

- **Status:** Started on 2026-12-12, asked by the owner: the work not yet done, from the open issues of the specifications and what was found while building. An item is numbered `B-n` once and keeps its number; a done item says where it was done and stays, so the numbers in README.md's Status section still lead somewhere.
- **How to use it:** a new item goes at the end; an item that is taken up gets its design in a specification (`.specs/`), which names it, before code (AGENTS.md rule 2). README.md's known limits name their item.

## Open

- **B-1 Release v3.0.0.** Named layers (spec 1.0.0), `*.dro` and `LOAD FONT` (1.1.0) and the VS Code grammar (1.2.0) are on `main` but not released. Before tagging: README.md's Status section (rule 17: "New in 3.0.0", "Before upgrading" for the Drawfiles of 2.x, the known limits with their numbers) and the manual's PDF (rule 12).
- **B-5 A language server.** `raphael lsp`, over the standard streams: the checker's errors as diagnostics while typing, completion of keywords, objects, parameters, layer and `ARG` names, hover with the parameter's description, go to the `ARG` or the `INCLUDE`d file; semantic tokens would also colour unquoted layer names and `ARG` defaults, which the grammar cannot (D-19). Its own JSON-RPC or a protocol library (a new dependency)? About 5 days for the diagnostics and completion, 10 with the rest. Was OI-11.
- **B-6 A published VS Code extension.** `editors/vscode` with a client for B-5 (about 100 lines of TypeScript), on the VS Code Marketplace and Open VSX: does it find `raphael` on the `PATH` or bundle it for each platform? Was OI-12.
- **B-7 The radius of `unsharp` escapes the blur limit.** `unsharp` blurs with a Gaussian of `5 × radius` (sigma √(10 × radius)), so the limit of 250 on its radius allows the cost of a 1250 blur, five times what T-2 of `raphael-drawfile.md` measured. Cap the radius of `unsharp` at 50, or count `5 × radius` against the limit.
- **B-8 Blurs fade near the edge.** Blurs, feathers and shadows lose about 2/255 near the edge of the canvas (the edge is read as transparent). Known limit of 2.2.0.
- **B-9 Half-transparent colours drift.** `draw canvas --fill "#3366FF80"` writes `#3165FF80`, and a `draw circle` on that image, away from the circle, gives `#2F63FF80`: each step that draws on a half-transparent pixel loses about 2/255 of its colour (premultiplied alpha rounded, probably in `gg`'s context). Found on 2026-12-12 while checking TIFF and WebP, which are lossless (the same pixel as PNG).

## Done

- **B-2, B-3, B-4** TIFF and WebP, read and written, WebP written lossless only (`raphael-drawfile.md` 1.3.0, D-20). Lossy WebP is not written.
