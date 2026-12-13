package color

import (
	"fmt"
	"strconv"
	"strings"
)

// Attr is a set of text attributes. Combine attributes with |, as in
// Bold|Underline. The zero value is no attribute.
type Attr uint16

// The text attributes. A terminal that does not support one ignores it.
const (
	Bold Attr = 1 << iota
	Dim
	Italic
	Underline
	Blink
	Reverse
	Hidden
	Strikethrough
)

var attrNames = [...]string{"bold", "dim", "italic", "underline", "blink", "reverse", "hidden", "strikethrough"}

// attrOn and attrOff hold the SGR parameters that turn each attribute on
// and off, in bit order. Bold and Dim share 22.
var (
	attrOn  = [...]int{1, 2, 3, 4, 5, 7, 8, 9}
	attrOff = [...]int{22, 22, 23, 24, 25, 27, 28, 29}
)

const allAttrs = Attr(1)<<len(attrNames) - 1

// String returns the names of the attributes in a, separated by spaces, in
// the syntax [ParseStyle] reads. Without any attribute it returns "none".
// Bits that are no attribute follow as "Attr(0x...)", which ParseStyle does
// not read.
func (a Attr) String() string {
	var names []string

	for i, name := range attrNames {
		if a&(1<<i) != 0 {
			names = append(names, name)
		}
	}

	if unknown := a &^ allAttrs; unknown != 0 {
		names = append(names, "Attr(0x"+strconv.FormatUint(uint64(unknown), 16)+")")
	}

	if names == nil {
		return "none"
	}

	return strings.Join(names, " ")
}

// Style is a foreground color, a background color and a set of attributes.
// The zero value has none of them and leaves text unchanged.
//
// A Style is a comparable value. The With methods return a changed copy and
// leave the receiver alone.
//
// [Style.Apply] styles text for a level you pass in. The fmt-style methods
// (Print, Sprint, Fprint and their variants) format like the functions of
// package fmt and pick the level with [Detect].
type Style struct {
	fg, bg Color
	attrs  Attr
}

// NewStyle returns the zero Style, ready to be changed with its With
// methods.
func NewStyle() Style {
	return Style{}
}

// ParseStyle reads a style as a person writes it in a config file or an
// environment variable: attribute names, a foreground color, and a
// background color after the word "on", separated by spaces and in any
// order. The case of ASCII letters is ignored.
//
//	bold
//	#8b8cf9
//	bold underline red on 236
//	italic on brightblack
//	none
//
// The attribute names are bold, dim, italic, underline, blink, reverse,
// hidden and strikethrough. Colors use the syntax of [Parse]. "none" alone
// is the zero Style.
//
// Errors wrap [ErrSyntax].
func ParseStyle(s string) (Style, error) {
	var (
		st           Style
		hasFg, hasBg bool
	)

	fail := func(why string) (Style, error) {
		return Style{}, fmt.Errorf("color: parse style %q: %s: %w", s, why, ErrSyntax)
	}

	tokens := strings.Fields(lowerASCII(s))
	if len(tokens) == 0 {
		return fail("empty")
	}

next:
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]

		for bit, name := range attrNames {
			if tok == name {
				st.attrs |= 1 << bit
				continue next
			}
		}

		if tok == "on" {
			i++
			if i == len(tokens) {
				return fail(`no color after "on"`)
			}

			c, ok := parseStyleColor(tokens[i])
			if !ok {
				return fail("unknown color " + strconv.Quote(tokens[i]))
			}

			if hasBg {
				return fail("two background colors")
			}

			st.bg, hasBg = c, true

			continue
		}

		c, ok := parseStyleColor(tok)
		if !ok {
			return fail("unknown word " + strconv.Quote(tok))
		}

		if hasFg {
			return fail("two foreground colors")
		}

		st.fg, hasFg = c, true
	}

	return st, nil
}

func parseStyleColor(tok string) (Color, bool) {
	c, err := Parse(tok)
	return c, err == nil
}

// WithForeground returns s with c as the foreground color. None, and an
// invalid color, remove the foreground color.
func (s Style) WithForeground(c Color) Style {
	s.fg = c.normalize()
	return s
}

// WithBackground returns s with c as the background color. None, and an
// invalid color, remove the background color.
func (s Style) WithBackground(c Color) Style {
	s.bg = c.normalize()
	return s
}

// WithAttrs returns s with exactly the attributes in a, replacing the ones
// it had. To add one, pass s.Attrs()|Bold. To remove all, pass 0.
func (s Style) WithAttrs(a Attr) Style {
	s.attrs = a & allAttrs
	return s
}

// Foreground returns the foreground color of s, or None.
func (s Style) Foreground() Color { return s.fg }

// Background returns the background color of s, or None.
func (s Style) Background() Color { return s.bg }

// Attrs returns the attributes of s.
func (s Style) Attrs() Attr { return s.attrs }

// String returns s in the syntax [ParseStyle] reads: attributes, the
// foreground color, then "on" and the background color. The zero Style is
// "none".
func (s Style) String() string {
	var parts []string

	if s.attrs != 0 {
		parts = append(parts, s.attrs.String())
	}

	if s.fg != None {
		parts = append(parts, s.fg.String())
	}

	if s.bg != None {
		parts = append(parts, "on", s.bg.String())
	}

	if parts == nil {
		return "none"
	}

	return strings.Join(parts, " ")
}

// Apply returns text styled with s for a terminal at level l. It is a pure
// function: it reads no environment and writes nothing.
//
// Colors are converted to what l shows, see [Color.Convert]. At [LevelMono]
// only the attributes are applied. At [LevelNone], and for the zero Style,
// Apply returns text unchanged.
//
// Each line is styled on its own and line breaks stay outside the escape
// sequences, so lines can be padded, joined and cut apart afterwards. Empty
// lines stay empty.
//
// Apply ends a line by turning off only what s turned on, not with a full
// reset. Text that is already styled keeps its own styling: where a
// sequence inside text ends a color or an attribute that s also sets, Apply
// turns the one of s back on, so styles nest in any depth.
func (s Style) Apply(l Level, text string) string {
	on := s.resolve(l)
	if on.empty() || text == "" {
		return text
	}

	all := on.parts()
	opening, closing := on.open(all), on.close()

	var b strings.Builder

	b.Grow(len(text) + len(opening) + len(closing))

	for len(text) > 0 {
		line, eol, rest := cutLine(text)

		if line != "" {
			b.WriteString(opening)
			on.writeLine(&b, line, all)
			b.WriteString(closing)
		}

		b.WriteString(eol)

		text = rest
	}

	return b.String()
}

// resolved is a style after conversion to a level: what Apply writes.
type resolved struct {
	fg, bg Color // None, a basic color, a palette entry or an RGB color
	attrs  Attr
}

func (s Style) resolve(l Level) resolved {
	if l == LevelNone {
		return resolved{}
	}

	return resolved{fg: s.fg.Convert(l), bg: s.bg.Convert(l), attrs: s.attrs & allAttrs}
}

func (r resolved) empty() bool { return r == resolved{} }

// part selects components of a resolved style: the attribute bits, plus one
// bit each for the foreground and the background.
type part uint32

const (
	partFg part = 1 << 16
	partBg part = 1 << 17
)

func (r resolved) parts() part {
	p := part(r.attrs)
	if r.fg != None {
		p |= partFg
	}

	if r.bg != None {
		p |= partBg
	}

	return p
}

// open returns the sequence that turns on the components of r selected by
// p: attributes in bit order, then foreground, then background.
func (r resolved) open(p part) string {
	buf := make([]byte, 0, 48)

	for i, code := range attrOn {
		if p&(1<<i) != 0 {
			buf = appendParam(buf, code)
		}
	}

	if p&partFg != 0 {
		buf = appendColor(buf, r.fg, false)
	}

	if p&partBg != 0 {
		buf = appendColor(buf, r.bg, true)
	}

	return sgr(buf)
}

// close returns the sequence that turns off every component of r, in the
// order of open.
func (r resolved) close() string {
	buf := make([]byte, 0, 32)
	p := r.parts()

	for i, code := range attrOff {
		// Bold and Dim share one off code and sit next to each other.
		if p&(1<<i) != 0 && (i == 0 || code != attrOff[i-1] || p&(1<<(i-1)) == 0) {
			buf = appendParam(buf, code)
		}
	}

	if p&partFg != 0 {
		buf = appendParam(buf, 39)
	}

	if p&partBg != 0 {
		buf = appendParam(buf, 49)
	}

	return sgr(buf)
}

// sgr wraps a parameter list into an SGR sequence. No parameters give no
// sequence, because an empty list means "reset everything" to a terminal.
func sgr(params []byte) string {
	if len(params) == 0 {
		return ""
	}

	return "\x1b[" + string(params) + "m"
}

func appendParam(buf []byte, code int) []byte {
	if len(buf) > 0 {
		buf = append(buf, ';')
	}

	return strconv.AppendInt(buf, int64(code), 10)
}

// appendColor appends the parameters that select c as the foreground or the
// background color.
func appendColor(buf []byte, c Color, background bool) []byte {
	layer := 0
	if background {
		layer = 10
	}

	switch c & kindMask {
	case kindBasic:
		n := int(c & basicMask)
		if n < 8 {
			return appendParam(buf, 30+layer+n)
		}

		return appendParam(buf, 90+layer+n-8)

	case kindIndex:
		buf = appendParam(buf, 38+layer)
		buf = appendParam(buf, 5)

		return appendParam(buf, int(c&0xFF))

	default:
		r, g, b := c.RGB()
		buf = appendParam(buf, 38+layer)
		buf = appendParam(buf, 2)
		buf = appendParam(buf, int(r))
		buf = appendParam(buf, int(g))

		return appendParam(buf, int(b))
	}
}

// writeLine writes one line without its opening and closing sequence.
// pending collects the components of r that a sequence inside the line
// turned off. They are turned back on in front of the next byte that is not
// part of an SGR sequence, so a reset at the end of the line costs nothing.
func (r resolved) writeLine(b *strings.Builder, line string, all part) {
	var pending part

	for len(line) > 0 {
		params, n := sgrAt(line)
		if n > 0 {
			b.WriteString(line[:n])
			line = line[n:]
			pending = sgrEffect(params, pending, all)

			continue
		}

		if pending != 0 {
			b.WriteString(r.open(pending))
			pending = 0
		}

		// Copy up to the next ESC, which may start an SGR sequence. The
		// first byte is content even if it is an ESC itself.
		next := strings.IndexByte(line[1:], esc) + 1
		if next == 0 {
			next = len(line)
		}

		b.WriteString(line[:next])
		line = line[next:]
	}
}

// sgrAt returns the parameters and the length of the SGR sequence at the
// start of s, or 0 if s does not start with one.
func sgrAt(s string) (params string, n int) {
	if len(s) < 3 || s[0] != esc || s[1] != '[' {
		return "", 0
	}

	for i := 2; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9', c == ';', c == ':':
		case c == 'm':
			return s[2:i], i + 1
		default:
			return "", 0
		}
	}

	return "", 0
}

// sgrEffect returns pending after an SGR sequence with the given parameters:
// components of the outer style (all) that the sequence turned off are
// added, components it set itself are removed.
func sgrEffect(params string, pending, all part) part {
	// An empty parameter list is one empty parameter, which means 0.
	for more := true; more; {
		var field string

		field, params, more = strings.Cut(params, ";")

		code, sub, colon := sgrCode(field)

		switch {
		case code == 0:
			pending = all
		case code == 4 && colon:
			// 4:0 ends the underline, 4:1 to 4:5 draw it single, double,
			// curly, dotted or dashed. Terminals ignore other kinds.
			switch sub {
			case "", "0":
				pending |= all & part(Underline)
			case "1", "2", "3", "4", "5":
				pending &^= part(Underline)
			}

		case code == 38 || code == 48 || code == 58:
			// 38;5;n and 38;2;r;g;b carry their arguments as parameters of
			// their own. The colon forms carry them inside the field, and
			// terminals ignore a colon form of another kind.
			if !colon && more {
				params, more = skipColorArgs(params)
			}

			if colon && sub != "2" && sub != "5" {
				continue
			}

			switch code {
			case 38:
				pending &^= partFg
			case 48:
				pending &^= partBg
			}

		case code >= 30 && code <= 37 || code >= 90 && code <= 97:
			pending &^= partFg
		case code == 39:
			pending |= all & partFg
		case code >= 40 && code <= 47 || code >= 100 && code <= 107:
			pending &^= partBg
		case code == 49:
			pending |= all & partBg
		case code == 6: // rapid blink, which ends with the off code of Blink
			pending &^= part(Blink)
		default:
			for bit := range attrOn {
				if code == attrOn[bit] {
					pending &^= 1 << bit
				}

				if code == attrOff[bit] {
					pending |= all & (1 << bit)
				}
			}
		}
	}

	return pending
}

// sgrCode returns the number of one SGR parameter. An empty parameter is 0,
// and a parameter with sub-parameters ("4:3") counts by the number in front
// of the first colon. sub is the first sub-parameter, "3" in "4:3" and "2"
// in "38:2::1:2:3".
func sgrCode(field string) (code int, sub string, colon bool) {
	head, tail, colon := strings.Cut(field, ":")
	sub, _, _ = strings.Cut(tail, ":")

	for i := range len(head) {
		// No SGR code has four digits. Stopping there keeps a long run
		// of digits from overflowing.
		if code = code*10 + int(head[i]-'0'); code > 999 {
			return -1, sub, colon
		}
	}

	return code, sub, colon
}

// skipColorArgs drops the arguments of an extended color, "5;n" or
// "2;r;g;b", from the front of params. more reports whether parameters
// follow the arguments.
func skipColorArgs(params string) (rest string, more bool) {
	mode, rest, more := strings.Cut(params, ";")

	var skip int

	switch mode {
	case "5":
		skip = 1
	case "2":
		skip = 3
	default:
		return params, true
	}

	for range skip {
		if !more {
			return "", false
		}

		_, rest, more = strings.Cut(rest, ";")
	}

	return rest, more
}
