package color

// cubeSteps holds the intensities of the xterm 6x6x6 color cube (palette
// entries 16-231).
var cubeSteps = [6]uint8{0, 95, 135, 175, 215, 255}

// basicPalette holds the xterm default values of the 16 basic colors.
var basicPalette = [16][3]uint8{
	{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0},
	{0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
	{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
	{92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

// paletteRGB returns the xterm default value of palette entry n.
func paletteRGB(n uint8) (r, g, b uint8) {
	switch {
	case n < 16:
		p := basicPalette[n]

		return p[0], p[1], p[2]

	case n < 232:
		i := n - 16

		return cubeSteps[i/36], cubeSteps[i/6%6], cubeSteps[i%6]

	default:
		v := 8 + 10*(n-232)

		return v, v, v
	}
}

// rgbTo256 returns the entry of the color cube or the gray ramp closest to
// the color, by squared distance in RGB. It never picks entries 0-15, whose
// values depend on the terminal theme. The algorithm is the one tmux uses.
func rgbTo256(r, g, b uint8) uint8 {
	ri, gi, bi := cubeIndex(r), cubeIndex(g), cubeIndex(b)
	cr, cg, cb := cubeSteps[ri], cubeSteps[gi], cubeSteps[bi]
	cube := 16 + 36*ri + 6*gi + bi

	if cr == r && cg == g && cb == b {
		return cube
	}

	// The gray ramp has 24 steps from 8 to 238.
	average := (int(r) + int(g) + int(b)) / 3
	grayIndex := uint8(min(max(average-3, 0), 235) / 10)
	gray := 8 + 10*grayIndex

	if distance(gray, gray, gray, r, g, b) < distance(cr, cg, cb, r, g, b) {
		return 232 + grayIndex
	}

	return cube
}

// cubeIndex returns the step of the color cube closest to v.
func cubeIndex(v uint8) uint8 {
	switch {
	case v < 48:
		return 0
	case v < 115:
		return 1
	default:
		return (v - 35) / 40
	}
}

// distance returns the squared distance between two RGB colors.
func distance(pr, pg, pb, r, g, b uint8) int {
	dr, dg, db := int(pr)-int(r), int(pg)-int(g), int(pb)-int(b)

	return dr*dr + dg*dg + db*db
}

// rgbTo16 returns the basic color with the hue and brightness of the color.
// The real values of the basic colors depend on the terminal theme, so it
// matches by hue instead of by distance to one fixed palette, which sends
// pastel colors to gray and white.
func rgbTo16(r8, g8, b8 uint8) uint8 {
	r, g, b := int(r8), int(g8), int(b8)
	hi, lo := max(r, g, b), min(r, g, b)
	chroma := hi - lo

	// Too little color to name a hue: pick the closest of the four grays.
	// The borders are the midpoints between the xterm grays 0, 127, 229
	// and 255.
	if chroma < 48 {
		switch luma := (2126*r + 7152*g + 722*b + 5000) / 10000; {
		case luma < 64:
			return 0 // black
		case luma < 178:
			return 8 // bright black
		case luma < 242:
			return 7 // white
		default:
			return 15 // bright white
		}
	}

	var hue int // in degrees

	switch hi {
	case r:
		if hue = 60 * (g - b) / chroma; hue < 0 {
			hue += 360
		}

	case g:
		hue = 120 + 60*(b-r)/chroma
	default:
		hue = 240 + 60*(r-g)/chroma
	}

	// The borders are tuned by eye: orange counts as yellow, violet as
	// magenta.
	var n uint8

	switch {
	case hue < 20 || hue >= 335:
		n = 1 // red
	case hue < 80:
		n = 3 // yellow
	case hue < 160:
		n = 2 // green
	case hue < 200:
		n = 6 // cyan
	case hue < 255:
		n = 4 // blue
	default:
		n = 5 // magenta
	}

	// hi+lo is at most 238 for the xterm normal colors and at least 255
	// for the bright ones.
	if hi+lo >= 247 {
		n += 8
	}

	return n
}
