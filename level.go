package color

import (
	"fmt"
	"strconv"
	"strings"
)

// Level says which escape sequences a writer gets. Levels are ordered: a
// higher level shows everything a lower one does.
type Level uint8

const (
	// LevelNone writes no escape sequences at all. It is the zero value and
	// the level of pipes, files and dumb terminals.
	LevelNone Level = iota

	// LevelMono writes text attributes such as bold and underline, and
	// hyperlinks, but no colors. It is the level of a terminal whose user
	// set NO_COLOR.
	LevelMono

	// Level16 adds the 16 basic colors.
	Level16

	// Level256 adds the 256-color palette.
	Level256

	// LevelTrueColor adds 24-bit RGB colors.
	LevelTrueColor
)

// String returns "none", "mono", "16", "256" or "truecolor".
func (l Level) String() string {
	switch l {
	case LevelNone:
		return "none"
	case LevelMono:
		return "mono"
	case Level16:
		return "16"
	case Level256:
		return "256"
	case LevelTrueColor:
		return "truecolor"
	default:
		return "Level(" + strconv.Itoa(int(l)) + ")"
	}
}

// ParseLevel reads a level as [Level.String] writes it: "none", "mono",
// "16", "256" or "truecolor". It also accepts "24bit" for true color, as
// COLORTERM spells it. The case of ASCII letters and surrounding spaces are
// ignored. Errors wrap [ErrSyntax].
//
// ParseLevel is for a flag that sets the color depth, such as
// --color-level=256. A flag that only turns colors on or off, such as
// --color=never|always|auto, maps onto the package without ParseLevel:
//
//	switch flagValue {
//	case "never":
//		color.SetLevel(color.LevelNone)
//	case "always":
//		color.SetLevel(max(color.Detect(os.Stdout), color.Level16))
//	case "auto":
//		color.ResetLevel()
//	}
func ParseLevel(s string) (Level, error) {
	switch lowerASCII(strings.TrimSpace(s)) {
	case "none":
		return LevelNone, nil
	case "mono":
		return LevelMono, nil
	case "16":
		return Level16, nil
	case "256":
		return Level256, nil
	case "truecolor", "24bit":
		return LevelTrueColor, nil
	default:
		return LevelNone, fmt.Errorf("color: parse level %q: %w", s, ErrSyntax)
	}
}
