package color

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestParseStyle(t *testing.T) {
	iris := Hex(0x8B8CF9)

	tests := []struct {
		in   string
		want Style
		text string // want.String()
	}{
		{"bold", NewStyle().WithAttrs(Bold), "bold"},
		{"#8b8cf9", NewStyle().WithForeground(iris), "#8b8cf9"},
		{"bold underline red on 236", NewStyle().WithAttrs(Bold | Underline).WithForeground(Red).WithBackground(Index(236)), "bold underline red on 236"},
		{"italic on brightblack", NewStyle().WithAttrs(Italic).WithBackground(BrightBlack), "italic on brightblack"},
		{"none", NewStyle(), "none"},
		{"on red", NewStyle().WithBackground(Red), "on red"},
		{"red bold", NewStyle().WithAttrs(Bold).WithForeground(Red), "bold red"},
		{"on blue red", NewStyle().WithForeground(Red).WithBackground(Blue), "red on blue"},
		{"bold none on red", NewStyle().WithAttrs(Bold).WithBackground(Red), "bold on red"},
		{"red on none", NewStyle().WithForeground(Red), "red"},
		{"bold bold", NewStyle().WithAttrs(Bold), "bold"},
		{"  BOLD\tRed  ON\n#FFF ", NewStyle().WithAttrs(Bold).WithForeground(Red).WithBackground(Hex(0xFFFFFF)), "bold red on #ffffff"},
		{"bold dim italic underline blink reverse hidden strikethrough", NewStyle().WithAttrs(allAttrs), "bold dim italic underline blink reverse hidden strikethrough"},
		{"strikethrough hidden", NewStyle().WithAttrs(Hidden | Strikethrough), "hidden strikethrough"},
		{"#8b8cf9/105/blue on #000/16/black", NewStyle().WithForeground(iris.With256(Index(105)).With16(Blue)).WithBackground(Hex(0).With256(Index(16)).With16(Black)), "#8b8cf9/105/blue on #000000/16/black"},
		{"105", NewStyle().WithForeground(Index(105)), "105"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseStyle(tt.in)
			if err != nil {
				t.Fatalf("ParseStyle(%q) error = %v; want nil", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("ParseStyle(%q) = %v; want %v", tt.in, got, tt.want)
			}

			if s := got.String(); s != tt.text {
				t.Errorf("ParseStyle(%q).String() = %q; want %q", tt.in, s, tt.text)
			}
		})
	}
}

func TestParseStyleErrors(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", `color: parse style "": empty: invalid syntax`},
		{" \t", `color: parse style " \t": empty: invalid syntax`},
		{"red green", `color: parse style "red green": two foreground colors: invalid syntax`},
		{"none none", `color: parse style "none none": two foreground colors: invalid syntax`},
		{"on", `color: parse style "on": no color after "on": invalid syntax`},
		{"red on", `color: parse style "red on": no color after "on": invalid syntax`},
		{"on red on blue", `color: parse style "on red on blue": two background colors: invalid syntax`},
		{"blinking", `color: parse style "blinking": unknown word "blinking": invalid syntax`},
		{"on bold", `color: parse style "on bold": unknown color "bold": invalid syntax`},
		{"on on", `color: parse style "on on": unknown color "on": invalid syntax`},
		{"bold,red", `color: parse style "bold,red": unknown word "bold,red": invalid syntax`},
		{"bright blue", `color: parse style "bright blue": unknown word "bright": invalid syntax`},
		{"bold bad", `color: parse style "bold bad": unknown word "bad": invalid syntax`},
		{"bol\u212a", "color: parse style \"bol\u212a\": unknown word \"bol\u212a\": invalid syntax"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseStyle(tt.in)
			if !errors.Is(err, ErrSyntax) {
				t.Fatalf("ParseStyle(%q) error = %v; want ErrSyntax", tt.in, err)
			}

			if err.Error() != tt.want {
				t.Errorf("ParseStyle(%q) error = %v; want %s", tt.in, err, tt.want)
			}

			if got != (Style{}) {
				t.Errorf("ParseStyle(%q) = %v; want the zero Style", tt.in, got)
			}
		})
	}
}

func TestStyleStringRoundTrip(t *testing.T) {
	r := newRand(4)

	for range 10000 {
		s := NewStyle().
			WithForeground(randomColor(r)).
			WithBackground(randomColor(r)).
			WithAttrs(Attr(r.Uint32() & 0xFFFF))

		got, err := ParseStyle(s.String())
		if err != nil || got != s {
			t.Fatalf("ParseStyle(%q) = %v, %v; want %v, nil", s.String(), got, err, s)
		}
	}
}

func TestStyleAccessors(t *testing.T) {
	s := NewStyle().WithForeground(Red).WithBackground(Blue).WithAttrs(Bold | Italic)

	if got := s.Foreground(); got != Red {
		t.Errorf("Foreground() = %v; want red", got)
	}

	if got := s.Background(); got != Blue {
		t.Errorf("Background() = %v; want blue", got)
	}

	if got := s.Attrs(); got != Bold|Italic {
		t.Errorf("Attrs() = %v; want bold italic", got)
	}

	// The With methods replace, and the receiver stays as it was.
	changed := s.WithAttrs(Underline).WithForeground(None)
	if got := changed.Attrs(); got != Underline {
		t.Errorf("WithAttrs(underline).Attrs() = %v; want underline", got)
	}

	if got := changed.Foreground(); got != None {
		t.Errorf("WithForeground(none).Foreground() = %v; want none", got)
	}

	if s.Attrs() != Bold|Italic || s.Foreground() != Red {
		t.Errorf("the receiver changed to %v; want bold italic red on blue", s)
	}

	if got := s.WithAttrs(s.Attrs() | Dim).Attrs(); got != Bold|Dim|Italic {
		t.Errorf("WithAttrs(Attrs()|Dim).Attrs() = %v; want bold dim italic", got)
	}

	if got := s.WithAttrs(0).WithForeground(None).WithBackground(None); got != NewStyle() {
		t.Errorf("a style with everything removed = %v; want the zero Style", got)
	}

	// Bits that are no attribute are dropped, so equal styles compare equal.
	if got := NewStyle().WithAttrs(Bold | 1<<12); got != NewStyle().WithAttrs(Bold) {
		t.Errorf("WithAttrs(Bold|1<<12) = %#v; want only bold", got)
	}
}

func TestAttrString(t *testing.T) {
	tests := []struct {
		a    Attr
		want string
	}{
		{0, "none"},
		{Bold, "bold"},
		{Dim, "dim"},
		{Italic, "italic"},
		{Underline, "underline"},
		{Blink, "blink"},
		{Reverse, "reverse"},
		{Hidden, "hidden"},
		{Strikethrough, "strikethrough"},
		{Strikethrough | Bold, "bold strikethrough"},
		{1 << 12, "Attr(0x1000)"},
		{Bold | 1<<8 | 1<<15, "bold Attr(0x8100)"},
	}

	for _, tt := range tests {
		if got := tt.a.String(); got != tt.want {
			t.Errorf("Attr(%#x).String() = %q; want %q", uint16(tt.a), got, tt.want)
		}
	}
}

func TestApply(t *testing.T) {
	iris := Hex(0x8B8CF9)
	title := NewStyle().WithForeground(iris).WithAttrs(Bold)
	tuned := NewStyle().WithForeground(iris.With256(Index(105)).With16(Blue))
	all := NewStyle().WithForeground(Red).WithBackground(Index(236)).WithAttrs(allAttrs)

	tests := []struct {
		name  string
		style Style
		level Level
		text  string
		want  string
	}{
		{"none", title, LevelNone, "Hi", "Hi"},
		{"mono", title, LevelMono, "Hi", "\x1b[1mHi\x1b[22m"},
		{"16", title, Level16, "Hi", "\x1b[1;94mHi\x1b[22;39m"},
		{"256", title, Level256, "Hi", "\x1b[1;38;5;105mHi\x1b[22;39m"},
		{"truecolor", title, LevelTrueColor, "Hi", "\x1b[1;38;2;139;140;249mHi\x1b[22;39m"},
		{"above truecolor", title, LevelTrueColor + 1, "Hi", "\x1b[1;38;2;139;140;249mHi\x1b[22;39m"},
		{"256 fallback", tuned, Level256, "x", "\x1b[38;5;105mx\x1b[39m"},
		{"16 fallback", tuned, Level16, "x", "\x1b[34mx\x1b[39m"},
		{"none fallback keeps attributes", NewStyle().WithForeground(iris.With16(None)).WithAttrs(Bold), Level16, "x", "\x1b[1mx\x1b[22m"},
		{"none fallback alone", NewStyle().WithForeground(iris.With16(None)), Level16, "x", "x"},
		{"color only at mono", NewStyle().WithForeground(Red).WithBackground(Blue), LevelMono, "x", "x"},
		{"all parts", all, Level256, "x", "\x1b[1;2;3;4;5;7;8;9;31;48;5;236mx\x1b[22;23;24;25;27;28;29;39;49m"},
		{"dim alone", NewStyle().WithAttrs(Dim), LevelMono, "x", "\x1b[2mx\x1b[22m"},
		{"bold and dim share the off code", NewStyle().WithAttrs(Bold | Dim), LevelMono, "x", "\x1b[1;2mx\x1b[22m"},
		{"bright foreground", NewStyle().WithForeground(BrightBlue), Level16, "x", "\x1b[94mx\x1b[39m"},
		{"bright background", NewStyle().WithBackground(BrightBlue), Level16, "x", "\x1b[104mx\x1b[49m"},
		{"basic background", NewStyle().WithBackground(White), Level16, "x", "\x1b[47mx\x1b[49m"},
		{"palette background", NewStyle().WithBackground(Index(236)), Level256, "x", "\x1b[48;5;236mx\x1b[49m"},
		{"rgb background", NewStyle().WithBackground(RGB(1, 2, 3)), LevelTrueColor, "x", "\x1b[48;2;1;2;3mx\x1b[49m"},
		{"basic color at truecolor", NewStyle().WithForeground(Red), LevelTrueColor, "x", "\x1b[31mx\x1b[39m"},
		{"zero style", NewStyle(), LevelTrueColor, "x", "x"},
		{"empty text", title, LevelTrueColor, "", ""},

		// Lines are styled one by one, and line breaks stay outside.
		{"lines", NewStyle().WithBackground(Red), Level16, "a\n\nb\r\nc\n", "\x1b[41ma\x1b[49m\n\n\x1b[41mb\x1b[49m\r\n\x1b[41mc\x1b[49m\n"},
		{"only line breaks", title, Level16, "\n\r\n\n", "\n\r\n\n"},
		{"lone carriage return is text", NewStyle().WithForeground(Red), Level16, "a\rb", "\x1b[31ma\rb\x1b[39m"},
		{"carriage return alone on a line", NewStyle().WithForeground(Red), Level16, "a\n\r\nb", "\x1b[31ma\x1b[39m\n\r\n\x1b[31mb\x1b[39m"},
		{"two carriage returns", NewStyle().WithForeground(Red), Level16, "a\r\r\n", "\x1b[31ma\r\x1b[39m\r\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.style.Apply(tt.level, tt.text); got != tt.want {
				t.Errorf("(%v).Apply(%v, %q) = %q; want %q", tt.style, tt.level, tt.text, got, tt.want)
			}
		})
	}
}

func TestApplyNesting(t *testing.T) {
	const l = Level16

	red := NewStyle().WithForeground(Red)
	green := NewStyle().WithForeground(Green)
	bold := NewStyle().WithAttrs(Bold)
	boldRed := NewStyle().WithForeground(Red).WithAttrs(Bold)
	boldGreen := NewStyle().WithForeground(Green).WithAttrs(Bold)
	onBlue := NewStyle().WithBackground(Blue)
	underline := NewStyle().WithAttrs(Underline)
	full := NewStyle().WithForeground(Red).WithBackground(Blue).WithAttrs(Bold | Underline)

	tests := []struct {
		name  string
		style Style
		text  string
		want  string
	}{
		{"bold around red", bold, "a " + red.Apply(l, "inner") + " b", "\x1b[1ma \x1b[31minner\x1b[39m b\x1b[22m"},
		{"red around green", red, "a " + green.Apply(l, "g") + " b", "\x1b[31ma \x1b[32mg\x1b[39m\x1b[31m b\x1b[39m"},
		{"inner style at the end", red, "a " + green.Apply(l, "g"), "\x1b[31ma \x1b[32mg\x1b[39m\x1b[39m"},
		{"inner style at the start", red, green.Apply(l, "g") + " b", "\x1b[31m\x1b[32mg\x1b[39m\x1b[31m b\x1b[39m"},
		{"inner style is all", red, green.Apply(l, "g"), "\x1b[31m\x1b[32mg\x1b[39m\x1b[39m"},
		{"full reset inside", red, "a\x1b[0mb", "\x1b[31ma\x1b[0m\x1b[31mb\x1b[39m"},
		{"short reset inside", red, "a\x1b[mb", "\x1b[31ma\x1b[m\x1b[31mb\x1b[39m"},
		{"reset at the end", red, "a\x1b[0m", "\x1b[31ma\x1b[0m\x1b[39m"},
		{"reset then set", boldRed, "a\x1b[0;32mg\x1b[39mb", "\x1b[1;31ma\x1b[0;32m\x1b[1mg\x1b[39m\x1b[31mb\x1b[22;39m"},
		{"set then reset", boldRed, "a\x1b[32;0mb", "\x1b[1;31ma\x1b[32;0m\x1b[1;31mb\x1b[22;39m"},
		{"trailing empty parameter resets", red, "a\x1b[1;mb", "\x1b[31ma\x1b[1;m\x1b[31mb\x1b[39m"},
		{"bold around dim", bold, "a\x1b[2md\x1b[22mb", "\x1b[1ma\x1b[2md\x1b[22m\x1b[1mb\x1b[22m"},
		{"256 argument is not a code", red, "a\x1b[38;5;39mx\x1b[39mb", "\x1b[31ma\x1b[38;5;39mx\x1b[39m\x1b[31mb\x1b[39m"},
		{"rgb arguments are not codes", onBlue, "a\x1b[38;2;49;0;49mx", "\x1b[44ma\x1b[38;2;49;0;49mx\x1b[49m"},
		{"code after rgb arguments", red, "a\x1b[48;2;1;2;3;39mx", "\x1b[31ma\x1b[48;2;1;2;3;39m\x1b[31mx\x1b[39m"},
		{"code after 256 argument", red, "a\x1b[48;5;1;39mx", "\x1b[31ma\x1b[48;5;1;39m\x1b[31mx\x1b[39m"},
		{"cut off color arguments", red, "a\x1b[38;5mx\x1b[38;2;1mb", "\x1b[31ma\x1b[38;5mx\x1b[38;2;1mb\x1b[39m"},
		{"colon form", red, "a\x1b[38:2::1:2:3mx\x1b[39mb", "\x1b[31ma\x1b[38:2::1:2:3mx\x1b[39m\x1b[31mb\x1b[39m"},
		{"colon form does not eat parameters", red, "a\x1b[38:5:1;5;39mx", "\x1b[31ma\x1b[38:5:1;5;39m\x1b[31mx\x1b[39m"},
		{"underline style and color", full, "a\x1b[4:3;58;2;1;2;3mb\x1b[24mc", "\x1b[1;4;31;44ma\x1b[4:3;58;2;1;2;3mb\x1b[24m\x1b[4mc\x1b[22;24;39;49m"},
		{"underline color 58 is not the foreground", red, "a\x1b[58;5;39mb", "\x1b[31ma\x1b[58;5;39mb\x1b[39m"},
		{"colon underline off", underline, "a\x1b[4:0mb", "\x1b[4ma\x1b[4:0m\x1b[4mb\x1b[24m"},
		{"colon underline off without a number", underline, "a\x1b[4:mb", "\x1b[4ma\x1b[4:m\x1b[4mb\x1b[24m"},
		{"colon underline single", underline, "a\x1b[24;4:1mb", "\x1b[4ma\x1b[24;4:1mb\x1b[24m"},
		{"colon underline double", underline, "a\x1b[24;4:2mb", "\x1b[4ma\x1b[24;4:2mb\x1b[24m"},
		{"colon underline curly", underline, "a\x1b[24;4:3mb", "\x1b[4ma\x1b[24;4:3mb\x1b[24m"},
		{"colon underline dotted", underline, "a\x1b[24;4:4mb", "\x1b[4ma\x1b[24;4:4mb\x1b[24m"},
		{"colon underline dashed", underline, "a\x1b[24;4:5mb", "\x1b[4ma\x1b[24;4:5mb\x1b[24m"},
		{"colon underline of unknown kind", underline, "a\x1b[24;4:9mb", "\x1b[4ma\x1b[24;4:9m\x1b[4mb\x1b[24m"},
		{"colon foreground", red, "a\x1b[39;38:5:2mb", "\x1b[31ma\x1b[39;38:5:2mb\x1b[39m"},
		{"colon foreground of unknown kind", red, "a\x1b[39;38:9:2mb", "\x1b[31ma\x1b[39;38:9:2m\x1b[31mb\x1b[39m"},
		{"colon background", onBlue, "a\x1b[49;48:2::1:2:3mb", "\x1b[44ma\x1b[49;48:2::1:2:3mb\x1b[49m"},
		{"colon background without a kind", onBlue, "a\x1b[49;48:mb", "\x1b[44ma\x1b[49;48:m\x1b[44mb\x1b[49m"},
		{"colon underline color", underline, "a\x1b[24;58:2::1:2:3mb", "\x1b[4ma\x1b[24;58:2::1:2:3m\x1b[4mb\x1b[24m"},
		{"other escape sequence is content", red, "a\x1b[39m\x1b[2Kb", "\x1b[31ma\x1b[39m\x1b[31m\x1b[2Kb\x1b[39m"},
		{"hyperlink inside", bold, Hyperlink(l, "x", "https://x"), "\x1b[1m\x1b]8;;https://x\x1b\\x\x1b]8;;\x1b\\\x1b[22m"},
		{"unfinished sequence", red, "a\x1b[39", "\x1b[31ma\x1b[39\x1b[39m"},
		{"lone escape", red, "a\x1bb\x1b", "\x1b[31ma\x1bb\x1b\x1b[39m"},
		{"three deep", bold, "a" + red.Apply(l, "b"+boldGreen.Apply(l, "c")+"d") + "e", "\x1b[1ma\x1b[31mb\x1b[1;32mc\x1b[22;39m\x1b[31m\x1b[1md\x1b[39me\x1b[22m"},
		{"inner sets what outer has not", bold, "a\x1b[31;44mb", "\x1b[1ma\x1b[31;44mb\x1b[22m"},
		{"bright background inside", onBlue, "a\x1b[49;101mb", "\x1b[44ma\x1b[49;101mb\x1b[49m"},
		{"bright foreground inside", red, "a\x1b[39;97mb", "\x1b[31ma\x1b[39;97mb\x1b[39m"},
		{"bright colors inside", full, "a\x1b[91;101mb\x1b[39;49mc", "\x1b[1;4;31;44ma\x1b[91;101mb\x1b[39;49m\x1b[31;44mc\x1b[22;24;39;49m"},
		{"rapid blink ends blink", NewStyle().WithAttrs(Blink), "a\x1b[25m\x1b[6mb", "\x1b[5ma\x1b[25m\x1b[6mb\x1b[25m"},
		{"long number is no code", red, "a\x1b[00000000000000000000039mb", "\x1b[31ma\x1b[00000000000000000000039m\x1b[31mb\x1b[39m"},
		{"number above every code", red, "a\x1b[99999999999999999999mb", "\x1b[31ma\x1b[99999999999999999999mb\x1b[39m"},
		{"state does not cross lines", red, "a\x1b[39m\nb", "\x1b[31ma\x1b[39m\x1b[39m\n\x1b[31mb\x1b[39m"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.style.Apply(l, tt.text); got != tt.want {
				t.Errorf("(%v).Apply(%v, %q) =\n%q; want\n%q", tt.style, l, tt.text, got, tt.want)
			}
		})
	}
}

// TestApplyAnyValue checks that no bit pattern of a color or of the
// attributes makes Apply panic or write a broken sequence.
func TestApplyAnyValue(t *testing.T) {
	r := newRand(5)

	for range 5000 {
		style := Style{fg: Color(r.Uint64()), bg: Color(r.Uint64()), attrs: Attr(r.Uint32() & 0xFFFF)}

		for l := LevelNone; l <= LevelTrueColor+1; l++ {
			got := style.Apply(l, "x")
			if plain := Strip(got); plain != "x" {
				t.Fatalf("(%#v).Apply(%v, \"x\") = %q, which strips to %q; want \"x\"", style, l, got, plain)
			}
		}
	}
}

// TestApplyOffCodes checks every off code against every part of a style:
// the part comes back when the code ends it, and only then.
func TestApplyOffCodes(t *testing.T) {
	parts := []struct {
		style Style
		on    string
		off   int
	}{
		{NewStyle().WithAttrs(Bold), "1", 22},
		{NewStyle().WithAttrs(Dim), "2", 22},
		{NewStyle().WithAttrs(Italic), "3", 23},
		{NewStyle().WithAttrs(Underline), "4", 24},
		{NewStyle().WithAttrs(Blink), "5", 25},
		{NewStyle().WithAttrs(Reverse), "7", 27},
		{NewStyle().WithAttrs(Hidden), "8", 28},
		{NewStyle().WithAttrs(Strikethrough), "9", 29},
		{NewStyle().WithForeground(Red), "31", 39},
		{NewStyle().WithBackground(Red), "41", 49},
	}

	for _, p := range parts {
		for _, code := range []int{22, 23, 24, 25, 27, 28, 29, 39, 49} {
			text := fmt.Sprintf("a\x1b[%dmb", code)

			restore := ""
			if code == p.off {
				restore = "\x1b[" + p.on + "m"
			}

			want := fmt.Sprintf("\x1b[%sma\x1b[%dm%sb\x1b[%dm", p.on, code, restore, p.off)
			if got := p.style.Apply(Level16, text); got != want {
				t.Errorf("(%v).Apply(16, %q) = %q; want %q", p.style, text, got, want)
			}
		}

		// The on code of the part itself, set by an inner sequence after
		// a reset, makes turning it back on unnecessary.
		text := fmt.Sprintf("a\x1b[0;%smb", p.on)
		want := fmt.Sprintf("\x1b[%sma\x1b[0;%smb\x1b[%dm", p.on, p.on, p.off)

		if got := p.style.Apply(Level16, text); got != want {
			t.Errorf("(%v).Apply(16, %q) = %q; want %q", p.style, text, got, want)
		}
	}
}

// TestApplyReadsNoEnvironment runs Apply under environments that pull
// Detect in every direction. The result depends on the level alone.
func TestApplyReadsNoEnvironment(t *testing.T) {
	style := NewStyle().WithForeground(Hex(0x8B8CF9)).WithAttrs(Bold)

	const want = "\x1b[1;38;5;105mx\x1b[22;39m"

	environments := []map[string]string{
		{},
		{"NO_COLOR": "1", "TERM": "dumb"},
		{"FORCE_COLOR": "3", "COLORTERM": "truecolor"},
		{"CLICOLOR": "0", "CLICOLOR_FORCE": "1", "TERM": "xterm"},
	}

	for _, vars := range environments {
		for name, value := range vars {
			t.Setenv(name, value)
		}

		if got := style.Apply(Level256, "x"); got != want {
			t.Errorf("Apply(256, %q) with %v = %q; want %q", "x", vars, got, want)
		}
	}
}

// goldenStyles and goldenTexts span the golden files of TestApplyGolden.
var goldenStyles = []string{
	"bold", "dim", "italic", "underline", "blink", "reverse", "hidden", "strikethrough",
	"red", "brightgreen", "208", "#8b8cf9",
	"on blue", "on brightblack", "on 236", "on #0c0e16",
	"brightwhite on red", "#f2b65a on #454b5e",
	"bold underline #7ee08a",
	"bold dim italic underline blink reverse hidden strikethrough #ff7a85 on #0c0e16",
	"#8b8cf9/105/magenta", "#8b8cf9//magenta", "#8b8cf9/none/none", "bold #8b8cf9/none/none",
	"208//red on #6fb1ff/75/none",
}

var goldenTexts = []string{
	"plain",
	"",
	"two\nlines",
	"windows\r\nline breaks\r\n",
	"trailing newline\n",
	"\n\nblank lines around\n\n",
	"nested \x1b[1;32mgreen\x1b[22;39m text",
	"reset \x1b[0m inside",
	"tab\tand unicode: ä 世界 \U0001f3a8",
}

func TestApplyGolden(t *testing.T) {
	for _, level := range []Level{LevelNone, LevelMono, Level16, Level256, LevelTrueColor} {
		t.Run(level.String(), func(t *testing.T) {
			var b strings.Builder

			for _, def := range goldenStyles {
				style, err := ParseStyle(def)
				if err != nil {
					t.Fatalf("ParseStyle(%q) error = %v; want nil", def, err)
				}

				fmt.Fprintf(&b, "# %s\n", def)

				for _, text := range goldenTexts {
					fmt.Fprintf(&b, "%q\n\t%q\n", text, style.Apply(level, text))
				}

				b.WriteByte('\n')
			}

			compareGolden(t, "apply_"+level.String()+".golden", b.String())
		})
	}
}

// compareGolden compares got with the golden file of that name in
// testdata, or writes the file when the test runs with -update.
func compareGolden(t *testing.T, name, got string) {
	t.Helper()

	dir, err := os.OpenRoot("testdata")
	if err != nil {
		t.Fatal(err)
	}

	defer closeFile(t, dir)

	if *update {
		if writeErr := dir.WriteFile(name, []byte(got), 0o600); writeErr != nil {
			t.Fatal(writeErr)
		}

		return
	}

	want, err := dir.ReadFile(name)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write the file)", err)
	}

	if got != string(want) {
		t.Errorf("output differs from testdata/%s (run the test with -update after reviewing the change); got:\n%s", name, got)
	}
}

func FuzzParseStyle(f *testing.F) {
	for _, seed := range []string{
		"", "none", "bold", "#8b8cf9", "bold underline red on 236", "italic on brightblack",
		"on red", "red bold", "bold none on red", "red green", "on", "red on",
		"on red on blue", "bold bold", "blinking", "  BOLD\tRed  ON\n#FFF ",
		"bold dim italic underline blink reverse hidden strikethrough #8b8cf9/105/blue on #000/16/black",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		st, err := ParseStyle(s)
		if err != nil {
			if !errors.Is(err, ErrSyntax) || st != (Style{}) {
				t.Fatalf("ParseStyle(%q) = %v, %v; want the zero Style and an error that wraps ErrSyntax", s, st, err)
			}

			return
		}

		if back, err := ParseStyle(st.String()); err != nil || back != st {
			t.Fatalf("ParseStyle(%q) = %v, and ParseStyle(%q) = %v, %v; want the same style", s, st, st.String(), back, err)
		}
	})
}

func FuzzApply(f *testing.F) {
	styles := make([]Style, len(goldenStyles))

	for i, def := range goldenStyles {
		st, err := ParseStyle(def)
		if err != nil {
			f.Fatalf("ParseStyle(%q) error = %v; want nil", def, err)
		}

		styles[i] = st
	}

	for i, text := range append(goldenTexts,
		"a\x1b[38;5;39mx\x1b[39mb", "a\x1b[38:2::1:2:3mx", "a\x1b[39m\x1b[2Kb", "a\x1b[1;mb",
		"\x1b]0;title\nb\ac", "a\x1b[38;5", "a\r\r\n\x1b", "\x1b[0;0;0m\x1b[m",
	) {
		f.Add(uint8(i), uint8(i), text)
	}

	f.Fuzz(func(t *testing.T, styleIndex, levelIndex uint8, text string) {
		style := styles[int(styleIndex)%len(styles)]
		level := Level(levelIndex % uint8(LevelTrueColor+1))

		got := style.Apply(level, text)

		if level == LevelNone && got != text {
			t.Fatalf("(%v).Apply(none, %q) = %q; want the text unchanged", style, text, got)
		}

		inLines, outLines := strings.Split(text, "\n"), strings.Split(got, "\n")
		if len(inLines) != len(outLines) {
			t.Fatalf("(%v).Apply(%v, %q) = %q with %d lines; want %d", style, level, text, got, len(outLines), len(inLines))
		}

		// Styling adds sequences and takes no text away. A line that leaves
		// a string sequence such as an OSC open is the exception: for Strip
		// the string runs on into the next line, and Apply ends it with the
		// closing sequence of the line. Such a string also swallows a byte
		// added to the line, which is how the test finds it.
		for i, line := range inLines {
			if Strip(line+"\x00") != Strip(line)+"\x00" {
				continue
			}

			if plain := Strip(outLines[i]); plain != Strip(line) {
				t.Fatalf("(%v).Apply(%v, %q) = %q, a line that strips to %q; want %q", style, level, line, outLines[i], plain, Strip(line))
			}
		}

		// Each line is styled on its own.
		for i, line := range inLines {
			out := outLines[i]

			// A carriage return in front of a line break belongs to the
			// line break.
			if i < len(inLines)-1 {
				line, out = strings.TrimSuffix(line, "\r"), strings.TrimSuffix(out, "\r")
			}

			if want := style.Apply(level, line); out != want {
				t.Fatalf("(%v).Apply(%v, %q) has the line %q; want %q as for the line alone", style, level, text, outLines[i], want)
			}
		}
	})
}
