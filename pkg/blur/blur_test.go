package blur

import (
	"fmt"
	"image"
	"math/rand/v2"
	"testing"

	bild "github.com/anthonynsimon/bild/blur"
	bildfx "github.com/anthonynsimon/bild/effect"
)

// testImage is the image of the spec's bench: an opaque disc of noise on
// transparency, the case of a shape on its layer.
func testImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewPCG(1, 2))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := float64(x-w/2), float64(y-h/2)
			i := img.PixOffset(x, y)
			if dx*dx+dy*dy < float64(w*w)/9 || w < 3 || h < 3 {
				img.Pix[i+0] = uint8(rng.IntN(256))
				img.Pix[i+1] = uint8(x)
				img.Pix[i+2] = uint8(y)
				img.Pix[i+3] = 255
			}
		}
	}
	return img
}

func maxDiff(t *testing.T, a, b []uint8) int {
	t.Helper()
	if len(a) != len(b) {
		t.Fatalf("lengths %d and %d", len(a), len(b))
	}
	m := 0
	for i := range a {
		m = max(m, abs(int(a[i])-int(b[i])))
	}
	return m
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// AC-1: within 3/255 of bild, on every size and radius of the spec.
func TestGaussianMatchesBild(t *testing.T) {
	sizes := [][2]int{{1, 1}, {1, 37}, {37, 1}, {64, 64}, {101, 77}, {250, 251}}
	radii := []float64{0.4, 1, 7.3, 8, 10, 32, 33, 40.6, 100, 250, 750, 1000}
	for _, s := range sizes {
		for _, r := range radii {
			if testing.Short() && r > 40 && s[0]*s[1] > 10000 {
				continue
			}
			src := testImage(s[0], s[1])
			want := bild.Gaussian(src, r)
			got := Gaussian(src, r)
			if got.Rect != src.Rect {
				t.Fatalf("%v r=%g: bounds %v, want %v", s, r, got.Rect, src.Rect)
			}
			if d := maxDiff(t, got.Pix, want.Pix); d > 3 {
				t.Errorf("%dx%d r=%g: differs from bild by %d/255", s[0], s[1], r, d)
			}
		}
	}
}

// AC-1: the grey blur gives the values of the RGBA blur on a grey image.
func TestGaussianGrayMatchesRGBA(t *testing.T) {
	src := testImage(97, 64)
	g := image.NewGray(src.Rect)
	rgba := image.NewRGBA(src.Rect)
	for i := range g.Pix {
		v := src.Pix[4*i]
		g.Pix[i] = v
		copy(rgba.Pix[4*i:4*i+4], []uint8{v, v, v, v})
	}
	for _, r := range []float64{0.4, 7.3, 40.6, 250} {
		got, want := GaussianGray(g, r), Gaussian(rgba, r)
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[4*i] {
				t.Fatalf("r=%g pixel %d: grey %d, RGBA %d", r, i, got.Pix[i], want.Pix[4*i])
			}
		}
	}
}

// AC-2: one colour stays that colour; transparency stays transparent.
func TestGaussianKeepsFlatLayers(t *testing.T) {
	for _, c := range [][4]uint8{{255, 255, 255, 255}, {200, 10, 99, 255}, {0, 0, 0, 0}, {64, 64, 64, 128}} {
		src := image.NewRGBA(image.Rect(0, 0, 61, 40))
		for i := 0; i < len(src.Pix); i += 4 {
			copy(src.Pix[i:i+4], c[:])
		}
		for _, r := range []float64{0.4, 8, 250} {
			out := Gaussian(src, r)
			for i := 0; i < len(out.Pix); i += 4 {
				if [4]uint8(out.Pix[i:i+4]) != c {
					t.Fatalf("colour %v, r=%g: pixel %d is %v", c, r, i/4, out.Pix[i:i+4])
				}
			}
		}
	}
}

// A radius of zero or less returns a copy; a sub-image keeps its bounds and
// is read through its stride.
func TestGaussianZeroRadiusAndSubImage(t *testing.T) {
	src := testImage(40, 30)
	out := Gaussian(src, 0)
	if &out.Pix[0] == &src.Pix[0] || maxDiff(t, out.Pix, src.Pix) != 0 {
		t.Fatal("radius 0 must return an equal copy")
	}
	sub := src.SubImage(image.Rect(5, 7, 33, 25)).(*image.RGBA)
	got := Gaussian(sub, 6)
	want := bild.Gaussian(sub, 6)
	if got.Rect != sub.Rect {
		t.Fatalf("bounds %v, want %v", got.Rect, sub.Rect)
	}
	for y := sub.Rect.Min.Y; y < sub.Rect.Max.Y; y++ {
		for x := sub.Rect.Min.X; x < sub.Rect.Max.X; x++ {
			a, b := got.RGBAAt(x, y), want.RGBAAt(x, y)
			if d := max(abs(int(a.R)-int(b.R)), abs(int(a.G)-int(b.G)), abs(int(a.B)-int(b.B)), abs(int(a.A)-int(b.A))); d > 3 {
				t.Fatalf("(%d,%d): %v, bild %v", x, y, a, b)
			}
		}
	}
}

// Unsharp keeps bild's formula, on the new blur.
func TestUnsharpMatchesBild(t *testing.T) {
	src := testImage(90, 70)
	for _, c := range []struct{ r, amount float64 }{{1, 0.5}, {3, 1.5}, {10, 4}} {
		got, want := Unsharp(src, c.r, c.amount), bildfx.UnsharpMask(src, c.r, c.amount)
		// amount multiplies the blur's difference: 3/255 of blur becomes up to 3×(1+amount).
		if d, lim := maxDiff(t, got.Pix, want.Pix), int(3*(1+c.amount))+1; d > lim {
			t.Errorf("r=%g amount=%g: differs from bild by %d/255 (limit %d)", c.r, c.amount, d, lim)
		}
	}
}

// AC-3: the SIMD row loop and the scalar one agree within float rounding, on
// every length and stride.
func TestConvRowMatchesScalar(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for _, stride := range []int{1, 4} {
		for n := 1; n <= 70; n++ {
			for _, taps := range []int{1, 2, 3, 9, 33} {
				checkRow(t, rng, n, stride, taps)
			}
		}
	}
}

func checkRow(t *testing.T, rng *rand.Rand, n, stride, taps int) {
	t.Helper()
	k := make([]float32, taps)
	for i := range k {
		k[i] = rng.Float32()
	}
	buf := make([]float32, n+taps*stride)
	for i := range buf {
		buf[i] = rng.Float32() * 255
	}
	got, want := make([]float32, n), make([]float32, n)
	convRow(buf, k, got, n, stride)
	convRowScalar(buf, k, want, 0, n, stride)
	for i := range got {
		if d := got[i] - want[i]; d > 0.01 || d < -0.01 {
			t.Fatalf("n=%d stride=%d taps=%d: out[%d] = %g, scalar %g", n, stride, taps, i, got[i], want[i])
		}
	}
}

// AC-3: random sizes, radii and pixels; the result is within 1/255 of the
// scalar path's.
func FuzzGaussian(f *testing.F) {
	f.Add(uint8(7), uint8(5), 3.0, uint64(1))
	f.Add(uint8(1), uint8(1), 250.0, uint64(2))
	f.Fuzz(func(t *testing.T, w, h uint8, r float64, seed uint64) {
		if w == 0 || h == 0 || !(r >= 0 && r <= 1000) {
			return
		}
		src := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
		rng := rand.New(rand.NewPCG(seed, seed))
		for i := range src.Pix {
			src.Pix[i] = uint8(rng.IntN(256))
		}
		got := Gaussian(src, r)
		saved := convRow
		convRow = func(buf, k, out []float32, n, stride int) { convRowScalar(buf, k, out, 0, n, stride) }
		want := Gaussian(src, r)
		convRow = saved
		if d := maxDiff(t, got.Pix, want.Pix); d > 1 {
			t.Fatalf("%dx%d r=%g: SIMD and scalar differ by %d", w, h, r, d)
		}
	})
}

func BenchmarkGaussian(b *testing.B) {
	for _, c := range []struct {
		side int
		r    float64
	}{{1000, 10}, {2000, 250}, {2000, 1000}} {
		src := testImage(c.side, c.side)
		b.Run(fmt.Sprintf("%d/r%g", c.side, c.r), func(b *testing.B) {
			for b.Loop() {
				Gaussian(src, c.r)
			}
		})
	}
}
