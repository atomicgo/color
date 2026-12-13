package color

import "testing"

func TestConvert(t *testing.T) {
	tests := []struct {
		name        string
		c           Color
		at256, at16 Color
	}{
		// The palette PTerm uses, then common web colors.
		{"iris", Hex(0x8B8CF9), Index(105), BrightBlue},
		{"teal", Hex(0x4FD6C8), Index(80), BrightCyan},
		{"mint", Hex(0x7EE08A), Index(114), BrightGreen},
		{"amber", Hex(0xF2B65A), Index(215), BrightYellow},
		{"rose", Hex(0xFF7A85), Index(210), BrightRed},
		{"azure", Hex(0x6FB1FF), Index(75), BrightBlue},
		{"lilac", Hex(0xC4A7F7), Index(183), BrightMagenta},
		{"slate", Hex(0x98A0B3), Index(248), BrightBlack},
		{"ash", Hex(0x6C7387), Index(243), BrightBlack},
		{"ink", Hex(0x454B5E), Index(239), BrightBlack},
		{"abyss", Hex(0x0C0E16), Index(233), Black},
		{"orange", Hex(0xFF8000), Index(208), BrightYellow},
		{"navy", Hex(0x000080), Index(18), Blue},
		{"pink", Hex(0xFF69B4), Index(205), BrightMagenta},
		{"olive", Hex(0x808000), Index(100), Yellow},
		{"white", Hex(0xFFFFFF), Index(231), BrightWhite},
		{"black", Hex(0x000000), Index(16), Black},
		{"mid gray", Hex(0x808080), Index(244), BrightBlack},

		{"palette 208", Index(208), Index(208), BrightYellow},
		{"palette 244", Index(244), Index(244), BrightBlack},
		{"palette 21", Index(21), Index(21), BrightBlue},
		{"basic", Red, Red, Red},
		{"bright basic", BrightCyan, BrightCyan, BrightCyan},
		{"none", None, None, None},

		{"fallbacks", Hex(0x8B8CF9).With256(Index(99)).With16(Magenta), Index(99), Magenta},
		{"256 fallback only", Hex(0x8B8CF9).With256(Index(99)), Index(99), BrightBlue},
		{"16 fallback only", Hex(0x8B8CF9).With16(Magenta), Index(105), Magenta},
		{"none fallbacks", Hex(0x8B8CF9).With256(None).With16(None), None, None},
		{"basic 256 fallback", Hex(0x8B8CF9).With256(Blue), Blue, BrightBlue},
		{"rgb fallbacks", Hex(0x8B8CF9).With256(Hex(0xFF0000)).With16(Hex(0x00FF00)), Index(196), BrightGreen},
		{"palette 16 fallback", Hex(0x8B8CF9).With16(Index(196)), Index(105), BrightRed},
		{"palette with fallback", Index(208).With16(Red), Index(208).With16(Red), Red},
		{"last fallback wins", Hex(0x8B8CF9).With16(Red).With16(Green), Index(105), Green},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			levels := []struct {
				l    Level
				want Color
			}{
				{LevelTrueColor, tt.c},
				{Level256, tt.at256},
				{Level16, tt.at16},
				{LevelMono, None},
				{LevelNone, None},
			}

			for _, lv := range levels {
				got := tt.c.Convert(lv.l)
				if got != lv.want {
					t.Errorf("%v.Convert(%v) = %v; want %v", tt.c, lv.l, got, lv.want)
				}

				if again := got.Convert(lv.l); again != got {
					t.Errorf("%v.Convert(%v) twice = %v; want %v", tt.c, lv.l, again, got)
				}
			}
		})
	}
}

// TestConvert16Borders pins the borders of the hue mapping.
func TestConvert16Borders(t *testing.T) {
	tests := []struct {
		rgb  uint32
		want Color
	}{
		{0xFF5500, BrightYellow}, {0xFF5400, BrightRed},
		{0xFF0000, BrightRed}, {0xFFFF00, BrightYellow}, {0x00FF00, BrightGreen},
		{0x00FFFF, BrightCyan}, {0x0000FF, BrightBlue}, {0xFF00FF, BrightMagenta},
		{0xAFFF00, BrightYellow}, {0xAEFF00, BrightGreen},
		{0x00FFA9, BrightGreen}, {0x00FFAA, BrightCyan},
		{0x00AFFF, BrightCyan}, {0x00AEFF, BrightBlue},
		{0x3F00FF, BrightBlue}, {0x4000FF, BrightMagenta},
		{0xFF006F, BrightMagenta}, {0xFF006E, BrightRed},
		{0x2F0000, Black}, {0x300000, Red},
		{0xF60000, Red}, {0xF70000, BrightRed},
		{0x3F3F3F, Black}, {0x404040, BrightBlack},
		{0xB1B1B1, BrightBlack}, {0xB2B2B2, White},
		{0xF1F1F1, White}, {0xF2F2F2, BrightWhite},
	}

	for _, tt := range tests {
		if got := Hex(tt.rgb).Convert(Level16); got != tt.want {
			t.Errorf("Hex(%#06x).Convert(16) = %v; want %v", tt.rgb, got, tt.want)
		}
	}
}

func TestConvertPaletteProperties(t *testing.T) {
	// A terminal with the xterm palette shows every basic color as itself.
	for n := range 16 {
		r, g, b := paletteRGB(uint8(n))
		if got := rgbTo16(r, g, b); int(got) != n {
			t.Errorf("rgbTo16(%d, %d, %d) = %d; want %d", r, g, b, got, n)
		}
	}

	// The exact value of a palette entry maps to an entry with that value.
	// Entries of the cube and the gray ramp can share a value.
	for n := 16; n < 256; n++ {
		r, g, b := paletteRGB(uint8(n))

		got := rgbTo256(r, g, b)
		if r2, g2, b2 := paletteRGB(got); r != r2 || g != g2 || b != b2 {
			t.Errorf("rgbTo256(%d, %d, %d) = %d with value %d, %d, %d; want the same value", r, g, b, got, r2, g2, b2)
		}
	}

	// rgbTo256 never picks a basic color, whose value depends on the theme.
	rnd := newRand(3)
	for range 20000 {
		c := Hex(rnd.Uint32())
		if got := c.Convert(Level256); got.Level() != Level256 {
			t.Fatalf("%v.Convert(256) = %v; want a palette entry above 15", c, got)
		}

		if got := c.Convert(Level16); got.Level() != Level16 {
			t.Fatalf("%v.Convert(16) = %v; want a basic color", c, got)
		}
	}
}

func TestRGBTo256(t *testing.T) {
	tests := []struct {
		r, g, b uint8
		want    uint8
	}{
		{0, 0, 0, 16},
		{255, 255, 255, 231},
		{95, 135, 175, 67},
		{1, 1, 1, 16},
		{8, 8, 8, 232},
		{18, 18, 18, 233},
		{128, 128, 128, 244},
		{238, 238, 238, 255},
		{250, 250, 250, 231},
		{255, 0, 0, 196},
		{47, 47, 47, 236},
		{48, 48, 48, 236},
	}

	for _, tt := range tests {
		if got := rgbTo256(tt.r, tt.g, tt.b); got != tt.want {
			t.Errorf("rgbTo256(%d, %d, %d) = %d; want %d", tt.r, tt.g, tt.b, got, tt.want)
		}
	}
}

func TestWithFallbackNoOps(t *testing.T) {
	for _, c := range []Color{None, Red, BrightWhite, Index(200)} {
		if got := c.With256(Blue); got != c {
			t.Errorf("%v.With256(blue) = %v; want it unchanged", c, got)
		}
	}

	for _, c := range []Color{None, Red, BrightWhite} {
		if got := c.With16(Blue); got != c {
			t.Errorf("%v.With16(blue) = %v; want it unchanged", c, got)
		}
	}

	// Setting a fallback again replaces it, and the other one stays.
	c := Hex(0x8B8CF9).With256(Index(99)).With16(Red)
	if got, want := c.With256(Index(105)), Hex(0x8B8CF9).With256(Index(105)).With16(Red); got != want {
		t.Errorf("%v.With256(105) = %v; want %v", c, got, want)
	}

	// Fallbacks do not change the color itself.
	if r, g, b := c.RGB(); r != 0x8B || g != 0x8C || b != 0xF9 {
		t.Errorf("%v.RGB() = %d, %d, %d; want 139, 140, 249", c, r, g, b)
	}
}
