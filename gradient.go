package color

import "slices"

// Gradient is a color scale through two or more stops, spaced evenly. The
// zero value has no stops and yields None everywhere.
//
// Colors between two stops are blended as [Color.Mix] does.
type Gradient struct {
	stops []Color
}

// NewGradient returns a gradient through the given stops, in order. None
// stops and invalid colors are skipped. With a single stop the gradient is
// that color everywhere.
func NewGradient(stops ...Color) Gradient {
	stops = slices.DeleteFunc(slices.Clone(stops), func(c Color) bool { return c.normalize() == None })

	return Gradient{stops: stops}
}

// At returns the color at position t, where 0 is the first stop and 1 the
// last. Values outside that range are clamped. A position that lands on a
// stop returns the stop itself, with its fallbacks. Every other color is a
// plain RGB color.
func (g Gradient) At(t float64) Color {
	switch n := len(g.stops); {
	case n == 0:
		return None
	case n == 1 || !(t > 0):
		return g.stops[0]
	case t >= 1:
		return g.stops[n-1]
	default:
		// The conversion keeps the compiler from fusing the product into
		// the subtraction below, see colorspace.go.
		pos := float64(t * float64(n-1))
		i := int(pos)

		return g.stops[i].Mix(g.stops[i+1], pos-float64(i))
	}
}

// Colors returns n colors spread evenly over the gradient, from the first
// stop to the last: one per cell of a bar that is n cells wide. For n == 1
// it returns the first stop, for n <= 0 nil.
func (g Gradient) Colors(n int) []Color {
	if n <= 0 {
		return nil
	}

	colors := make([]Color, n)
	for i := range colors {
		if n == 1 {
			colors[i] = g.At(0)
		} else {
			colors[i] = g.At(float64(i) / float64(n-1))
		}
	}

	return colors
}

// Adaptive is a pair of colors for the same purpose, one for light
// terminal backgrounds and one for dark ones. The zero value is None for
// both.
//
// The fields are exported, unlike those of [Style], so that a pair is
// written with their names: Adaptive{Light: a, Dark: b} cannot swap the two
// colors by accident, which a constructor with two Color parameters can.
type Adaptive struct {
	Light Color // used on a light background
	Dark  Color // used on a dark background
}

// Pick returns a.Dark if dark is true and a.Light otherwise. Pass the
// result of [Color.IsDark] for the terminal background:
//
//	bg, err := color.QueryBackground(os.Stdin, os.Stdout, 100*time.Millisecond)
//	accent := pair.Pick(err != nil || bg.IsDark())
func (a Adaptive) Pick(dark bool) Color {
	if dark {
		return a.Dark
	}

	return a.Light
}
