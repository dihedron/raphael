package document

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
)

// Blend is the name of a blend mode: how a layer's colours mix with the
// layers below when it is merged.
type Blend string

// separable modes work on each channel alone: cb is the backdrop (below),
// cs the source (the layer), both from 0 to 1. The formulas are the W3C
// Compositing and Blending Level 1 ones, and Photoshop's for the modes the
// W3C does not have.
var separable = map[Blend]func(cb, cs float64) float64{
	"normal":       func(_, cs float64) float64 { return cs },
	"multiply":     func(cb, cs float64) float64 { return cb * cs },
	"screen":       screen,
	"overlay":      func(cb, cs float64) float64 { return hardLight(cs, cb) },
	"darken":       math.Min,
	"lighten":      math.Max,
	"colour-dodge": dodge,
	"colour-burn":  burn,
	"hard-light":   hardLight,
	"soft-light": func(cb, cs float64) float64 {
		if cs <= 0.5 {
			return cb - (1-2*cs)*cb*(1-cb)
		}
		d := math.Sqrt(cb)
		if cb <= 0.25 {
			d = ((16*cb-12)*cb + 4) * cb
		}
		return cb + (2*cs-1)*(d-cb)
	},
	"difference":   func(cb, cs float64) float64 { return math.Abs(cb - cs) },
	"exclusion":    func(cb, cs float64) float64 { return cb + cs - 2*cb*cs },
	"linear-burn":  func(cb, cs float64) float64 { return clamp(cb + cs - 1) },
	"add":          func(cb, cs float64) float64 { return clamp(cb + cs) },
	"linear-light": func(cb, cs float64) float64 { return clamp(cb + 2*cs - 1) },
	"vivid-light": func(cb, cs float64) float64 {
		if cs <= 0.5 {
			return burn(cb, 2*cs)
		}
		return dodge(cb, 2*cs-1)
	},
	"pin-light": func(cb, cs float64) float64 {
		if cs <= 0.5 {
			return math.Min(cb, 2*cs)
		}
		return math.Max(cb, 2*cs-1)
	},
	"subtract": func(cb, cs float64) float64 { return clamp(cb - cs) },
	"divide": func(cb, cs float64) float64 {
		if cs == 0 {
			return 1
		}
		return clamp(cb / cs)
	},
}

// component modes mix hue, saturation and luminosity (W3C, §12.4).
var component = map[Blend]func(cb, cs rgb) rgb{
	"hue":        func(cb, cs rgb) rgb { return setLum(setSat(cs, sat(cb)), lum(cb)) },
	"saturation": func(cb, cs rgb) rgb { return setLum(setSat(cb, sat(cs)), lum(cb)) },
	"colour":     func(cb, cs rgb) rgb { return setLum(cs, lum(cb)) },
	"luminosity": func(cb, cs rgb) rgb { return setLum(cb, lum(cs)) },
}

// Blends gives the names of the blend modes, sorted.
func Blends() []string {
	names := []string{"erase", "inside"}
	for b := range separable {
		names = append(names, string(b))
	}
	for b := range component {
		names = append(names, string(b))
	}
	slices.Sort(names)
	return names
}

// UnmarshalFlag accepts the name of a blend mode.
func (b *Blend) UnmarshalFlag(s string) error {
	if !slices.Contains(Blends(), s) {
		return fmt.Errorf("unknown blend mode %q: one of %s", s, strings.Join(Blends(), ", "))
	}
	*b = Blend(s)
	return nil
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func screen(cb, cs float64) float64 { return cb + cs - cb*cs }

func hardLight(cb, cs float64) float64 {
	if cs <= 0.5 {
		return cb * 2 * cs
	}
	return screen(cb, 2*cs-1)
}

func dodge(cb, cs float64) float64 {
	switch {
	case cb == 0:
		return 0
	case cs >= 1:
		return 1
	}
	return math.Min(1, cb/(1-cs))
}

func burn(cb, cs float64) float64 {
	switch {
	case cb >= 1:
		return 1
	case cs <= 0:
		return 0
	}
	return 1 - math.Min(1, (1-cb)/cs)
}

type rgb [3]float64

func lum(c rgb) float64 { return 0.3*c[0] + 0.59*c[1] + 0.11*c[2] }

func clipColour(c rgb) rgb {
	l := lum(c)
	n := math.Min(c[0], math.Min(c[1], c[2]))
	x := math.Max(c[0], math.Max(c[1], c[2]))
	for i := range c {
		if n < 0 {
			c[i] = l + (c[i]-l)*l/(l-n)
		}
		if x > 1 {
			c[i] = l + (c[i]-l)*(1-l)/(x-l)
		}
	}
	return c
}

func setLum(c rgb, l float64) rgb {
	d := l - lum(c)
	return clipColour(rgb{c[0] + d, c[1] + d, c[2] + d})
}

func sat(c rgb) float64 {
	return math.Max(c[0], math.Max(c[1], c[2])) - math.Min(c[0], math.Min(c[1], c[2]))
}

func setSat(c rgb, s float64) rgb {
	// the indices of the largest, middle and smallest channel
	i := []int{0, 1, 2}
	slices.SortFunc(i, func(a, b int) int {
		switch {
		case c[a] > c[b]:
			return -1
		case c[a] < c[b]:
			return 1
		}
		return 0
	})
	mx, md, mn := i[0], i[1], i[2]
	var out rgb
	if c[mx] > c[mn] {
		out[md] = (c[md] - c[mn]) * s / (c[mx] - c[mn])
		out[mx] = s
	}
	return out
}

// composite merges src onto dst (same size, straight alpha) with the layer's
// opacity and blend mode: the source-over of the W3C, with the blended colour
// where both have colour; "erase" is destination-out and "inside" is
// source-atop.
func composite(dst, src *image.NRGBA, opacity float64, mode Blend) {
	sep, comp := separable[mode], component[mode]
	for i := 0; i+3 < len(dst.Pix) && i+3 < len(src.Pix); i += 4 {
		as := float64(src.Pix[i+3]) / 255 * opacity
		if as == 0 {
			continue
		}
		ab := float64(dst.Pix[i+3]) / 255
		var cb, cs rgb
		for k := 0; k < 3; k++ {
			cb[k] = float64(dst.Pix[i+k]) / 255
			cs[k] = float64(src.Pix[i+k]) / 255
		}
		var ao float64
		var co rgb // premultiplied
		switch mode {
		case "erase":
			ao = ab * (1 - as)
			for k := range co {
				co[k] = cb[k] * ao
			}
		case "inside":
			ao = ab
			for k := range co {
				co[k] = cs[k]*as*ab + cb[k]*ab*(1-as)
			}
		default:
			var mixed rgb
			if comp != nil {
				mixed = comp(cb, cs)
			} else {
				for k := range mixed {
					mixed[k] = sep(cb[k], cs[k])
				}
			}
			ao = as + ab*(1-as)
			for k := range co {
				c := (1-ab)*cs[k] + ab*clamp(mixed[k])
				co[k] = as*c + (1-as)*ab*cb[k]
			}
		}
		dst.Pix[i+3] = uint8(math.Round(ao * 255))
		for k := 0; k < 3; k++ {
			v := 0.0
			if ao > 0 {
				v = co[k] / ao
			}
			dst.Pix[i+k] = uint8(math.Round(clamp(v) * 255))
		}
	}
}
