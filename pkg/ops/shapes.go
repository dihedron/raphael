package ops

import (
	"errors"
	"fmt"
	"math"

	"github.com/dihedron/raphael/pkg/document"
	"github.com/dihedron/raphael/pkg/value"
	"github.com/gogpu/gg"
)

// outline is a shape's path on the canvas.
type outline struct {
	closed bool    // filled by default; an open shape is stroked
	cx, cy float64 // the centre, to rotate about
	path   func(dc *gg.Context)
}

// shape is the geometry of a shape, without its paint: DRAW paints it, MASK
// and CROP cut with it.
type shape interface {
	outline(w, h int) (outline, error)
}

// Draw paints a shape: DRAW <shape>, raphael draw <shape>.
type Draw[S any, P interface {
	*S
	shape
}] struct {
	Shape S
	Style
}

// Apply draws the shape on the top layer.
func (o *Draw[S, P]) Apply(d *document.Document) error { return o.draw(d, P(&o.Shape)) }

// The drawing operations, one per shape.
type (
	DrawRectangle      = Draw[Rectangle, *Rectangle]
	DrawCircle         = Draw[Circle, *Circle]
	DrawEllipse        = Draw[Ellipse, *Ellipse]
	DrawArc            = Draw[Arc, *Arc]
	DrawSector         = Draw[Sector, *Sector]
	DrawRing           = Draw[Ring, *Ring]
	DrawLine           = Draw[Line, *Line]
	DrawPolyline       = Draw[Polyline, *Polyline]
	DrawPolygon        = Draw[Polygon, *Polygon]
	DrawRegularPolygon = Draw[RegularPolygon, *RegularPolygon]
	DrawStar           = Draw[Star, *Star]
	DrawPath           = Draw[Path, *Path]
)

// Rectangle is a rectangle, with rounded corners if Corner is set.
type Rectangle struct {
	Point  value.Point  `long:"point" description:"The top-left corner, as x,y" default:"0,0"`
	Size   value.Size   `long:"size" description:"The size, as width,height" required:"true"`
	Corner value.Length `long:"corner" description:"The radius of the corners"`
}

func (s *Rectangle) outline(w, h int) (outline, error) {
	x, y := s.Point.Resolve(w, h)
	rw, rh := s.Size.Resolve(w, h)
	r := s.Corner.Resolve(float64(min(w, h)))
	return outline{true, x + rw/2, y + rh/2, func(dc *gg.Context) {
		if r > 0 {
			dc.DrawRoundedRectangle(x, y, rw, rh, r)
		} else {
			dc.DrawRectangle(x, y, rw, rh)
		}
	}}, nil
}

// Circle is a circle.
type Circle struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Length `long:"radius" description:"The radius" required:"true"`
}

func (s *Circle) outline(w, h int) (outline, error) {
	x, y := s.Point.Resolve(w, h)
	r := s.Radius.Resolve(float64(min(w, h)))
	return outline{true, x, y, func(dc *gg.Context) { dc.DrawCircle(x, y, r) }}, nil
}

// Ellipse is an ellipse.
type Ellipse struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Radius `long:"radius" description:"The radii, as rx,ry (or one radius)" required:"true"`
}

func (s *Ellipse) outline(w, h int) (outline, error) {
	x, y := s.Point.Resolve(w, h)
	rx, ry := s.Radius.Resolve(w, h)
	return outline{true, x, y, func(dc *gg.Context) { dc.DrawEllipse(x, y, rx, ry) }}, nil
}

// Arc is an open arc of a circle or an ellipse.
type Arc struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Radius `long:"radius" description:"The radius, or the radii as rx,ry" required:"true"`
	Range  value.Range  `long:"range" description:"The start and end angles in degrees, clockwise from three o'clock, as start,end" default:"0,90"`
}

func (s *Arc) outline(w, h int) (outline, error) {
	x, y := s.Point.Resolve(w, h)
	rx, ry := s.Radius.Resolve(w, h)
	xs, ys := arcPoints(x, y, rx, ry, s.Range.Start, s.Range.End, nil, nil)
	o := lines(xs, ys, false)
	o.cx, o.cy = x, y
	return o, nil
}

// Sector is a slice of a circle or an ellipse: an arc closed through the
// centre.
type Sector Arc

func (s *Sector) outline(w, h int) (outline, error) {
	x, y := s.Point.Resolve(w, h)
	rx, ry := s.Radius.Resolve(w, h)
	xs, ys := arcPoints(x, y, rx, ry, s.Range.Start, s.Range.End, []float64{x}, []float64{y})
	o := lines(xs, ys, true)
	o.cx, o.cy = x, y
	return o, nil
}

// Ring is the band between two circles of one centre.
type Ring struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Radius `long:"radius" description:"The outer and inner radii, as outer,inner" required:"true"`
}

func (s *Ring) outline(w, h int) (outline, error) {
	if !s.Radius.Pair {
		return outline{}, errors.New("the radius of a ring is outer,inner")
	}
	x, y := s.Point.Resolve(w, h)
	ref := float64(min(w, h))
	ro, ri := s.Radius.X.Resolve(ref), s.Radius.Y.Resolve(ref)
	// the inner circle runs the other way, so it is a hole
	oxs, oys := arcPoints(x, y, ro, ro, 0, 360, nil, nil)
	ixs, iys := arcPoints(x, y, ri, ri, 360, 0, nil, nil)
	outer, inner := lines(oxs, oys, true), lines(ixs, iys, true)
	return outline{true, x, y, func(dc *gg.Context) { outer.path(dc); inner.path(dc) }}, nil
}

// Line is a straight line.
type Line struct {
	From value.Point `long:"from" description:"The start, as x,y" required:"true"`
	To   value.Point `long:"to" description:"The end, as x,y" required:"true"`
}

func (s *Line) outline(w, h int) (outline, error) {
	x0, y0 := s.From.Resolve(w, h)
	x1, y1 := s.To.Resolve(w, h)
	return lines([]float64{x0, x1}, []float64{y0, y1}, false), nil
}

// Polyline is an open line through points.
type Polyline struct {
	Points value.Points `long:"points" description:"The points, as x,y x,y ... (at least 2)" required:"true"`
}

func (s *Polyline) outline(w, h int) (outline, error) { return poly(s.Points, w, h, 2, false) }

// Polygon is a closed line through points.
type Polygon struct {
	Points value.Points `long:"points" description:"The corners, as x,y x,y ... (at least 3)" required:"true"`
}

func (s *Polygon) outline(w, h int) (outline, error) { return poly(s.Points, w, h, 3, true) }

// poly gives the outline through the points.
func poly(pts value.Points, w, h, least int, closed bool) (outline, error) {
	if len(pts.P) < least {
		return outline{}, fmt.Errorf("at least %d points", least)
	}
	xs, ys := make([]float64, len(pts.P)), make([]float64, len(pts.P))
	for i, p := range pts.P {
		xs[i], ys[i] = p.Resolve(w, h)
	}
	return lines(xs, ys, closed), nil
}

// lines gives the outline through the points, centred on their bounding box.
func lines(xs, ys []float64, closed bool) outline {
	x0, x1, y0, y1 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for i := range xs {
		x0, x1, y0, y1 = min(x0, xs[i]), max(x1, xs[i]), min(y0, ys[i]), max(y1, ys[i])
	}
	return outline{closed, (x0 + x1) / 2, (y0 + y1) / 2, func(dc *gg.Context) {
		dc.MoveTo(xs[0], ys[0])
		for i := 1; i < len(xs); i++ {
			dc.LineTo(xs[i], ys[i])
		}
		if closed {
			dc.ClosePath()
		}
	}}
}

// RegularPolygon is a polygon with equal sides, a corner at the top.
type RegularPolygon struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Radius value.Length `long:"radius" description:"The distance from the centre to a corner" required:"true"`
	Sides  int          `long:"sides" description:"The number of sides, at least 3" required:"true"`
}

func (s *RegularPolygon) outline(w, h int) (outline, error) {
	if s.Sides < 3 || s.Sides > value.MaxPoints {
		return outline{}, fmt.Errorf("from 3 to %d sides", value.MaxPoints)
	}
	x, y := s.Point.Resolve(w, h)
	return around(x, y, s.Sides, []float64{s.Radius.Resolve(float64(min(w, h)))}), nil
}

// Star is a star, a point at the top.
type Star struct {
	Point  value.Point  `long:"point" description:"The centre, as x,y" required:"true"`
	Points int          `long:"points" description:"The number of points, at least 3" required:"true"`
	Radius value.Radius `long:"radius" description:"The outer and inner radii, as outer,inner" required:"true"`
}

func (s *Star) outline(w, h int) (outline, error) {
	if s.Points < 3 || s.Points > value.MaxPoints/2 {
		return outline{}, fmt.Errorf("from 3 to %d points", value.MaxPoints/2)
	}
	if !s.Radius.Pair {
		return outline{}, errors.New("the radius of a star is outer,inner")
	}
	x, y := s.Point.Resolve(w, h)
	ref := float64(min(w, h))
	return around(x, y, 2*s.Points, []float64{s.Radius.X.Resolve(ref), s.Radius.Y.Resolve(ref)}), nil
}

// around gives n corners round x,y, the first at the top, their distances
// from the centre taken in turn from radii.
func around(x, y float64, n int, radii []float64) outline {
	xs, ys := make([]float64, n), make([]float64, n)
	for i := range n {
		a := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
		r := radii[i%len(radii)]
		xs[i], ys[i] = x+r*math.Cos(a), y+r*math.Sin(a)
	}
	o := lines(xs, ys, true)
	o.cx, o.cy = x, y
	return o
}

// Path is SVG path data, in pixels.
type Path struct {
	D value.PathData `long:"d" description:"SVG path data: M L H V C S Q T A Z, absolute and relative, in pixels" required:"true"`
}

func (s *Path) outline(_, _ int) (outline, error) {
	x0, x1, y0, y1 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, seg := range s.D.Segments {
		n := map[byte]int{'M': 2, 'L': 2, 'Q': 4, 'C': 6}[seg.Op]
		for i := 0; i < n; i += 2 {
			x0, x1, y0, y1 = min(x0, seg.Args[i]), max(x1, seg.Args[i]), min(y0, seg.Args[i+1]), max(y1, seg.Args[i+1])
		}
	}
	return outline{true, (x0 + x1) / 2, (y0 + y1) / 2, func(dc *gg.Context) {
		for _, seg := range s.D.Segments {
			a := seg.Args
			switch seg.Op {
			case 'M':
				dc.MoveTo(a[0], a[1])
			case 'L':
				dc.LineTo(a[0], a[1])
			case 'Q':
				dc.QuadraticTo(a[0], a[1], a[2], a[3])
			case 'C':
				dc.CubicTo(a[0], a[1], a[2], a[3], a[4], a[5])
			case 'Z':
				dc.ClosePath()
			}
		}
	}}, nil
}

// arcPoints gives xs and ys followed by the points of an arc of an ellipse,
// from angle a0 to a1 in degrees, a point every 2 pixels or so, 8 to 10,000
// (T-2). gg's own DrawEllipticalArc (v0.52.9) leaves its scale out of the
// path and draws a dot.
func arcPoints(x, y, rx, ry, a0, a1 float64, xs, ys []float64) ([]float64, []float64) {
	a0, a1 = radians(a0), radians(a1)
	n := min(10_000, max(8, int(math.Abs(a1-a0)*math.Max(rx, ry)/2)))
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		xs, ys = append(xs, x+rx*math.Cos(a)), append(ys, y+ry*math.Sin(a))
	}
	return xs, ys
}
