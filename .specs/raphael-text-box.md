# raphael: text centred in a box

- **Status:** Approved by the owner on 2026-12-18, with the decisions of section 4; implemented. Backlog item B-12.
- **Baseline:** `.specs/raphael-drawfile.md`.
- **Asked by:** the owner, on 2026-12-15, while laying out the covers of a book: "a centre command in raphael".

## 1. The problem

To centre a label in a rectangle the Drawfile author computes the centre of the rectangle by hand and gives it to `DRAW text` with `anchor: top` (horizontal) or `anchor: centre` (both). `anchor` already centres on a point, so no new command is needed for that. What is missing is the box: the rectangle is drawn with `point` and `size`, the text is placed with the arithmetic of those numbers, and the two drift apart when one is edited:

```
DRAW rectangle (point: 1447,2272; size: 1033,256; fill: #CA0900)
DRAW text (point: 1964,2314; anchor: top; ...)      # 1447 + 1033/2 = 1963.5, by hand
```

## 2. The change

`size` becomes a parameter of `DRAW text` and `MASK text` (and of `raphael draw text`). With `size`, `point` is the top-left corner of a box and `anchor` says where in the box the text goes: `centre` in the middle, `top` centred at the top edge, `bottom-right` in the corner, and so on. The same numbers then serve the rectangle and its text:

```
DRAW rectangle (point: 1447,2272; size: 1033,256; fill: #CA0900)
DRAW text (point: 1447,2272; size: 1033,256; anchor: centre; text: NUMBER 01; ...)
```

- Without `size`, nothing changes: `point` is the anchor point, as today.
- `size` takes lengths with percentages, as `DRAW rectangle` does (`value.Size`).
- The anchor point of the text is the point `anchors[anchor]` of the box: `x + fx*w`, `y + fy*h`. The text is then drawn as today, so the rest of the code is untouched.
- `size` with `width` (wrapping) is an error: the box width is the wrap width. Wrapping inside a box is not part of this change (section 4).
- Text wider than the box is not clipped or shrunk: it overflows equally on both sides for a centred anchor. Clipping is `MASK`'s job.

## 3. Not in this change

- Fitting the font size to the box.
- A box for `DRAW image` (the emblem centred in its box on the back cover). Same idea, same parameter; do it in a second step if wanted.
- Vertical centring by the height of the capitals rather than of the line box: see decision 1.

## 4. Decisions

1. **Vertical centre of a line:** gg's rule stands: `centre` centres the line box (ascent plus descent), so all-caps text sits a little high. Centring on the cap height needs the font's metrics and is not done; AC-3 allows for it.
2. **Name:** `size`, as in `DRAW rectangle` and `DRAW image`.
3. `size` with `width` is an error (the box width is the wrap width); wrapping inside a box is left for a later step.

## 5. Threat model

- No new file, font or memory access: the box only changes where the text is drawn. The text and canvas caps of `raphael-drawfile.md` section 9 stand.
- `size` is checked in `drawfile.Compile` like any size: negative or zero is an error with its line, before any step runs. A huge `size` allocates nothing, as the text is drawn at one point.
- Percentages resolve against the canvas, as today; a `size` of `NaN` or infinity does not parse.

## 6. Acceptance

- **AC-1** `size` absent: every existing test and example renders byte for byte as before.
- **AC-2** On a 200x100 canvas, `DRAW text (point: 20,10; size: 100,40; anchor: top-left)` and `(point: 20,10; anchor: top-left)` give the same pixels; with `anchor: top` the text is centred at x = 70; with `anchor: bottom-right`, its right edge is at x = 120 and its baseline-box bottom at y = 50 (±1 px).
- **AC-3** A text narrower than the box, `anchor: centre`: the left and right gaps between ink and box differ by at most 2 px, and the top and bottom gaps by at most the font's descent (decision 1).
- **AC-4** A text wider than the box overflows equally on both sides (±2 px) and the run succeeds.
- **AC-5** `size: 0,10`, `size: -5,10` and `size` with `width` fail in `Compile` with the line number.
- **AC-6** `raphael draw text --point=20,10 --size=100,40 --anchor=centre` gives the same image as the Drawfile.
- **AC-7** The manual's parameter reference lists `size` (`go test ./docs -update`) and the VS Code grammar test still passes.

## 7. Size

About half a day: one field in `Text`, one line in `write`, the check, tests, the manual.
