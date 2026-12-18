// Package fast holds candidate replacements for bild's blur.Gaussian.
package fast

import (
	"image"
	"math"
	"runtime"
	"sync"
)

// Kernel builds bild's kernel: length ceil(2r+1), weights exp(-x²/4r), x from -r.
// With trunc, the tails beyond ±ceil(4σ) (σ = √(2r)) are dropped and the rest renormalised.
func Kernel(radius float64, trunc bool) []float32 {
	n := int(math.Ceil(2*radius + 1))
	k := make([]float64, n)
	for i, x := 0, -radius; i < n; i, x = i+1, x+1 {
		k[i] = math.Exp(-(x * x / 4 / radius))
	}
	if trunc {
		c := n / 2
		half := int(math.Ceil(4 * math.Sqrt(2*radius)))
		if half < c {
			k = k[c-half : c+half+1]
		}
	}
	var sum float64
	for _, v := range k {
		sum += v
	}
	out := make([]float32, len(k))
	for i, v := range k {
		out[i] = float32(v / sum)
	}
	return out
}

func parallel(n int, fn func(lo, hi int)) {
	w := runtime.GOMAXPROCS(0)
	if w > n {
		w = n
	}
	var wg sync.WaitGroup
	chunk := (n + w - 1) / w
	for lo := 0; lo < n; lo += chunk {
		hi := min(lo+chunk, n)
		wg.Add(1)
		go func() { defer wg.Done(); fn(lo, hi) }()
	}
	wg.Wait()
}

func clamp8(v float32) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v) // truncates, as bild does
}

// pass convolves each row of a w×h RGBA buffer with k (edge-extend) and
// writes the result transposed (h×w), so two passes do H then V.
func pass(src []uint8, w, h int, k []float32, dst []uint8) {
	L := len(k)
	R := L / 2
	parallel(h, func(lo, hi int) {
		buf := make([]float32, (w+L)*4)
		for y := lo; y < hi; y++ {
			row := src[y*w*4 : (y+1)*w*4]
			for i := 0; i < w+L-1; i++ {
				sx := min(max(i-R, 0), w-1)
				p := row[sx*4 : sx*4+4]
				b := buf[i*4 : i*4+4]
				b[0], b[1], b[2], b[3] = float32(p[0]), float32(p[1]), float32(p[2]), float32(p[3])
			}
			for x := 0; x < w; x++ {
				var r, g, bl, a float32
				p := buf[x*4 : (x+L)*4]
				for t, kv := range k {
					q := p[t*4 : t*4+4 : t*4+4]
					r += q[0] * kv
					g += q[1] * kv
					bl += q[2] * kv
					a += q[3] * kv
				}
				o := dst[(x*h+y)*4 : (x*h+y)*4+4]
				o[0], o[1], o[2], o[3] = clamp8(r), clamp8(g), clamp8(bl), clamp8(a)
			}
		}
	})
}

// Gaussian is bild's algorithm, restructured: float32, flat slices, a
// cache-friendly vertical pass (via transposition). trunc drops the tails.
func Gaussian(src *image.RGBA, radius float64, trunc bool) *image.RGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	k := Kernel(radius, trunc)
	tmp := make([]uint8, w*h*4)
	pass(src.Pix, w, h, k, tmp)
	out := image.NewRGBA(src.Rect)
	pass(tmp, h, w, k, out.Pix)
	return out
}

// boxSizes returns 3 box widths whose cascade approximates a Gaussian of sigma
// (W. M. Wells / Kutskir).
func boxSizes(sigma float64) [3]int {
	n := 3.0
	wIdeal := math.Sqrt(12*sigma*sigma/n + 1)
	wl := int(math.Floor(wIdeal))
	if wl%2 == 0 {
		wl--
	}
	wu := wl + 2
	mIdeal := (12*sigma*sigma - n*float64(wl*wl) - 4*n*float64(wl) - 3*n) / (-4*float64(wl) - 4)
	m := int(math.Round(mIdeal))
	var s [3]int
	for i := range s {
		if i < m {
			s[i] = wl
		} else {
			s[i] = wu
		}
	}
	return s
}

// boxPass runs a running-sum box blur of half-width r on each row, edge
// extend, and writes the result transposed.
func boxPass(src []uint8, w, h, r int, dst []uint8) {
	div := uint32(2*r + 1)
	half := div / 2
	parallel(h, func(lo, hi int) {
		for y := lo; y < hi; y++ {
			row := src[y*w*4 : (y+1)*w*4]
			at := func(x int) []uint8 { x = min(max(x, 0), w-1); return row[x*4 : x*4+4] }
			var s [4]uint32
			for x := -r; x <= r; x++ {
				p := at(x)
				s[0] += uint32(p[0])
				s[1] += uint32(p[1])
				s[2] += uint32(p[2])
				s[3] += uint32(p[3])
			}
			for x := 0; x < w; x++ {
				o := dst[(x*h+y)*4 : (x*h+y)*4+4]
				o[0] = uint8((s[0] + half) / div)
				o[1] = uint8((s[1] + half) / div)
				o[2] = uint8((s[2] + half) / div)
				o[3] = uint8((s[3] + half) / div)
				in, out := at(x+r+1), at(x-r)
				for c := 0; c < 4; c++ {
					s[c] += uint32(in[c]) - uint32(out[c])
				}
			}
		}
	})
}

// Box3 approximates the same Gaussian (σ = √(2r)) with three box blurs:
// cost independent of the radius.
func Box3(src *image.RGBA, radius float64) *image.RGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	sizes := boxSizes(math.Sqrt(2 * radius))
	a := make([]uint8, w*h*4)
	copy(a, src.Pix)
	b := make([]uint8, w*h*4)
	// each boxPass transposes; do H,V for each of 3 boxes (6 passes, even => upright)
	for _, s := range sizes {
		boxPass(a, w, h, (s-1)/2, b)
		boxPass(b, h, w, (s-1)/2, a)
	}
	out := image.NewRGBA(src.Rect)
	copy(out.Pix, a)
	return out
}
