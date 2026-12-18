# raphael: faster blurs (analysis and proposal)

- **Status:** Approved by the owner on 2026-12-18, with the decisions of §10: SIMD from the start, a scalar path on every other platform.
- **Baseline:** `.specs/raphael_specification.md`; the blur limit and its cost are T-2 of `.specs/raphael-drawfile.md`.
- **Backlog:** B-11 (new); touches B-7 and B-8.
- **Sources:** `.specs/raphael-blur/bench/`, the Go and C programs that produced every number below, and `run.sh`, which runs them again.

## 1. The problem

Every blur goes through `blur.Gaussian` of `github.com/anthonynsimon/bild` v0.17.1:

| Operation | Where | Blur |
|---|---|---|
| `APPLY blur` | `pkg/ops/filter.go`, `Blur.Apply` | `blur.Gaussian(img, r)` |
| `APPLY unsharp` | `pkg/ops/filter.go`, through `effect.UnsharpMask` | `blur.Gaussian(img, 5×r)` (B-7) |
| `APPLY shadow` | `pkg/ops/filter.go`, `Shadow.Apply` | `blur.Gaussian(pre, r)` |
| mask `feather` | `pkg/ops/mask.go` | `blur.Gaussian(g, f)` |

T-2 measured a 250-pixel blur at about 0.63 s per megapixel on 16 cores, so about a minute at the canvas limit of 100 megapixels. (AGENTS.md says bild is used only for crop, rotate, flip and resize; it is also used for these four blurs and for the other filters of `filter.go`.)

## 2. Why it is slow

`blur.Gaussian(src, r)` builds a 1-D kernel of `ceil(2r+1)` taps with weights `exp(-x²/4r)`, so a Gaussian of σ = √(2r), and runs `convolution.Convolve` twice (horizontal, then vertical), rounding to `uint8` between the passes. Three things cost:

1. **The kernel is far too long for its σ.** At r = 250 it has 501 taps, but σ is only 22.4: beyond ±4σ (±90 taps) the weights are below 3×10⁻⁴ of the centre and add nothing visible. About 64% of the work is wasted. The kernel is cut only when 4σ < r, that is r > 32; small blurs are unchanged.
2. **The inner loop is generic.** float64 arithmetic, `k.At(kx, ky)` with bounds checks on every tap, a padded copy of the whole image before each pass.
3. **The vertical pass misses the cache.** For each output pixel it reads 501 pixels one row apart, a stride of the full row width each time.

None of this is a matter of instructions per tap; SIMD speeds up the multiply-adds, but it does not remove the wasted taps or the cache misses.

## 3. What was measured

On a 2-vCPU Intel Xeon at 2.30 GHz (AVX2, AVX-512, FMA), Go 1.24.7, gcc 13.3, with a premultiplied test image (an opaque disc of noise on transparency, the case of a shape on its layer). "Diff" is the largest and the mean difference of a channel from bild's output, out of 255.

The candidates:

- **bild**: `blur.Gaussian` as raphael calls it today.
- **Go restructured** (`bench/fast/fast.go`, `Gaussian`): the same kernel and edge handling, float32, flat slices, each pass reads one row into a float32 buffer, convolves it and writes the result transposed, so the second pass is again horizontal and cache-friendly. With and without the kernel cut at 4σ.
- **Go 3×box** (`Box3`): three running-sum box blurs that approximate the same σ; the cost does not depend on the radius.
- **C scalar** (`bench/c/blur.c`, compiled with auto-vectorisation off) and **C AVX2** (explicit AVX2/FMA intrinsics, eight output pixels per iteration, two RGBA pixels per 256-bit register): the restructured algorithm in C, to separate what SIMD gives from what the restructuring gives.

**2000×2000, radius 250** (the worst case per pixel):

| Candidate | Time | vs bild | Max diff | Mean diff |
|---|---|---|---|---|
| bild | 10.649 s | 1× | – | – |
| Go restructured, same kernel | 2.681 s | 4.0× | 2 | 0.078 |
| Go restructured, 4σ kernel | 1.042 s | 10.2× | 2 | 0.096 |
| C scalar, same kernel | 2.139 s | 5.0× | 2 | 0.079 |
| C scalar, 4σ kernel | 0.765 s | 13.9× | 2 | 0.094 |
| C AVX2, same kernel | 0.306 s | 34.8× | 2 | 0.079 |
| **C AVX2, 4σ kernel** | **0.107 s** | **99.5×** | 2 | 0.094 |
| **Go 3×box** | **0.150 s** | **71.0×** | 5 | 0.439 |

**1000×1000, radius 250:**

| Candidate | Time | vs bild | Max diff |
|---|---|---|---|
| bild | 2.857 s | 1× | – |
| Go restructured, same kernel | 0.659 s | 4.3× | 2 |
| Go restructured, 4σ kernel | 0.249 s | 11.5× | 2 |
| C scalar, 4σ kernel | 0.195 s | 14.7× | 2 |
| C AVX2, 4σ kernel | 0.026 s | 110× | 2 |
| Go 3×box | 0.025 s | 112× | 5 |

**1000×1000, radius 10** (σ ≈ 4.5, 21 taps, nothing to cut):

| Candidate | Time | vs bild | Max diff |
|---|---|---|---|
| bild | 0.132 s | 1× | – |
| Go restructured | 0.038 s | 3.5× | 2 |
| C scalar | 0.017 s | 7.8× | 2 |
| C AVX2 | 0.006 s | 22× | 2 |
| Go 3×box | 0.028 s | 4.7× | 7 |

What the numbers say:

- **The restructuring and the cut kernel give 10× in plain Go**, with output within 2/255 of today's (invisible, but the golden images change).
- **The restructured Go is close to scalar C** (1.04 s against 0.77 s); the compiler is not the bottleneck.
- **SIMD gives a further 7–8×** over good scalar code on the same algorithm (0.765 s → 0.107 s), so about 100× over bild in all.
- **Three box blurs reach the same speed as SIMD in plain Go** for large radii and their cost stays flat as the radius grows (it would also settle B-7), but they only approximate a Gaussian: up to 5/255 at r = 250 and 7/255 at r = 10, a visible change of the soft edge.
- The mean difference of about 0.07–0.3 comes from rounding: bild truncates to `uint8` between and after the passes, so float32 sums just under an integer land one lower. Truncation also darkens every blur by half a level on average; rounding would fix that, at the price of more golden images changing.

**Caveats.** The Go programs were built against a copy of bild v0.17.1 with the `go` directive lowered to 1.24, because the workspace could not download Go 1.27 or modules from `proxy.golang.org`; `bench/main.go` imports bild as a module, as it will be built with raphael's toolchain. Two cores only: both bild and the candidates use every core, so the ratios should hold on 16 cores, but T-2 must be measured again on the reference machine.

## 4. Where SIMD can come from in Go

| Route | For | Against |
|---|---|---|
| `simd/archsimd`, experimental since Go 1.26 (`GOEXPERIMENT=simd`, amd64) | Go code, no assembly; go.mod is already on Go 1.27 | Experimental: its API may change between Go releases; amd64 only; every build of the SIMD path needs the experiment flag; not measured here (the workspace had only Go 1.24) |
| Go assembly (hand-written, or generated with avo) | Stable, works with `CGO_ENABLED=0`; the kernel is one small loop | Assembly to review and keep, one file per architecture (amd64; arm64 NEON separately); a scalar fallback for the rest |
| cgo (the C of `bench/c/blur.c`) | Already written and measured | `.goreleaser.yaml` builds with `CGO_ENABLED=0` for every platform: cgo would break the cross-compiled releases. Ruled out. |

## 5. In raphael or in a fork of bild?

**In raphael (proposed).** A small package of our own, used by the four operations of §1:

- The kernel is 150 lines (`bench/fast/fast.go`), not a library; raphael already keeps its own compositor for the same reason (`pkg/document/blend.go`).
- raphael controls the output: rounding, edge handling (B-8), and the golden images change once, when raphael decides.
- `effect.UnsharpMask` is a blur plus one per-pixel formula; it moves with the blur, and B-7 is settled in the same place.
- No fork to rebase on every bild release, and bild stays for crop, rotate, flip, resize and the other filters.

**A fork of bild.** Rejected as the main route: the fix belongs to `blur.Gaussian`, but a fork means a `replace` in go.mod, a second repository to keep in step with upstream and with dependabot, and SIMD code in a general library that has to work for every caller and colour model, not only premultiplied RGBA.

**Upstream.** The 4σ cut and the restructured loop are worth offering to bild as a pull request (they help every user of bild, in pure Go), but they change bild's output for everyone, so acceptance is uncertain. raphael does not wait for it.

## 6. Proposal

### 6.1 Phase 1: a fast Gaussian in pure Go

- A package `pkg/blur` (or internal to `pkg/ops`: owner's choice, Q-1) with `Gaussian(src *image.RGBA, radius float64) *image.RGBA` for premultiplied RGBA, and `Unsharp(src *image.RGBA, radius, amount float64) *image.RGBA` with bild's formula.
- The algorithm of `bench/fast/fast.go`, `Gaussian` with `trunc`: bild's kernel (σ = √(2r)) cut at ±ceil(4σ) and renormalised, float32, one row buffer per worker, transposed writes so both passes run along rows.
- Workers: `GOMAXPROCS` goroutines over rows, as bild's `parallel.Line`.
- Memory: one `uint8` intermediate image and one row buffer of `(w + taps) × 16` bytes per worker; less than bild, which pads a copy of the image for each pass.
- `Blur`, `Shadow`, `MaskCircle`/feather and `Unsharp` call it; `blur` and `effect` leave the imports of `pkg/ops`.
- The parameters, their meaning (σ = √(2 × radius)), the limit of 250 and the Drawfile do not change.

### 6.2 Phase 2: a SIMD path

- The inner loop (one row, all taps) in SIMD on amd64 with AVX2 and FMA, detected at run time (`golang.org/x/sys/cpu`, already an indirect dependency); the phase-1 loop everywhere else (arm64, CPUs without AVX2) and as the reference in tests.
- The route (`simd/archsimd` or assembly) is Q-2. With `simd/archsimd`, the SIMD file carries `//go:build goexperiment.simd && amd64`, the default build stays scalar, and the release builds of amd64 set `GOEXPERIMENT=simd` in `.goreleaser.yaml`.

### 6.3 Optional: a box-blur mode

- Three box blurs (`bench/fast/fast.go`, `Box3`), as an opt-in for very large radii or as the engine of `unsharp` (Q-3). Not the default: it changes how a blur looks.

### 6.4 Expected cost

About 1 day for phase 1 with its tests and the golden images, 1–2 days for phase 2 by `simd/archsimd`, 2–3 by assembly, and half a day to measure T-2 again and update the manual.

## 7. Acceptance criteria

- **AC-1** On the test image of `bench/main.go`, `blur.Gaussian` of raphael differs from bild v0.17.1 by at most 3/255 per channel (Q-4: rounding), for radii 0.4, 1, 7.3, 8, 10, 32, 33, 40.6, 100 and 250, on canvases of 1×1, 1×N, N×1, odd and even sizes. `blur.GaussianGray` gives the same values as `Gaussian` on a grey image.
- **AC-2** A layer of one colour, fully opaque, stays that colour after any blur (no darkening at the centre); a fully transparent layer stays transparent.
- **AC-3** The SIMD path and the scalar path give outputs that differ by at most 1/255 per channel (FMA rounds once where the scalar loop rounds twice); a fuzz test (`FuzzGaussian`) compares them on random sizes, radii and pixels.
- **AC-4** `BenchmarkLimits` (pkg/ops), blur/4MP/r250: at least 8× faster than bild with the scalar path, at least 30× with the SIMD path, on the same machine. (The prototype of §10 measured 11–13× and 38–48× on 16 cores; the 100× of C came with SIMD for the conversions too, which can follow.)
- **AC-5** `GOOS=windows`, `GOOS=darwin` and `GOARCH=arm64` builds pass with `CGO_ENABLED=0`, with and without the SIMD build flag.
- **AC-6** The golden images of `pkg/drawfile` are regenerated once, in the commit that changes the blur, and reviewed by eye.
- **AC-7** T-2 of `raphael-drawfile.md` states the new cost per megapixel, measured again; AGENTS.md no longer says that bild is used only for crop, rotate, flip and resize, if that changes.

## 8. Threat model

| Threat | Effect | Mitigation |
|---|---|---|
| A Drawfile asks for the largest blur on the largest canvas (T-2) | CPU and memory | The limits do not change (radius ≤ 250, 100 megapixels); the work per pixel drops, and the memory per pixel too (§6.1). The cap of `unsharp` (B-7) stays to be fixed, by the limit or by counting `5 × radius`. |
| An out-of-bounds read in the SIMD loop, which has no Go bounds checks | A crash, or reading memory beyond the row | The row buffer is padded to a whole number of SIMD loads beyond the last tap; the loop bounds are checked once, in Go, before the SIMD call; AC-3's fuzz test covers widths and kernel lengths that end on every alignment. Assembly, if chosen, is reviewed with `go vet`'s asmdecl. |
| An experimental API (`simd/archsimd`) changes in a Go release | The SIMD build breaks | The scalar path is always built and tested; the SIMD file is behind a build tag; CI builds both. |
| A CPU without AVX2 runs the amd64 binary | Illegal instruction | Run-time detection picks the scalar path; tested with the SIMD path forced off. |
| NaN or Inf from a degenerate kernel (radius just above 0) | Wrong pixels | The kernel is built in float64 and checked: a radius ≤ 0 returns a copy, as today; every weight is positive, so the sum is never 0. |

## 9. Open questions

- **Q-1** `pkg/blur` (reusable, public) or a file in `pkg/ops`?
- **Q-2** `simd/archsimd` (Go code, experimental) or assembly (stable, more to review)? Or stop at phase 1?
- **Q-3** A box-blur mode: none, an opt-in parameter (`quality: fast`), or the engine of `unsharp` only?
- **Q-4** Keep bild's truncation, so that the output stays within 2/255 of today's, or round, which removes the half-level darkening (B-8 may be partly this) and changes more golden images?
- **Q-5** Offer the 4σ cut and the restructured loop to bild upstream?

## 10. Decisions (2026-12-18)

- **Q-1:** `pkg/blur`, public: `Gaussian(*image.RGBA, radius)`, `GaussianGray(*image.Gray, radius)` (the feather of a mask, one channel: a quarter of the work), `Unsharp(*image.RGBA, radius, amount)`.
- **Q-2:** SIMD from the start, through `simd/archsimd`. Go 1.27 still needs `GOEXPERIMENT=simd` for it, so:
  - the SIMD files carry `//go:build goexperiment.simd`, one for amd64 (AVX2 and FMA, detected at run time: `goamd64` v1 and v2 binaries run on CPUs without them) and one for arm64 (NEON, always present);
  - every other build, and a build without the experiment, uses the scalar loop, which is also the reference of the tests (AC-3);
  - the release builds set `GOEXPERIMENT=simd`; CI runs the tests of `pkg/blur` with the experiment on an amd64 and an arm64 runner, and without it everywhere.
  - One kernel serves both layouts: a row is a flat slice of float32 with a stride of 4 (RGBA) or 1 (grey), and `out[i] = Σ k[t]·buf[i + t·stride]` is vectorised over consecutive `i`, eight (amd64) or four (arm64) at a time.
  - Measured with the prototype on a 16-core Xeon (AVX-512 machine, AVX2 path), 2000×2000, r = 250: bild 2.5 s, scalar 0.20 s, SIMD 0.056–0.069 s.
- **Q-3:** no box-blur mode. It breaks down at small radii: 29/255 at r = 7.3 and 141/255 at r = 0.4.
- **Q-4:** round to the nearest level, not truncate: a layer of one colour keeps its colour (AC-2), and the half-level darkening goes.
- **Q-5:** later, once raphael's version has settled.
- **The limit (owner, 2026-12-18):** the radius of `blur`, `shadow` and a `feather` goes from 250 to 1000; `unsharp` keeps 250 (its blur is `5 × radius`, B-7). With the 4σ cut the taps grow as √radius, so a radius of 1000 (359 taps) costs about twice one of 250 (179 taps). Why: the memos cover of the owner's test set blurs three times at 250 for a sigma of 39; one blur of 750 gives the same picture (within 1/255) in less time (the whole run: 1.41 s → 1.08 s with SIMD; 18 s with bild).
- **Not changed here:** the edge handling (B-8).

### Measured (2026-12-18, 16-core Xeon, Go 1.27.5)

| `BenchmarkLimits` | bild | scalar | SIMD (AVX2) |
|---|---|---|---|
| blur/4MP/r250 | 2.69 s | 0.190 s (14.2×) | 0.089 s (30.2×) |
| feather/4MP/r250 | 2.75 s | 0.097 s (28×) | 0.076 s (36×) |
| shadow/4MP/r250 | 2.82 s | 0.251 s (11×) | 0.155 s (18×) |
| blur/4MP/r10 | 0.168 s | 0.074 s | 0.062 s |

The blur alone (`BenchmarkGaussian`, 2000×2000, r = 250) is 0.157 s scalar and 0.053 s SIMD; the rest of `BenchmarkLimits` is the conversion of the layer to and from premultiplied RGBA. Memory per megapixel: 16.6 MB for `blur`, against 26 MB with bild. At the new limit, 16MP/r1000: blur 0.49 s, feather 0.30 s, shadow 0.77 s with SIMD; 1.18, 0.49 and 1.46 s scalar. The scalar loop runs four taps at a time; the AVX2 loop keeps 64 outputs in eight registers. The card's golden image changed by at most 2/255 on 3% of its pixels (the shadow), checked by eye (AC-6).
