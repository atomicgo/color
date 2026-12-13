package color

import "math"

// The blending math gives the same bits on every architecture. It uses only
// operations that IEEE 754 rounds exactly (+, -, *, / and math.Sqrt), where
// math.Pow and math.Cbrt promise no bit-identical results across
// architectures. Every product that feeds a sum or a difference is wrapped
// in float64(...), which forbids the compiler to fuse both into one
// instruction with a single rounding, as it otherwise does on arm64.

// Mix returns the color at position t on the way from c to other: c for
// t <= 0, other for t >= 1, and a blend in between. Colors are blended in
// the Oklab color space, which keeps the steps of a gradient visually even.
// A blend is always a plain RGB color without fallbacks, and the same on
// every platform.
//
// If one of the two colors is None, Mix returns the other one.
func (c Color) Mix(other Color, t float64) Color {
	c, other = c.normalize(), other.normalize()

	switch {
	case c&kindMask == 0:
		return other
	case other&kindMask == 0:
		return c
	case !(t > 0): // also catches NaN
		return c
	case t >= 1:
		return other
	}

	l1, a1, b1 := toOklab(c.RGB())
	l2, a2, b2 := toOklab(other.RGB())

	return RGB(fromOklab(
		l1+float64((l2-l1)*t),
		a1+float64((a2-a1)*t),
		b1+float64((b2-b1)*t),
	))
}

// IsDark reports whether c is a dark color: whether light text on it reads
// better than dark text. Pass it the result of [QueryBackground] to choose
// between a dark and a light palette.
//
// RGB colors and palette entries above 15 are dark below half lightness
// (CIE L* 50). Basic colors follow the terminal convention that 0 to 6 and 8
// are dark and the rest light, because their real values are unknown. None
// is dark, like most terminal backgrounds.
func (c Color) IsDark() bool {
	c = c.normalize()

	switch c & kindMask {
	case kindBasic:
		n := c & basicMask

		return n <= 6 || n == 8

	case kindIndex, kindRGB:
		r, g, b := c.RGB()

		return luminance(r, g, b) < darkLuminance

	default:
		return true
	}
}

// darkLuminance is the relative luminance of CIE L* 50.
const darkLuminance = 0.18418651851244416

// luminance returns the relative luminance of an sRGB color, from 0 for
// black to 1 for white.
func luminance(r, g, b uint8) float64 {
	return float64(0.2126*linear(r)) + float64(0.7152*linear(g)) + float64(0.0722*linear(b))
}

// linear returns the linear-light value of an sRGB channel.
func linear(v uint8) float64 {
	f := float64(v) / 255
	if f <= 0.04045 {
		return f / 12.92
	}

	// u^2.4 as (u * u^(1/5))^2.
	u := (f + 0.055) / 1.055
	p := u * root5(u)

	return p * p
}

// encode returns the sRGB channel of a linear-light value, clamped to the
// range of a channel.
func encode(f float64) uint8 {
	if f <= 0.0031308 {
		f *= 12.92
	} else {
		// f^(1/2.4) as the 12th root of f^5.
		f2 := f * f
		f = float64(1.055*math.Sqrt(math.Sqrt(cbrt(f2*f2*f)))) - 0.055
	}

	return uint8(min(max(math.Round(f*255), 0), 255))
}

// cbrt returns the cube root of x, and 0 for x <= 0.
func cbrt(x float64) float64 {
	if !(x > 0) {
		return 0
	}

	// Newton's method from a power of two above the root. From there every
	// step goes down until rounding stops it.
	_, exp := math.Frexp(x)
	y := math.Ldexp(1, (exp+2)/3)

	for {
		next := (y + y + x/(y*y)) / 3
		if !(next < y) {
			return y
		}

		y = next
	}
}

// root5 returns the fifth root of x, and 0 for x <= 0.
func root5(x float64) float64 {
	if !(x > 0) {
		return 0
	}

	// Newton's method, started above the root as in cbrt.
	_, exp := math.Frexp(x)
	y := math.Ldexp(1, (exp+4)/5)

	for {
		y2 := y * y

		next := (float64(4*y) + x/(y2*y2)) / 5
		if !(next < y) {
			return y
		}

		y = next
	}
}

// toOklab converts an sRGB color to Oklab, with the matrices of Björn
// Ottosson's reference (https://bottosson.github.io/posts/oklab/).
func toOklab(r, g, b uint8) (l, a, bb float64) {
	lr, lg, lb := linear(r), linear(g), linear(b)

	x := cbrt(float64(0.4122214708*lr) + float64(0.5363325363*lg) + float64(0.0514459929*lb))
	y := cbrt(float64(0.2119034982*lr) + float64(0.6806995451*lg) + float64(0.1073969566*lb))
	z := cbrt(float64(0.0883024619*lr) + float64(0.2817188376*lg) + float64(0.6299787005*lb))

	return float64(0.2104542553*x) + float64(0.7936177850*y) - float64(0.0040720468*z),
		float64(1.9779984951*x) - float64(2.4285922050*y) + float64(0.4505937099*z),
		float64(0.0259040371*x) + float64(0.7827717662*y) - float64(0.8086757660*z)
}

// fromOklab converts an Oklab color to sRGB. Colors outside the sRGB gamut
// are clamped per channel.
func fromOklab(l, a, b float64) (r, g, bb uint8) {
	x := l + float64(0.3963377774*a) + float64(0.2158037573*b)
	y := l - float64(0.1055613458*a) - float64(0.0638541728*b)
	z := l - float64(0.0894841775*a) - float64(1.2914855480*b)

	x, y, z = x*x*x, y*y*y, z*z*z

	return encode(float64(4.0767416621*x) - float64(3.3077115913*y) + float64(0.2309699292*z)),
		encode(float64(-1.2684380046*x) + float64(2.6097574011*y) - float64(0.3413193965*z)),
		encode(float64(-0.0041960863*x) - float64(0.7034186147*y) + float64(1.7076147010*z))
}
