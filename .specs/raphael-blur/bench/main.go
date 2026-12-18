package main

import (
	"fmt"
	"image"
	"math/rand/v2"
	"os"
	"strconv"
	"time"

	"blurbench/fast"
	"github.com/anthonynsimon/bild/blur"
)

func testImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewPCG(1, 2))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := float64(x-w/2), float64(y-h/2)
			i := img.PixOffset(x, y)
			if dx*dx+dy*dy < float64(w*w)/9 { // an opaque disc with noise, transparent around
				img.Pix[i+0] = uint8(rng.IntN(256))
				img.Pix[i+1] = uint8(x)
				img.Pix[i+2] = uint8(y)
				img.Pix[i+3] = 255
			}
		}
	}
	return img
}

func diff(a, b *image.RGBA) (int, float64) {
	mx, sum := 0, 0
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		if d < 0 {
			d = -d
		}
		mx = max(mx, d)
		sum += d
	}
	return mx, float64(sum) / float64(len(a.Pix))
}

func timeit(fn func() *image.RGBA) (*image.RGBA, time.Duration) {
	t := time.Now()
	out := fn()
	return out, time.Since(t)
}

func main() {
	side, _ := strconv.Atoi(os.Args[1])
	r, _ := strconv.ParseFloat(os.Args[2], 64)
	skipBild := len(os.Args) > 3 && os.Args[3] == "nobild"
	src := testImage(side, side)
	os.WriteFile(fmt.Sprintf("/tmp/in_%d.raw", side), src.Pix, 0o644)

	var ref *image.RGBA
	var tb time.Duration
	if !skipBild {
		ref, tb = timeit(func() *image.RGBA { return blur.Gaussian(src, r) })
		os.WriteFile(fmt.Sprintf("/tmp/ref_%d_%g.raw", side, r), ref.Pix, 0o644)
		fmt.Printf("%-28s %9.3fs\n", "bild (current)", tb.Seconds())
	}
	report := func(name string, fn func() *image.RGBA) {
		out, t := timeit(fn)
		if ref != nil {
			mx, mean := diff(ref, out)
			fmt.Printf("%-28s %9.3fs  x%-7.1f maxdiff %3d  meandiff %.4f\n", name, t.Seconds(), tb.Seconds()/t.Seconds(), mx, mean)
		} else {
			fmt.Printf("%-28s %9.3fs\n", name, t.Seconds())
		}
	}
	report("go restructured, same kern", func() *image.RGBA { return fast.Gaussian(src, r, false) })
	report("go restructured, 4σ kernel", func() *image.RGBA { return fast.Gaussian(src, r, true) })
	report("go 3×box approximation", func() *image.RGBA { return fast.Box3(src, r) })
}
