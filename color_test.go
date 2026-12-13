package color

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	iris := Hex(0x8B8CF9)

	tests := []struct {
		in   string
		want Color
		text string // want.String()
	}{
		{"#8b8cf9", iris, "#8b8cf9"},
		{"8B8CF9", iris, "#8b8cf9"},
		{"#8B8Cf9", iris, "#8b8cf9"},
		{"#fff", Hex(0xFFFFFF), "#ffffff"},
		{"#BAD", Hex(0xBBAADD), "#bbaadd"},
		{"bad0ff", Hex(0xBAD0FF), "#bad0ff"},
		{"#1a2", Hex(0x11AA22), "#11aa22"},
		{"111", Index(111), "111"},
		{"#111", Hex(0x111111), "#111111"},
		{"111111", Hex(0x111111), "#111111"},
		{"0", Black, "black"},
		{"007", White, "white"},
		{"15", BrightWhite, "brightwhite"},
		{"16", Index(16), "16"},
		{"255", Index(255), "255"},
		{"red", Red, "red"},
		{"RED", Red, "red"},
		{" red\t", Red, "red"},
		{"Bright-Blue", BrightBlue, "brightblue"},
		{"bright_white", BrightWhite, "brightwhite"},
		{"brightBlue", BrightBlue, "brightblue"},
		{"gray", BrightBlack, "brightblack"},
		{"grey", BrightBlack, "brightblack"},
		{"none", None, "none"},
		{"default", None, "none"},
		{"#8b8cf9/105/blue", iris.With256(Index(105)).With16(Blue), "#8b8cf9/105/blue"},
		{"#8b8cf9//blue", iris.With16(Blue), "#8b8cf9//blue"},
		{"#8b8cf9/105", iris.With256(Index(105)), "#8b8cf9/105"},
		{"#8b8cf9/105/", iris.With256(Index(105)), "#8b8cf9/105"},
		{"#8b8cf9//", iris, "#8b8cf9"},
		{"#8b8cf9/none", iris.With256(None), "#8b8cf9/none"},
		{"#8b8cf9/none/none", iris.With256(None).With16(None), "#8b8cf9/none/none"},
		{"#8b8cf9/#5f5fff/#0000aa", iris.With256(Index(63)).With16(Blue), "#8b8cf9/63/blue"},
		{"#8b8cf9/red", iris.With256(Red), "#8b8cf9/red"},
		{"200//red", Index(200).With16(Red), "200//red"},
		{"200/17/red", Index(200).With16(Red), "200//red"},
		{"red/1/2", Red, "red"},
		{"none/1/2", None, "none"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := Parse(tt.in)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v; want nil", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("Parse(%q) = %v; want %v", tt.in, got, tt.want)
			}

			if s := got.String(); s != tt.text {
				t.Errorf("Parse(%q).String() = %q; want %q", tt.in, s, tt.text)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []string{
		"", " ", "256", "999", "0000", "00000", "#12", "#1234", "#12345", "#1234567",
		"#ggg", "purple", "bright blue", "bright", "-1", "+1", "0x10", "1.5",
		"#fff/1/2/3", "#fff/x", "#fff//x", "/", "/red", "//", "#", "##fff",
		"rgb(1,2,3)", "réd", "\x00",
		// Three hex digits need the #, so that a mistyped name is no color.
		"fff", "bad", "ace", "1e3", "FED", "#fff/bee",
		// Only ASCII letters are folded: this is "black" with a Kelvin sign.
		"blac\u212a", "\u212a",
	}

	for _, in := range tests {
		t.Run(in, func(t *testing.T) {
			got, err := Parse(in)
			if !errors.Is(err, ErrSyntax) {
				t.Errorf("Parse(%q) error = %v; want ErrSyntax", in, err)
			}

			if got != None {
				t.Errorf("Parse(%q) = %v; want none", in, got)
			}
		})
	}
}

func TestParseErrorText(t *testing.T) {
	tests := []struct{ in, want string }{
		{"purple", `color: parse color "purple": invalid syntax`},
		{"a/b/c/d", `color: parse color "a/b/c/d": too many fallbacks: invalid syntax`},
		{"#fff/x", `color: parse color "#fff/x": invalid syntax`},
	}

	for _, tt := range tests {
		_, err := Parse(tt.in)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Parse(%q) error = %v; want %s", tt.in, err, tt.want)
		}
	}
}

// randomColor returns a color as the constructors and the With methods make
// them.
func randomColor(r *rand.Rand) Color {
	var c Color

	switch r.IntN(8) {
	case 0:
		return None
	case 1:
		return Index(uint8(r.Uint32() & 0xF))
	case 2:
		c = Index(uint8(r.Uint32() & 0xFF))
	default:
		c = Hex(r.Uint32())
	}

	fallback := func() Color {
		switch r.IntN(4) {
		case 0:
			return None
		case 1:
			return Hex(r.Uint32())
		default:
			return Index(uint8(r.Uint32() & 0xFF))
		}
	}

	if r.IntN(2) == 0 {
		c = c.With256(fallback())
	}

	if r.IntN(2) == 0 {
		c = c.With16(fallback())
	}

	return c
}

func TestColorStringRoundTrip(t *testing.T) {
	check := func(c Color) {
		t.Helper()

		got, err := Parse(c.String())
		if err != nil || got != c {
			t.Errorf("Parse(%q) = %v, %v; want %v, nil", c.String(), got, err, c)
		}
	}

	check(None)

	for n := range 256 {
		check(Index(uint8(n)))
	}

	r := newRand(1)
	for range 10000 {
		check(randomColor(r))
	}
}

func TestConstructors(t *testing.T) {
	basics := [16]Color{
		Black, Red, Green, Yellow, Blue, Magenta, Cyan, White,
		BrightBlack, BrightRed, BrightGreen, BrightYellow,
		BrightBlue, BrightMagenta, BrightCyan, BrightWhite,
	}

	for n, want := range basics {
		if got := Index(uint8(n)); got != want {
			t.Errorf("Index(%d) = %v; want %v", n, got, want)
		}

		if want.String() != basicNames[n] {
			t.Errorf("Index(%d).String() = %q; want %q", n, want.String(), basicNames[n])
		}
	}

	if got, want := Hex(0xFF8B8CF9), RGB(0x8B, 0x8C, 0xF9); got != want {
		t.Errorf("Hex(0xFF8B8CF9) = %v; want %v", got, want)
	}

	if r, g, b := Hex(0x8B8CF9).RGB(); r != 0x8B || g != 0x8C || b != 0xF9 {
		t.Errorf("Hex(0x8B8CF9).RGB() = %d, %d, %d; want 139, 140, 249", r, g, b)
	}

	var zero Color
	if zero != None {
		t.Errorf("zero Color = %v; want none", zero)
	}
}

func TestColorRGB(t *testing.T) {
	tests := []struct {
		c       Color
		r, g, b uint8
	}{
		{None, 0, 0, 0},
		{Black, 0, 0, 0},
		{Red, 205, 0, 0},
		{Blue, 0, 0, 238},
		{White, 229, 229, 229},
		{BrightBlack, 127, 127, 127},
		{BrightBlue, 92, 92, 255},
		{Index(16), 0, 0, 0},
		{Index(21), 0, 0, 255},
		{Index(105), 135, 135, 255},
		{Index(208), 255, 135, 0},
		{Index(231), 255, 255, 255},
		{Index(232), 8, 8, 8},
		{Index(255), 238, 238, 238},
		{RGB(1, 2, 3), 1, 2, 3},
		{Hex(0x8B8CF9).With256(Index(105)).With16(Blue), 0x8B, 0x8C, 0xF9},
	}

	for _, tt := range tests {
		if r, g, b := tt.c.RGB(); r != tt.r || g != tt.g || b != tt.b {
			t.Errorf("%v.RGB() = %d, %d, %d; want %d, %d, %d", tt.c, r, g, b, tt.r, tt.g, tt.b)
		}
	}
}

func TestColorLevel(t *testing.T) {
	tests := []struct {
		c    Color
		want Level
	}{
		{None, LevelNone},
		{Red, Level16},
		{Index(15), Level16},
		{Index(16), Level256},
		{Hex(0), LevelTrueColor},
		{Hex(0x8B8CF9).With256(None).With16(None), LevelTrueColor},
	}

	for _, tt := range tests {
		if got := tt.c.Level(); got != tt.want {
			t.Errorf("%v.Level() = %v; want %v", tt.c, got, tt.want)
		}
	}
}

func TestLevelString(t *testing.T) {
	tests := []struct {
		l    Level
		want string
	}{
		{LevelNone, "none"},
		{LevelMono, "mono"},
		{Level16, "16"},
		{Level256, "256"},
		{LevelTrueColor, "truecolor"},
		{Level(9), "Level(9)"},
	}

	for _, tt := range tests {
		if got := tt.l.String(); got != tt.want {
			t.Errorf("Level(%d).String() = %q; want %q", tt.l, got, tt.want)
		}
	}

	var zero Level
	if zero != LevelNone {
		t.Errorf("zero Level = %v; want none", zero)
	}
}

func TestColorAnyValue(t *testing.T) {
	r := newRand(2)

	for i := range 20000 {
		c := Color(r.Uint64())
		if i%4 == 0 {
			c &= 1<<42 - 1 // only bits the layout uses
		}

		c.RGB()
		c.IsDark()
		c.Mix(Red, 0.5)

		_ = c.Level().String()
		_ = c.String()

		for l := LevelNone; l <= LevelTrueColor+1; l++ {
			got := c.Convert(l)
			if again := got.Convert(l); again != got {
				t.Fatalf("Color(%#x).Convert(%v) = %#x, and converted again %#x; want the same", uint64(c), l, uint64(got), uint64(again))
			}
		}

		c.With256(Color(r.Uint64())).With16(Color(r.Uint64()))
	}
}

func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"", "red", "Bright-Blue", "bright_white", "gray", "none", "default",
		"0", "007", "255", "256", "111", "#111", "111111", "#8b8cf9", "8B8CF9", "#fff",
		"#8b8cf9/105/blue", "#8b8cf9//blue", "#8b8cf9/none", "#8b8cf9/#5f5fff/#0000aa",
		"200//red", "red/1/2", "#fff/1/2/3", "#fff/x", " red ", "#ggg", "0x10", "-1",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		c, err := Parse(s)
		if err != nil {
			if !errors.Is(err, ErrSyntax) || c != None {
				t.Fatalf("Parse(%q) = %v, %v; want none and an error that wraps ErrSyntax", s, c, err)
			}

			return
		}

		// What Parse accepts, String writes in a form Parse reads back.
		if back, err := Parse(c.String()); err != nil || back != c {
			t.Fatalf("Parse(%q) = %v, and Parse(%q) = %v, %v; want the same color", s, c, c.String(), back, err)
		}

		for l := LevelNone; l <= LevelTrueColor; l++ {
			if got := c.Convert(l); got.Level() > l {
				t.Fatalf("Parse(%q).Convert(%v) = %v, a color of level %v; want at most %v", s, l, got, got.Level(), l)
			}
		}
	})
}

// TestInvalidColor checks that a bit pattern no function of the package
// makes behaves as None everywhere and turns into None where it is stored.
func TestInvalidColor(t *testing.T) {
	invalid := []struct {
		name string
		c    Color
	}{
		{"no kind", Color(5)},
		{"basic with high bits", kindBasic | 1<<20},
		{"palette entry below 16", kindIndex | 5},
		{"palette entry with a 256 fallback", kindIndex | 200 | fbSet<<fb256State},
		{"unknown fallback state", kindRGB | 3<<fb256State},
		{"value under a none fallback", kindRGB | fbNone<<fb256State | 7<<fb256Value},
		{"value under an unset fallback", kindIndex | 200 | 3<<fb16Value},
		{"bit above the layout", Hex(0x123456) | 1<<50},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			c := tt.c

			if s := c.String(); s != "none" {
				t.Errorf("String() = %q; want none", s)
			}

			if l := c.Level(); l != LevelNone {
				t.Errorf("Level() = %v; want none", l)
			}

			if r, g, b := c.RGB(); r|g|b != 0 {
				t.Errorf("RGB() = %d, %d, %d; want 0, 0, 0", r, g, b)
			}

			for l := LevelNone; l <= LevelTrueColor; l++ {
				if got := c.Convert(l); got != None {
					t.Errorf("Convert(%v) = %#x; want none", l, uint64(got))
				}
			}

			if got := c.With256(Red).With16(Red); got != None {
				t.Errorf("With256(red).With16(red) = %#x; want none", uint64(got))
			}

			if got := c.Mix(Blue, 0); got != Blue {
				t.Errorf("Mix(blue, 0) = %v; want blue", got)
			}

			if got := Blue.Mix(c, 1); got != Blue {
				t.Errorf("Blue.Mix(c, 1) = %v; want blue", got)
			}

			if !c.IsDark() {
				t.Error("IsDark() = false; want true, as for none")
			}

			if got := NewStyle().WithForeground(c).WithBackground(c); got != NewStyle() {
				t.Errorf("NewStyle().WithForeground(c).WithBackground(c) = %#v; want the zero Style", got)
			}

			if got := NewGradient(c, Red).Colors(3); !slices.Equal(got, []Color{Red, Red, Red}) {
				t.Errorf("NewGradient(c, red).Colors(3) = %v; want [red red red]", got)
			}
		})
	}
}

// TestColorAnyValueStored checks that what a Style stores of any bit
// pattern is a color that String and Parse carry over unchanged, so colors
// that print the same compare equal.
func TestColorAnyValueStored(t *testing.T) {
	r := newRand(7)

	for i := range 50000 {
		c := Color(r.Uint64())
		if i%2 == 0 {
			c &= 1<<42 - 1 // only bits the layout uses
		}

		stored := NewStyle().WithForeground(c).Foreground()
		if stored != None && stored != c {
			t.Fatalf("WithForeground(%#x) stores %#x; want the color itself or none", uint64(c), uint64(stored))
		}

		if back, err := Parse(stored.String()); err != nil || back != stored {
			t.Fatalf("WithForeground(%#x) stores %v, which parses back to %#x, %v; want the same color", uint64(c), stored, uint64(back), err)
		}
	}

	// Every color that the package makes is stored unchanged.
	for range 50000 {
		c := randomColor(r)
		if stored := NewStyle().WithBackground(c).Background(); stored != c {
			t.Fatalf("WithBackground(%v) stores %#x; want %#x", c, uint64(stored), uint64(c))
		}
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in   string
		want Level
	}{
		{"none", LevelNone},
		{"mono", LevelMono},
		{"16", Level16},
		{"256", Level256},
		{"truecolor", LevelTrueColor},
		{"24bit", LevelTrueColor},
		{" TrueColor\n", LevelTrueColor},
		{"MONO", LevelMono},
	}

	for _, tt := range tests {
		if got, err := ParseLevel(tt.in); got != tt.want || err != nil {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v, nil", tt.in, got, err, tt.want)
		}
	}

	for l := LevelNone; l <= LevelTrueColor; l++ {
		if got, err := ParseLevel(l.String()); got != l || err != nil {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v, nil", l.String(), got, err, l)
		}
	}

	// The values of a --color flag say whether to color, not how much.
	for _, in := range []string{"", "never", "always", "auto", "Level(9)", "8", "true color", "1", "K"} {
		got, err := ParseLevel(in)
		if !errors.Is(err, ErrSyntax) || got != LevelNone {
			t.Errorf("ParseLevel(%q) = %v, %v; want none and an error that wraps ErrSyntax", in, got, err)
		}
	}

	if _, err := ParseLevel("always"); err == nil || err.Error() != `color: parse level "always": invalid syntax` {
		t.Errorf("ParseLevel(\"always\") error = %v; want the input in the text", err)
	}
}
