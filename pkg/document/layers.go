package document

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
)

// The layer instructions of a Drawfile (.specs/raphael-drawfile.md §4.6).
// They skip the pixels of layers without an image, so the checker runs them
// on such layers and finds what the run would do (§5).

// norm is how layer names compare: case and runs of spaces aside.
func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// Active gives the layer that DRAW, MASK and APPLY act on; nil before the
// first layer.
func (d *Document) Active() *Layer { return d.active }

// Pick makes layer i active.
func (d *Document) Pick(i int) { d.active = d.Layers[i] }

// Index gives the place of l, or -1.
func (d *Document) Index(l *Layer) int { return slices.Index(d.Layers, l) }

// Find gives the place of the layer of a name.
func (d *Document) Find(name string) (int, error) {
	i := slices.IndexFunc(d.Layers, func(l *Layer) bool { return norm(l.Name) == norm(name) })
	if i < 0 {
		return 0, fmt.Errorf("no layer %q", name)
	}
	return i, nil
}

// free checks that a name can be given to a layer other than self.
func (d *Document) free(name string, self *Layer) error {
	if norm(name) == "" {
		return errors.New("a layer needs a name")
	}
	if i, err := d.Find(name); err == nil && d.Layers[i] != self {
		return fmt.Errorf("the layer name %q is taken", name)
	}
	return nil
}

// Insert puts l right above layer i (at the bottom for -1) and makes it
// active.
func (d *Document) Insert(l *Layer, i int) error {
	if err := d.free(l.Name, nil); err != nil {
		return err
	}
	if len(d.Layers) >= d.Limits.MaxLayers {
		return fmt.Errorf("more than the limit of %d layers", d.Limits.MaxLayers)
	}
	d.Layers = slices.Insert(d.Layers, i+1, l)
	d.active = l
	return nil
}

// Push puts a new transparent layer of the canvas's size right above the
// active one, and gives it.
func (d *Document) Push(name string, opacity float64, blend Blend) (*Layer, error) {
	w, h := d.Size()
	l := &Layer{Name: name, Image: image.NewNRGBA(image.Rect(0, 0, w, h)), Opacity: opacity, Blend: blend}
	return l, d.Insert(l, d.Index(d.active))
}

// Duplicate puts a copy of layer i right above it, with its settings unless
// given, and makes it active.
func (d *Document) Duplicate(i int, name string, opacity *float64, blend Blend) error {
	src := d.Layers[i]
	l := &Layer{Name: name, Opacity: src.Opacity, Blend: src.Blend}
	if opacity != nil {
		l.Opacity = *opacity
	}
	if blend != "" {
		l.Blend = blend
	}
	if src.Image != nil {
		l.Image = image.NewNRGBA(src.Image.Rect)
		copy(l.Image.Pix, src.Image.Pix)
	}
	return d.Insert(l, i)
}

// Restack moves layer i to place to; the active layer stays the same layer.
func (d *Document) Restack(i, to int) error {
	if to < 0 || to >= len(d.Layers) {
		return fmt.Errorf("no place %d among %d layers", to, len(d.Layers))
	}
	l := d.Layers[i]
	d.Layers = slices.Insert(slices.Delete(d.Layers, i, i+1), to, l)
	return nil
}

// Rename gives layer i another name.
func (d *Document) Rename(i int, name string) error {
	if err := d.free(name, d.Layers[i]); err != nil {
		return err
	}
	d.Layers[i].Name = name
	return nil
}

// leave makes another layer active if layer i is: the one below, or the
// one above for the lowest.
func (d *Document) leave(i int) {
	switch {
	case d.Layers[i] != d.active:
	case i > 0:
		d.active = d.Layers[i-1]
	case len(d.Layers) > 1:
		d.active = d.Layers[1]
	}
}

// Hide leaves layer i out of merges, FLATTEN and what is written.
func (d *Document) Hide(i int) {
	d.leave(i)
	d.Layers[i].Hidden = true
}

// Show undoes Hide.
func (d *Document) Show(i int) { d.Layers[i].Hidden = false }

// Delete discards layer i.
func (d *Document) Delete(i int) error {
	if len(d.Layers) == 1 {
		return errors.New("the only layer cannot be deleted")
	}
	d.leave(i)
	d.Layers = slices.Delete(d.Layers, i, i+1)
	return nil
}

// Merge composites layer src onto layer dst, with src's opacity and blend
// mode, wherever the two are; dst stays in its place and becomes active.
func (d *Document) Merge(src, dst int) error {
	s, t := d.Layers[src], d.Layers[dst]
	switch {
	case src == dst:
		return fmt.Errorf("the layer %s is merged onto itself", s.Name)
	case s.Hidden || t.Hidden:
		return fmt.Errorf("a hidden layer is not merged, nor merged onto: show it first")
	}
	if s.Image != nil {
		composite(t.Image, s.Image, s.Opacity, s.Blend)
	}
	d.Layers = slices.Delete(d.Layers, src, src+1)
	d.active = t
	return nil
}

// Visible gives the names of the layers not hidden.
func (d *Document) Visible() []string {
	var out []string
	for _, l := range d.Layers {
		if !l.Hidden {
			out = append(out, l.Name)
		}
	}
	return out
}

// Flatten gives the image of the visible layers composited, from the
// lowest, without changing the document: the image that is written.
func (d *Document) Flatten() *image.NRGBA {
	out := image.NewNRGBA(d.Layers[0].Image.Bounds())
	first := true
	for _, l := range d.Layers {
		switch {
		case l.Hidden:
		case first && l.Opacity == 1 && l.Blend == "normal":
			// copied, so that a transparent pixel keeps its colour, as a single layer is written
			copy(out.Pix, l.Image.Pix)
		default:
			composite(out, l.Image, l.Opacity, l.Blend)
		}
		first = first && l.Hidden
	}
	return out
}

// FlattenLayers composites the visible layers into the lowest visible one,
// which becomes active, with opacity 1 and blend normal; hidden layers stay.
func (d *Document) FlattenLayers() error {
	low := slices.IndexFunc(d.Layers, func(l *Layer) bool { return !l.Hidden })
	if low < 0 {
		return errors.New("no visible layer to flatten")
	}
	l := d.Layers[low]
	if l.Image != nil {
		l.Image = d.Flatten()
	}
	l.Opacity, l.Blend = 1, "normal"
	d.Layers = slices.DeleteFunc(d.Layers, func(o *Layer) bool { return o != l && !o.Hidden })
	d.active = l
	return nil
}
