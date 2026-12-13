package color

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"
	"testing"
)

func TestGradient(t *testing.T) {
	mint, amber, rose := Hex(0x7EE08A), Hex(0xF2B65A), Hex(0xFF7A85)
	tuned := Hex(0x8B8CF9).With256(Index(105)).With16(Blue)
	heat := NewGradient(mint, amber, rose)

	t.Run("Colors", func(t *testing.T) {
		tests := []struct {
			name string
			g    Gradient
			n    int
			want []Color
		}{
			{"five", heat, 5, []Color{mint, Hex(0xC2CD73), amber, Hex(0xFA9A73), rose}},
			{"three", heat, 3, []Color{mint, amber, rose}},
			{"two", heat, 2, []Color{mint, rose}},
			{"one", heat, 1, []Color{mint}},
			{"zero", heat, 0, nil},
			{"negative", heat, -3, nil},
			{"single stop", NewGradient(Red), 3, []Color{Red, Red, Red}},
			{"no stops", NewGradient(), 2, []Color{None, None}},
			{"zero value", Gradient{}, 2, []Color{None, None}},
			{"none stops are skipped", NewGradient(None, mint, None, rose, None), 2, []Color{mint, rose}},
			{"only none stops", NewGradient(None, None), 1, []Color{None}},
		}

		for _, tt := range tests {
			if got := tt.g.Colors(tt.n); !slices.Equal(got, tt.want) {
				t.Errorf("%s: Colors(%d) = %v; want %v", tt.name, tt.n, got, tt.want)
			}
		}
	})

	t.Run("At", func(t *testing.T) {
		tests := []struct {
			name string
			g    Gradient
			t    float64
			want Color
		}{
			{"start", heat, 0, mint},
			{"middle stop", heat, 0.5, amber},
			{"end", heat, 1, rose},
			{"between", heat, 0.25, Hex(0xC2CD73)},
			{"below", heat, -1, mint},
			{"above", heat, 2, rose},
			{"NaN", heat, math.NaN(), mint},
			{"+Inf", heat, math.Inf(1), rose},
			{"-Inf", heat, math.Inf(-1), mint},
			{"just below the end", heat, math.Nextafter(1, 0), rose},
			{"no stops", NewGradient(), 0.5, None},
			{"zero value", Gradient{}, 0.5, None},
			{"single stop keeps fallbacks", NewGradient(None, tuned, None), 0.7, tuned},
			{"stop keeps fallbacks", NewGradient(Red, tuned, Blue), 0.5, tuned},
			{"two stops", NewGradient(Hex(0xFF0000), Hex(0x00FF00)), 0.5, Hex(0xD0A800)},
		}

		for _, tt := range tests {
			if got := tt.g.At(tt.t); got != tt.want {
				t.Errorf("%s: At(%v) = %v; want %v", tt.name, tt.t, got, tt.want)
			}
		}
	})

	// The gradient keeps its own copy of the stops.
	t.Run("stops are copied", func(t *testing.T) {
		stops := []Color{Red, Blue}
		g := NewGradient(stops...)
		stops[0] = Green

		if got := g.At(0); got != Red {
			t.Errorf("At(0) after the caller changed its slice = %v; want red", got)
		}
	})
}

// TestGradientSameOnEveryArchitecture pins the colors of a gradient bit for
// bit, as TestMixSameOnEveryArchitecture does for a single blend. A gradient
// also computes the position between two stops.
func TestGradientSameOnEveryArchitecture(t *testing.T) {
	h := fnv.New64a()

	write := func(c Color) {
		var buf [8]byte

		binary.LittleEndian.PutUint64(buf[:], uint64(c))
		_, _ = h.Write(buf[:]) // a hash never fails to write.
	}

	g := NewGradient(Hex(0x7EE08A), Hex(0xF2B65A), Hex(0xFF7A85), Hex(0x8B8CF9), Hex(0x0C0E16))
	for _, n := range []int{7, 80, 997} {
		for _, c := range g.Colors(n) {
			write(c)
		}
	}

	seed := uint32(1)
	for range 50000 {
		seed = seed*1664525 + 1013904223

		write(g.At(float64(seed>>8) / (1 << 24)))
	}

	if got, want := h.Sum64(), uint64(0x181eb54b2723e92d); got != want {
		t.Errorf("hash of the gradient colors = %#x; want %#x", got, want)
	}
}

func TestAdaptive(t *testing.T) {
	pair := Adaptive{Light: Hex(0x4B4DD8), Dark: Hex(0x8B8CF9)}

	if got := pair.Pick(true); got != pair.Dark {
		t.Errorf("Pick(true) = %v; want %v", got, pair.Dark)
	}

	if got := pair.Pick(false); got != pair.Light {
		t.Errorf("Pick(false) = %v; want %v", got, pair.Light)
	}

	if got := (Adaptive{}).Pick(true); got != None {
		t.Errorf("Adaptive{}.Pick(true) = %v; want none", got)
	}
}
