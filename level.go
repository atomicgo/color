package color

import "strconv"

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
