package color

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"runtime"
	"testing"
)

func TestMix(t *testing.T) {
	tuned := Hex(0x8B8CF9).With256(Index(105)).With16(Blue)
	nan := math.NaN()

	tests := []struct {
		name string
		a, b Color
		t    float64
		want Color
	}{
		{"red to green", Hex(0xFF0000), Hex(0x00FF00), 0.5, Hex(0xD0A800)},
		{"black to white", Hex(0x000000), Hex(0xFFFFFF), 0.5, Hex(0x636363)},
		{"iris to teal", Hex(0x8B8CF9), Hex(0x4FD6C8), 0.5, Hex(0x75B3E2)},
		{"blue to yellow", Hex(0x0000FF), Hex(0xFFFF00), 0.25, Hex(0x1D77E7)},
		{"basic colors", Red, Blue, 0.5, Hex(0x734791)},
		{"palette entries", Index(196), Index(21), 0.5, Hex(0x8C53A2)},
		{"same color", Hex(0x8B8CF9), Hex(0x8B8CF9), 0.3, Hex(0x8B8CF9)},
		{"fallbacks are dropped", tuned, tuned, 0.5, Hex(0x8B8CF9)},
		{"t = 0", tuned, Red, 0, tuned},
		{"t < 0", tuned, Red, -1, tuned},
		{"t = NaN", tuned, Red, nan, tuned},
		{"t = -Inf", tuned, Red, math.Inf(-1), tuned},
		{"t = 1", Red, tuned, 1, tuned},
		{"t > 1", Red, tuned, 7, tuned},
		{"t = +Inf", Red, tuned, math.Inf(1), tuned},
		{"none receiver", None, Red, 0.3, Red},
		{"none argument", Red, None, 0.3, Red},
		{"none both", None, None, 0.3, None},
		{"none receiver, t = NaN", None, Red, nan, Red},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Mix(tt.b, tt.t); got != tt.want {
				t.Errorf("%v.Mix(%v, %v) = %v; want %v", tt.a, tt.b, tt.t, got, tt.want)
			}
		})
	}
}

// TestMixRoundTrip checks the color space conversion on its own: every gray
// and every corner of the RGB cube survives the way to Oklab and back.
func TestMixRoundTrip(t *testing.T) {
	check := func(r, g, b uint8) {
		t.Helper()

		if r2, g2, b2 := fromOklab(toOklab(r, g, b)); r != r2 || g != g2 || b != b2 {
			t.Errorf("fromOklab(toOklab(%d, %d, %d)) = %d, %d, %d; want the input", r, g, b, r2, g2, b2)
		}
	}

	for v := range 256 {
		check(uint8(v), uint8(v), uint8(v))

		if got := encode(linear(uint8(v))); int(got) != v {
			t.Errorf("encode(linear(%d)) = %d; want %d", v, got, v)
		}
	}

	for i := range 8 {
		check(uint8(255*(i&1)), uint8(255*(i>>1&1)), uint8(255*(i>>2&1)))
	}
}

// TestMixMatchesReference compares the roots written for this package with
// the ones of package math, which are close to correctly rounded.
func TestMixMatchesReference(t *testing.T) {
	const tolerance = 4e-16 // two units in the last place

	for i := 1; i <= 4000; i++ {
		x := float64(i) / 2000 // 0 to 2, all inputs lie in 0 to 1

		if got, want := cbrt(x), math.Cbrt(x); math.Abs(got-want) > tolerance*want {
			t.Errorf("cbrt(%v) = %v; want %v", x, got, want)
		}

		if got, want := root5(x), math.Pow(x, 0.2); math.Abs(got-want) > tolerance*want {
			t.Errorf("root5(%v) = %v; want %v", x, got, want)
		}
	}

	for _, x := range []float64{0, -1, math.NaN(), math.Inf(-1)} {
		if got := cbrt(x); got != 0 {
			t.Errorf("cbrt(%v) = %v; want 0", x, got)
		}

		if got := root5(x); got != 0 {
			t.Errorf("root5(%v) = %v; want 0", x, got)
		}
	}

	if got := encode(math.NaN()); got != 0 {
		t.Errorf("encode(NaN) = %d; want 0", got)
	}

	if got := encode(2); got != 255 {
		t.Errorf("encode(2) = %d; want 255", got)
	}

	if got := encode(-1); got != 0 {
		t.Errorf("encode(-1) = %d; want 0", got)
	}
}

// TestMixSameOnEveryArchitecture pins the blend math bit for bit. The
// expected values come from amd64, and CI runs this test on arm64 as well,
// where a compiler that fuses a multiplication and an addition into one
// instruction would change the last bits.
func TestMixSameOnEveryArchitecture(t *testing.T) {
	t.Logf("running on %s/%s", runtime.GOOS, runtime.GOARCH)

	h := fnv.New64a()

	write := func(v uint64) {
		var buf [8]byte

		binary.LittleEndian.PutUint64(buf[:], v)
		_, _ = h.Write(buf[:]) // a hash never fails to write.
	}

	// Every intermediate value, not only the rounded channels: the linear
	// value of each channel level and the Oklab coordinates of a color.
	for v := range 256 {
		write(math.Float64bits(linear(uint8(v))))

		l, a, b := toOklab(uint8(v), uint8(255-v), uint8(v*7))
		write(math.Float64bits(l))
		write(math.Float64bits(a))
		write(math.Float64bits(b))
	}

	if got, want := h.Sum64(), uint64(0xb75101f9d883efa5); got != want {
		t.Errorf("hash of the intermediate values = %#x; want %#x", got, want)
	}

	// Blends of 200,000 color pairs from a fixed sequence.
	h.Reset()

	seed := uint32(1)
	next := func() uint32 {
		seed = seed*1664525 + 1013904223

		return seed >> 8
	}

	for range 200000 {
		a, b := Hex(next()), Hex(next())
		pos := float64(next()%1024) / 1024

		write(uint64(a.Mix(b, pos)))
	}

	if got, want := h.Sum64(), uint64(0x82ff910a59c2d87c); got != want {
		t.Errorf("hash of 200000 blends = %#x; want %#x", got, want)
	}
}

func TestIsDark(t *testing.T) {
	tests := []struct {
		c    Color
		want bool
	}{
		{Hex(0x767676), true},
		{Hex(0x777777), false},
		{Hex(0x000000), true},
		{Hex(0xFFFFFF), false},
		{Hex(0x24273A), true},
		{Hex(0xEFF1F5), false},
		{Hex(0x0000FF), true},
		{Hex(0xFFFF00), false},
		{Black, true}, {Red, true}, {Green, true}, {Yellow, true},
		{Blue, true}, {Magenta, true}, {Cyan, true}, {White, false},
		{BrightBlack, true}, {BrightRed, false}, {BrightGreen, false}, {BrightYellow, false},
		{BrightBlue, false}, {BrightMagenta, false}, {BrightCyan, false}, {BrightWhite, false},
		{Index(243), true},
		{Index(244), false},
		{Index(16), true},
		{Index(231), false},
		{None, true},
	}

	for _, tt := range tests {
		if got := tt.c.IsDark(); got != tt.want {
			t.Errorf("%v.IsDark() = %v; want %v", tt.c, got, tt.want)
		}
	}
}

// TestColorAnyValue checks that no bit pattern makes a method panic: the
// type is an integer, so a caller can make any value.
