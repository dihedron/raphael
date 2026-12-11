package ops

import (
	"fmt"
	"testing"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
)

// The neighbourhood filters at their limits (T-2): how long a blur, a
// feather and a shadow of the largest radius take, by canvas size.
//
//	go test ./pkg/ops -run - -bench Limits -benchtime 1x
func BenchmarkLimits(b *testing.B) {
	for _, mp := range []int{1, 4, 16} {
		side := 1000 * isqrt(mp)
		for _, r := range []float64{10, maxBlur} {
			ops := map[string]func() Op{
				"blur": func() Op { return &Blur{Radius: value.Length{V: r}} },
				"feather": func() Op {
					half := value.Length{V: 50, Percent: true}
					return &MaskCircle{Shape: Circle{Point: value.Point{X: half, Y: half}, Radius: value.Length{V: 40, Percent: true}}, Feather: value.Length{V: r}}
				},
				"shadow": func() Op { return &Shadow{Radius: value.Length{V: r}, Fill: value.Colour{A: 0.5}} },
			}
			for _, name := range []string{"blur", "feather", "shadow"} {
				b.Run(fmt.Sprintf("%s/%dMP/r%.0f", name, mp, r), func(b *testing.B) {
					d, err := document.New(side, side, document.DefaultLimits)
					if err != nil {
						b.Fatal(err)
					}
					op := ops[name]()
					b.ResetTimer()
					for range b.N {
						if err := op.Apply(d); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func isqrt(n int) int {
	r := 1
	for r*r < n {
		r++
	}
	return r
}
