package color

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Color is a terminal color: none, one of the 16 basic colors, an entry of
// the 256-color palette, or a 24-bit RGB value.
//
// The zero value is [None]. Colors are comparable and can be map keys and
// constants. The numeric value is an implementation detail: store a color as
// text with [Color.String] and read it back with [Parse].
//
// Only the constants and functions of this package make valid colors. Any
// other bit pattern, such as Color(5), is invalid: every method treats it as
// None, and [Style.WithForeground], [Style.WithBackground] and
// [NewGradient] store None in its place. So two colors that print the same
// compare equal.
//
// The fmt-style methods (Print, Sprint, Fprint and their variants) use the
// color as foreground. For a background or attributes, build a [Style].
type Color uint64

// None is the absent color. A style with a None foreground or background
// leaves that part of the terminal's own colors alone.
const None Color = 0

// The 16 basic colors. A terminal draws them from its own palette, so they
// follow the user's terminal theme, and they are never converted to other
// colors.
const (
	Black Color = kindBasic | iota
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White
	BrightBlack
	BrightRed
	BrightGreen
	BrightYellow
	BrightBlue
	BrightMagenta
	BrightCyan
	BrightWhite
)

// ErrSyntax is the error [Parse], [ParseStyle] and [ParseLevel] wrap when
// they cannot read their input.
var ErrSyntax = errors.New("invalid syntax")

// Bit layout of a Color. Bits 0-23 hold the RGB value or the palette index,
// bits 24-25 the kind, bits 26-35 the 256-color fallback and bits 36-41 the
// 16-color fallback. A fallback has a 2-bit state (unset, set, none) in front
// of its value.
const (
	kindShift = 24
	kindMask  = Color(3) << kindShift
	kindBasic = Color(1) << kindShift
	kindIndex = Color(2) << kindShift
	kindRGB   = Color(3) << kindShift

	rgbMask   = Color(0xFFFFFF)
	basicMask = Color(15)

	fb256State = 26
	fb256Value = 28
	fb256Mask  = Color(0xFF)
	fb16State  = 36
	fb16Value  = 38
	fb16Mask   = Color(0xF)

	fbStateMask = Color(3)
	fbSet       = Color(1)
	fbNone      = Color(2)
)

var basicNames = [16]string{
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
	"brightblack", "brightred", "brightgreen", "brightyellow",
	"brightblue", "brightmagenta", "brightcyan", "brightwhite",
}

// RGB returns the 24-bit color with the given red, green and blue values.
// Terminals that cannot show it get the closest color they have, see
// [Color.Convert].
func RGB(r, g, b uint8) Color {
	return kindRGB | Color(r)<<16 | Color(g)<<8 | Color(b)
}

// Hex returns the 24-bit color 0xRRGGBB, so Hex(0x8B8CF9) is
// RGB(0x8B, 0x8C, 0xF9). Bits above the low 24 are ignored. To read a color
// from a string such as "#8b8cf9", use [Parse].
func Hex(rgb uint32) Color {
	return kindRGB | Color(rgb)&rgbMask
}

// Index returns entry n of the 256-color palette. Entries 0 to 15 are the
// basic colors, so Index(1) == Red.
func Index(n uint8) Color {
	if n < 16 {
		return kindBasic | Color(n)
	}

	return kindIndex | Color(n)
}

// Parse reads a color as a person writes it in a flag, a config file or an
// environment variable. The case of ASCII letters and surrounding spaces
// are ignored. It accepts:
//
//   - a hex value with 6 digits, with or without "#": "#8b8cf9", "8b8cf9"
//   - a hex value with 3 digits after "#": "#fff"
//   - the name of a basic color: "red", "brightblue", "bright-blue",
//     "bright_blue", and "gray" or "grey" for BrightBlack
//   - a palette index: "0" to "255"
//   - "none" or "default" for [None]
//
// Names come first, and three hex digits need the "#", so a mistyped name
// such as "bad" is an error and not a color. One to three decimal digits
// are always a palette index, so write "#111" for the hex color.
//
// Fallbacks for terminals with fewer colors follow after slashes, first the
// one for 256 colors, then the one for 16: "#8b8cf9/105/blue" is
// Hex(0x8B8CF9).With256(Index(105)).With16(Blue). A fallback can be left
// empty: "#8b8cf9//blue".
//
// Errors wrap [ErrSyntax].
func Parse(s string) (Color, error) {
	in := lowerASCII(strings.TrimSpace(s))

	parts := strings.Split(in, "/")
	if len(parts) > 3 {
		return None, fmt.Errorf("color: parse color %q: too many fallbacks: %w", s, ErrSyntax)
	}

	c, ok := parseOne(parts[0])
	if !ok {
		return None, fmt.Errorf("color: parse color %q: %w", s, ErrSyntax)
	}

	for i, p := range parts[1:] {
		if p == "" {
			continue
		}

		f, ok := parseOne(p)
		if !ok {
			return None, fmt.Errorf("color: parse color %q: %w", s, ErrSyntax)
		}

		if i == 0 {
			c = c.With256(f)
		} else {
			c = c.With16(f)
		}
	}

	return c, nil
}

// parseOne reads one color without fallbacks from trimmed, lowercase text.
func parseOne(s string) (Color, bool) {
	switch s {
	case "none", "default":
		return None, true
	case "":
		return None, false
	}

	if len(s) <= 3 && isDigits(s) {
		n, err := strconv.ParseUint(s, 10, 8)
		if err != nil {
			return None, false
		}

		return Index(uint8(n)), true
	}

	name := strings.NewReplacer("-", "", "_", "").Replace(s)
	if name == "gray" || name == "grey" {
		return BrightBlack, true
	}

	for i, n := range basicNames {
		if name == n {
			return kindBasic | Color(i), true
		}
	}

	h, hash := strings.CutPrefix(s, "#")
	if len(h) == 3 && hash {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}

	if len(h) != 6 || !isHex(h) {
		return None, false
	}

	v, err := strconv.ParseUint(h, 16, 24)
	if err != nil {
		return None, false
	}

	return kindRGB | Color(v), true
}

// valid reports whether c is a bit pattern that the functions of the
// package make.
func (c Color) valid() bool {
	switch c & kindMask {
	case kindBasic:
		return c&^(kindMask|basicMask) == 0
	case kindIndex:
		// Index makes entries 0 to 15 basic colors.
		return c&0xFF >= 16 &&
			c&^(kindMask|0xFF|fbStateMask<<fb16State|fb16Mask<<fb16Value) == 0 &&
			validFallback(c, fb16State, fb16Value, fb16Mask)

	case kindRGB:
		return c&^(kindMask|rgbMask|fbStateMask<<fb256State|fb256Mask<<fb256Value|fbStateMask<<fb16State|fb16Mask<<fb16Value) == 0 &&
			validFallback(c, fb256State, fb256Value, fb256Mask) && validFallback(c, fb16State, fb16Value, fb16Mask)

	default:
		return c == None
	}
}

// validFallback reports whether the fallback at the given bit positions is
// unset, none or set, with a value only when it is set.
func validFallback(c Color, state, value int, mask Color) bool {
	switch c >> state & fbStateMask {
	case fbSet:
		return true
	case 0, fbNone:
		return c>>value&mask == 0
	default:
		return false
	}
}

// normalize returns c if it is valid and None otherwise.
func (c Color) normalize() Color {
	if c.valid() {
		return c
	}

	return None
}

// lowerASCII returns s with the ASCII letters in lower case. Unlike
// strings.ToLower it leaves other letters alone, so that no Unicode letter,
// such as the Kelvin sign, turns into an ASCII one.
func lowerASCII(s string) string {
	b := []byte(s)

	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}

	return string(b)
}

func isDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return s != ""
}

// isHex reports whether s holds only hex digits. Letters count in both
// cases.
func isHex(s string) bool {
	for i := range len(s) {
		c := s[i] | 0x20 // lowercases letters and leaves digits alone
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}

	return true
}

// Level returns the lowest level that shows c without converting it:
// [LevelNone] for None, [Level16] for a basic color, [Level256] for a
// palette entry and [LevelTrueColor] for an RGB color.
func (c Color) Level() Level {
	c = c.normalize()

	switch c & kindMask {
	case kindBasic:
		return Level16
	case kindIndex:
		return Level256
	case kindRGB:
		return LevelTrueColor
	default:
		return LevelNone
	}
}

// RGB returns the red, green and blue values of c. Basic colors and palette
// entries report the xterm default palette, because the real values depend
// on the user's terminal theme. None reports 0, 0, 0.
func (c Color) RGB() (r, g, b uint8) {
	c = c.normalize()

	switch c & kindMask {
	case kindRGB:
		return uint8(c >> 16 & 0xFF), uint8(c >> 8 & 0xFF), uint8(c & 0xFF)
	case kindBasic:
		return paletteRGB(uint8(c & basicMask))
	case kindIndex:
		return paletteRGB(uint8(c & 0xFF))
	default:
		return 0, 0, 0
	}
}

// String returns c in the syntax [Parse] reads: "none", a basic color name,
// a palette index or "#rrggbb", followed by its fallbacks if it has any.
func (c Color) String() string {
	c = c.normalize()

	var s string

	switch c & kindMask {
	case kindBasic:
		return basicNames[c&basicMask]
	case kindIndex:
		s = strconv.FormatUint(uint64(c&0xFF), 10)
	case kindRGB:
		const digits = "0123456789abcdef"

		hex := [7]byte{'#'}
		for i := range 6 {
			hex[1+i] = digits[c>>(20-4*i)&0xF]
		}

		s = string(hex[:])

	default:
		return "none"
	}

	f256, has256 := c.fallback256()
	f16, has16 := c.fallback16()

	switch {
	case has256 && has16:
		return s + "/" + f256.String() + "/" + f16.String()
	case has256:
		return s + "/" + f256.String()
	case has16:
		return s + "//" + f16.String()
	}

	return s
}

// fallback256 returns the color set with With256. The color is None when
// the fallback is "no color".
func (c Color) fallback256() (f Color, ok bool) {
	if c&kindMask != kindRGB {
		return None, false
	}

	switch c >> fb256State & fbStateMask {
	case fbSet:
		return Index(uint8(c >> fb256Value & fb256Mask)), true
	case fbNone:
		return None, true
	default:
		return None, false
	}
}

// fallback16 returns the color set with With16. The color is None when the
// fallback is "no color".
func (c Color) fallback16() (f Color, ok bool) {
	if k := c & kindMask; k != kindRGB && k != kindIndex {
		return None, false
	}

	switch c >> fb16State & fbStateMask {
	case fbSet:
		return kindBasic | c>>fb16Value&fb16Mask, true
	case fbNone:
		return None, true
	default:
		return None, false
	}
}

// With256 returns c with fallback as the color to use on terminals that
// show 256 colors, in place of the automatic conversion. A None fallback
// leaves the text uncolored at that level. An RGB fallback is converted to
// the palette first.
//
// Only RGB colors are ever converted to 256 colors, so With256 returns
// every other color unchanged.
func (c Color) With256(fallback Color) Color {
	c = c.normalize()

	if c&kindMask != kindRGB {
		return c
	}

	c &^= fbStateMask<<fb256State | fb256Mask<<fb256Value

	f := fallback.Convert(Level256)
	if f == None {
		return c | fbNone<<fb256State
	}

	// A basic color keeps its number in the low four bits and a palette
	// entry in the low eight, so the low byte is the palette index of both.
	return c | fbSet<<fb256State | (f&fb256Mask)<<fb256Value
}

// With16 returns c with fallback as the color to use on terminals that show
// 16 colors, in place of the automatic conversion. A None fallback leaves
// the text uncolored at that level. A fallback that is not a basic color is
// converted to one first.
//
// Basic colors are never converted, so With16 returns them, and None,
// unchanged.
func (c Color) With16(fallback Color) Color {
	c = c.normalize()

	if k := c & kindMask; k != kindRGB && k != kindIndex {
		return c
	}

	c &^= fbStateMask<<fb16State | fb16Mask<<fb16Value

	f := fallback.Convert(Level16)
	if f == None {
		return c | fbNone<<fb16State
	}

	return c | fbSet<<fb16State | (f&basicMask)<<fb16Value
}

// Convert returns the color a terminal at level l shows for c.
//
// At [LevelTrueColor] that is c itself. At [Level256] an RGB color becomes
// its With256 fallback or, without one, the closest entry of the palette's
// color cube and gray ramp. At [Level16] RGB colors and palette entries
// become their With16 fallback or, without one, the basic color of the same
// hue and brightness. Basic colors stay as they are at every color level.
// At [LevelMono] and [LevelNone] the result is None.
//
// Convert always starts from c. Converting to 256 colors first and to 16
// afterwards can give a different color than converting to 16 directly.
func (c Color) Convert(l Level) Color {
	c = c.normalize()

	kind := c & kindMask

	switch {
	case l <= LevelMono || kind == 0:
		return None
	case kind == kindBasic:
		return c & (kindMask | basicMask)
	case l >= LevelTrueColor:
		return c
	case l == Level256:
		if kind == kindIndex {
			return c
		}

		if f, ok := c.fallback256(); ok {
			return f
		}

		return Index(rgbTo256(c.RGB()))

	default:
		if f, ok := c.fallback16(); ok {
			return f
		}

		return kindBasic | Color(rgbTo16(c.RGB()))
	}
}
