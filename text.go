package color

import "strings"

const esc = 0x1b

// Strip returns s without escape sequences: colors and attributes, cursor
// movement, hyperlinks, window titles and every other CSI, OSC, DCS and
// two-byte escape sequence. The text between them stays, including the text
// of a hyperlink. A sequence that is cut off at the end of s is removed up
// to the end.
//
// Use it to measure, compare or log text that may be styled.
func Strip(s string) string {
	i := strings.IndexByte(s, esc)
	if i < 0 {
		return s
	}

	var b strings.Builder

	b.Grow(len(s))

	for i >= 0 {
		b.WriteString(s[:i])
		s = s[i+escapeLen(s[i:]):]
		i = strings.IndexByte(s, esc)
	}

	b.WriteString(s)

	return b.String()
}

// escapeLen returns the length of the escape sequence at the start of s,
// which starts with ESC.
func escapeLen(s string) int {
	if len(s) < 2 {
		return len(s)
	}

	switch c := s[1]; {
	case c == '[':
		i := 2
		for i < len(s) && s[i] >= 0x30 && s[i] <= 0x3f {
			i++
		}

		for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
			i++
		}

		if i < len(s) && s[i] >= 0x40 && s[i] <= 0x7e {
			i++
		}

		return i

	case c == ']', c == 'P', c == 'X', c == '^', c == '_':
		// A string sequence ends at ST. Only OSC also ends at BEL. Another
		// ESC cancels the string and starts a new sequence.
		for i := 2; i < len(s); i++ {
			switch {
			case s[i] == 0x07 && c == ']':
				return i + 1
			case s[i] == esc:
				if i+1 < len(s) && s[i+1] == '\\' {
					return i + 2
				}

				return i
			}
		}

		return len(s)

	case c >= 0x20 && c <= 0x2f:
		i := 2
		for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
			i++
		}

		if i < len(s) && s[i] >= 0x30 && s[i] <= 0x7e {
			i++
		}

		return i

	case c >= 0x30 && c <= 0x7e:
		return 2
	default:
		return 1
	}
}

// Hyperlink returns text as a link to url (OSC 8) for a terminal at level
// l. Terminals without link support show the text alone. At [LevelNone],
// and for an empty url, Hyperlink returns text unchanged, so print the URL
// yourself where it matters.
//
// Bytes of url that a terminal could read as the end of the sequence
// (spaces, control characters and everything outside ASCII) are
// percent-encoded. Like [Style.Apply], Hyperlink wraps each line on its
// own.
func Hyperlink(l Level, text, url string) string {
	if l == LevelNone || url == "" || text == "" {
		return text
	}

	const closing = "\x1b]8;;\x1b\\"

	opening := "\x1b]8;;" + escapeURL(url) + "\x1b\\"

	var b strings.Builder

	b.Grow(len(text) + len(opening) + len(closing))

	for len(text) > 0 {
		line, eol, rest := cutLine(text)

		if line != "" {
			b.WriteString(opening)
			b.WriteString(line)
			b.WriteString(closing)
		}

		b.WriteString(eol)

		text = rest
	}

	return b.String()
}

// cutLine splits text after its first line. eol is the line break, "\n" or
// "\r\n", and empty for the last line of a text that does not end in one.
func cutLine(text string) (line, eol, rest string) {
	line, rest, found := strings.Cut(text, "\n")
	if !found {
		return line, "", ""
	}

	if strings.HasSuffix(line, "\r") {
		return line[:len(line)-1], "\r\n", rest
	}

	return line, "\n", rest
}

// escapeURL percent-encodes every byte of url outside the printable ASCII
// range that OSC 8 allows in a URI. That includes ESC and BEL, which would
// end the sequence and hand the rest of the URL to the terminal as commands.
func escapeURL(url string) string {
	const hex = "0123456789ABCDEF"

	var b strings.Builder

	for i := range len(url) {
		if c := url[i]; c < 0x21 || c > 0x7e {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		} else {
			b.WriteByte(c)
		}
	}

	return b.String()
}
