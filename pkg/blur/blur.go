// Package blur is raphael's Gaussian blur, for premultiplied RGBA and for
// grey: bild's kernel (σ = √(2×radius)) cut at 4σ, in float32, with both
// passes along rows and a SIMD inner loop where the platform has one
// (.specs/raphael-blur.md).
package blur

import (
	"image"
	"math"
	"runtime"
	"sync"
)

// Gaussian blurs src with bild's Gaussian of radius (σ = √(2×radius)),
// extending the edge pixels. A radius of zero or less returns a copy.
func Gaussian(src *image.RGBA, radius float64) *image.RGBA {
	out := image.NewRGBA(src.Rect)
	gaussian(src.Pix, src.Stride, src.Rect.Dx(), src.Rect.Dy(), 4, radius, out.Pix)
	return out
}

// GaussianGray is Gaussian on one channel: a quarter of the work.
func GaussianGray(src *image.Gray, radius float64) *image.Gray {
	out := image.NewGray(src.Rect)
	gaussian(src.Pix, src.Stride, src.Rect.Dx(), src.Rect.Dy(), 1, radius, out.Pix)
	return out
}

// Unsharp sharpens src as bild's effect.UnsharpMask: each channel moves away
// from a Gaussian of 5×radius by amount (clamped to 0..10).
func Unsharp(src *image.RGBA, radius, amount float64) *image.RGBA {
	amount = min(max(amount, 0), 10)
	blurred := Gaussian(src, 5*radius)
	out := image.NewRGBA(src.Rect)
	w, h := src.Rect.Dx(), src.Rect.Dy()
	for y := range h {
		s := src.Pix[y*src.Stride : y*src.Stride+w*4]
		b := blurred.Pix[y*blurred.Stride : y*blurred.Stride+w*4]
		o := out.Pix[y*out.Stride : y*out.Stride+w*4]
		for i, v := range s {
			f := float64(v)
			o[i] = uint8(min(max(f+(f-float64(b[i]))*amount, 0), 255)) // truncates, as bild
		}
	}
	return out
}

// gaussian blurs h rows of w pixels of c channels, stride bytes apart, into
// dst (packed, w×c bytes a row).
func gaussian(pix []uint8, stride, w, h, c int, radius float64, dst []uint8) {
	if w == 0 || h == 0 {
		return
	}
	src := pix
	if stride != w*c { // a sub-image: pack its rows
		src = make([]uint8, w*h*c)
		for y := range h {
			copy(src[y*w*c:(y+1)*w*c], pix[y*stride:])
		}
	}
	if radius <= 0 {
		copy(dst, src[:w*h*c])
		return
	}
	k := kernel(radius)
	tmp := make([]uint8, w*h*c)
	pass(src, w, h, c, k, tmp)
	pass(tmp, h, w, c, k, dst)
}

// kernel is bild's: length ceil(2r+1), weights exp(-x²/4r) from x = -r; the
// tails beyond ±ceil(4σ) of the middle tap are dropped (their weights are
// below 3×10⁻⁴ of the middle), and the rest is normalised.
func kernel(radius float64) []float32 {
	n := int(math.Ceil(2*radius + 1))
	k := make([]float64, n)
	for i, x := 0, -radius; i < n; i, x = i+1, x+1 {
		k[i] = math.Exp(-(x * x / 4 / radius))
	}
	if mid, half := n/2, int(math.Ceil(4*math.Sqrt(2*radius))); half < mid {
		k = k[mid-half : mid+half+1]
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

// pass convolves each of the h rows of w pixels of src with k, extending the
// edges, and writes the result transposed (w rows of h pixels), so that two
// passes blur along x and then along y, both reading memory in order.
func pass(src []uint8, w, h, c int, k []float32, dst []uint8) {
	r := len(k) / 2
	parallel(h, func(lo, hi int) {
		buf := make([]float32, (w+len(k)-1)*c)
		acc := make([]float32, w*c)
		for y := lo; y < hi; y++ {
			row := src[y*w*c : (y+1)*w*c]
			for i := range w + len(k) - 1 {
				sx := min(max(i-r, 0), w-1) * c
				for ch := range c {
					buf[i*c+ch] = float32(row[sx+ch])
				}
			}
			convRow(buf, k, acc, w*c, c)
			for x := range w {
				o := (x*h + y) * c
				for ch := range c {
					dst[o+ch] = round8(acc[x*c+ch])
				}
			}
		}
	})
}

// convRow sets out[i] = Σ k[t]·buf[i+t×stride] for i < n. The SIMD files
// replace it where the CPU allows.
var convRow = func(buf, k, out []float32, n, stride int) { convRowScalar(buf, k, out, 0, n, stride) }

// convRowScalar is convRow for i in [from, n), four taps at a time across the
// row, so that out is read and written a quarter as often.
func convRowScalar(buf, k, out []float32, from, n, stride int) {
	o := out[from:n]
	clear(o)
	t := 0
	for ; t+4 <= len(k); t += 4 {
		k0, k1, k2, k3 := k[t], k[t+1], k[t+2], k[t+3]
		b0 := buf[from+t*stride : n+t*stride]
		b1 := buf[from+(t+1)*stride:][:len(b0)]
		b2 := buf[from+(t+2)*stride:][:len(b0)]
		b3 := buf[from+(t+3)*stride:][:len(b0)]
		o := o[:len(b0)]
		for i, v := range b0 {
			o[i] += k0*v + k1*b1[i] + k2*b2[i] + k3*b3[i]
		}
	}
	for ; t < len(k); t++ {
		in := buf[from+t*stride : n+t*stride]
		o := o[:len(in)]
		for i, v := range in {
			o[i] += k[t] * v
		}
	}
}

func round8(v float32) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 255:
		return 255
	}
	return uint8(v + 0.5)
}

// parallel runs fn on GOMAXPROCS chunks of [0, n).
func parallel(n int, fn func(lo, hi int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	chunk := (n + workers - 1) / workers
	var wg sync.WaitGroup
	for lo := 0; lo < n; lo += chunk {
		wg.Go(func() { fn(lo, min(lo+chunk, n)) })
	}
	wg.Wait()
}
