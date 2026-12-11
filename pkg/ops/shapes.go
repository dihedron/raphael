package ops

import (
	"math"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
)

// Rectangle draws a rectangle, with rounded corners if Corner is set.
type Rectangle struct {
	Point  value.Point  `long:"point" description:"The top-left corner, as x,y" default:"0,0"`
	Size   value.Size   `long:"size" description:"The size, as width,height" required:"true"`
	Corner value.Length `long:"corner" description:"The radius of the corners"`
	Style
}

// Apply draws the rectangle on the top layer.
func (o *Rectangle) Apply(d *document.Document) error {
	w, h := d.Size()
	x, y := o.Point.Resolve(w, h)
	rw, rh := o.Size.Resolve(w, h)
	r := o.Corner.Resolve(shorter(d))
	return o.draw(d, true, x+rw/2, y+rh/2, func(dc *gg.Context) {
		if r > 0 {
			dc.DrawRoundedRectangle(x, y, rw, rh, r)
		} else {
			dc.DrawRectangle(x, y, rw, rh)
		}
	})
}

// Circle draws a circle.
type Circle struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Length `long:"radius" description:"The radius" required:"true"`
	Style
}

// Apply draws the circle on the top layer.
func (o *Circle) Apply(d *document.Document) error {
	w, h := d.Size()
	x, y := o.Point.Resolve(w, h)
	r := o.Radius.Resolve(shorter(d))
	return o.draw(d, true, x, y, func(dc *gg.Context) { dc.DrawCircle(x, y, r) })
}

// Ellipse draws an ellipse.
type Ellipse struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Radius `long:"radius" description:"The radii, as rx,ry (or one radius)" required:"true"`
	Style
}

// Apply draws the ellipse on the top layer.
func (o *Ellipse) Apply(d *document.Document) error {
	w, h := d.Size()
	x, y := o.Point.Resolve(w, h)
	rx, ry := o.Radius.Resolve(w, h)
	return o.draw(d, true, x, y, func(dc *gg.Context) { dc.DrawEllipse(x, y, rx, ry) })
}

// Arc draws an open arc of a circle or an ellipse.
type Arc struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Radius `long:"radius" description:"The radius, or the radii as rx,ry" required:"true"`
	Range  value.Range  `long:"range" description:"The start and end angles in degrees, clockwise from three o'clock, as start,end" default:"0,90"`
	Style
}

// Apply draws the arc on the top layer.
func (o *Arc) Apply(d *document.Document) error {
	w, h := d.Size()
	x, y := o.Point.Resolve(w, h)
	rx, ry := o.Radius.Resolve(w, h)
	return o.draw(d, false, x, y, func(dc *gg.Context) { ellipticalArc(dc, x, y, rx, ry, o.Range) })
}

// ellipticalArc adds an arc of an ellipse to the path, as short segments:
// gg's DrawEllipticalArc (v0.43.1) leaves its scale out of the path and draws
// a dot.
func ellipticalArc(dc *gg.Context, x, y, rx, ry float64, r value.Range) {
	a0, a1 := radians(r.Start), radians(r.End)
	// a segment every 2 pixels or so of the longer radius, 8 to 10,000 (T-2)
	n := min(10_000, max(8, int(math.Abs(a1-a0)*math.Max(rx, ry)/2)))
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		px, py := x+rx*math.Cos(a), y+ry*math.Sin(a)
		if i == 0 {
			dc.MoveTo(px, py)
		} else {
			dc.LineTo(px, py)
		}
	}
}
