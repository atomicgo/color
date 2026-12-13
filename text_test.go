package color

import (
	"strings"
	"testing"
)

func TestStrip(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "plain", "plain"},
		{"empty", "", ""},
		{"colors", "\x1b[1;31mhi\x1b[0m", "hi"},
		{"hyperlink", "\x1b]8;;https://x\x1b\\link\x1b]8;;\x1b\\", "link"},
		{"hyperlink with BEL", "\x1b]8;;https://x\alink\x1b]8;;\a", "link"},
		{"window title", "\x1b]0;title\atext", "text"},
		{"OSC cancelled by ESC", "\x1b]0;a\x1bb\atext", "\atext"},
		{"charset and save cursor", "\x1b(Btext\x1b7", "text"},
		{"cut off CSI", "text\x1b[38;5", "text"},
		{"cut off CSI after intermediate", "text\x1b[1 ", "text"},
		{"DCS", "\x1bP1$r0m\x1b\\text", "text"},
		{"DCS does not end at BEL", "\x1bPa\ab\x1b\\text", "text"},
		{"SOS, PM and APC", "\x1bXa\x1b\\b\x1b^c\x1b\\d\x1b_e\x1b\\f", "bdf"},
		{"cut off OSC", "a\x1b]8;;http://x", "a"},
		{"cut off OSC takes the following lines", "a\x1b]0;t\nline2", "a"},
		{"cut off DCS", "a\x1bPq#0", "a"},
		{"lone ESC at the end", "a\x1b", "a"},
		{"ESC ESC", "a\x1b\x1b[31mb", "ab"},
		{"cursor and erase", "\x1b[?25l\x1b[2K\rx", "\rx"},
		{"control byte ends a CSI", "\x1b[31\x01m", "\x01m"},
		{"colon parameters and UTF-8", "é\x1b[4:3mü", "éü"},
		{"CSI with intermediate", "a\x1b[1 qb", "ab"},
		{"CSI ending in ~", "a\x1b[200~b\x1b[201~", "ab"},
		{"nF sequence ending in ~", "a\x1b(~b", "ab"},
		{"private CSI", "a\x1b[>4;2mb\x1b[<u", "ab"},
		{"two byte sequences", "\x1bMa\x1b=b\x1bcc", "abc"},
		{"nF sequence", "a\x1b #8b", "ab"},
		{"cut off nF sequence", "a\x1b #", "a"},
		{"ESC and a control byte", "a\x1b\nb", "a\nb"},
		{"ESC and DEL", "a\x1b\x7fb", "a\x7fb"},
		{"ESC and a UTF-8 byte", "a\x1bé", "aé"},
		{"C1 bytes are text", "a\u009b31mb", "a\u009b31mb"},
		{"only sequences", "\x1b[1m\x1b[0m", ""},
		{"newlines stay", "\x1b[31ma\x1b[39m\n\x1b[31mb\x1b[39m\r\n", "a\nb\r\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Strip(tt.in); got != tt.want {
				t.Errorf("Strip(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestStripAllocations(t *testing.T) {
	plain := strings.Repeat("no escape sequence in here, ", 40000) // above 1 MB

	if got := Strip(plain); got != plain {
		t.Errorf("Strip of %d bytes without ESC changed the text", len(plain))
	}

	if allocs := testing.AllocsPerRun(10, func() { Strip(plain) }); allocs != 0 {
		t.Errorf("Strip of %d bytes without ESC allocates %v times; want 0", len(plain), allocs)
	}
}

func TestHyperlink(t *testing.T) {
	tests := []struct {
		name  string
		level Level
		text  string
		url   string
		want  string
	}{
		{"link", Level16, "docs", "https://pterm.sh", "\x1b]8;;https://pterm.sh\x1b\\docs\x1b]8;;\x1b\\"},
		{"mono", LevelMono, "docs", "https://pterm.sh", "\x1b]8;;https://pterm.sh\x1b\\docs\x1b]8;;\x1b\\"},
		{"256", Level256, "docs", "https://pterm.sh", "\x1b]8;;https://pterm.sh\x1b\\docs\x1b]8;;\x1b\\"},
		{"truecolor", LevelTrueColor, "docs", "https://pterm.sh", "\x1b]8;;https://pterm.sh\x1b\\docs\x1b]8;;\x1b\\"},
		{"none", LevelNone, "docs", "https://pterm.sh", "docs"},
		{"empty url", Level16, "docs", "", "docs"},
		{"empty text", Level16, "", "https://pterm.sh", ""},
		{"space", Level16, "docs", "https://pterm.sh/a b", "\x1b]8;;https://pterm.sh/a%20b\x1b\\docs\x1b]8;;\x1b\\"},
		{"lines", LevelMono, "a\nb", "https://x", "\x1b]8;;https://x\x1b\\a\x1b]8;;\x1b\\\n\x1b]8;;https://x\x1b\\b\x1b]8;;\x1b\\"},
		{"empty lines and CRLF", Level16, "a\r\n\nb\n", "u", "\x1b]8;;u\x1b\\a\x1b]8;;\x1b\\\r\n\n\x1b]8;;u\x1b\\b\x1b]8;;\x1b\\\n"},
		{"url keeps its own escapes", Level16, "t", "https://x/a%20b?q=1&r=%C3%A9#f", "\x1b]8;;https://x/a%20b?q=1&r=%C3%A9#f\x1b\\t\x1b]8;;\x1b\\"},
		{"styled text", Level16, "\x1b[31mred\x1b[39m", "u", "\x1b]8;;u\x1b\\\x1b[31mred\x1b[39m\x1b]8;;\x1b\\"},

		// An inner link ends with a close, after which the outer link
		// opens again.
		{"nested", Level16, "a" + Hyperlink(Level16, "b", "in") + "c", "out", "\x1b]8;;out\x1b\\a\x1b]8;;in\x1b\\b\x1b]8;;\x1b\\\x1b]8;;out\x1b\\c\x1b]8;;\x1b\\"},
		{"nested at the end", Level16, "a" + Hyperlink(Level16, "b", "in"), "out", "\x1b]8;;out\x1b\\a\x1b]8;;in\x1b\\b\x1b]8;;\x1b\\\x1b]8;;\x1b\\"},
		{"nested close with BEL and an id", Level16, "\x1b]8;id=1;in\ab\x1b]8;id=1;\ac", "out", "\x1b]8;;out\x1b\\\x1b]8;id=1;in\ab\x1b]8;id=1;\a\x1b]8;;out\x1b\\c\x1b]8;;\x1b\\"},
		{"two inner links", Level16, Hyperlink(Level16, "a", "1") + Hyperlink(Level16, "b", "2") + "c", "out", "\x1b]8;;out\x1b\\\x1b]8;;1\x1b\\a\x1b]8;;\x1b\\\x1b]8;;out\x1b\\\x1b]8;;2\x1b\\b\x1b]8;;\x1b\\\x1b]8;;out\x1b\\c\x1b]8;;\x1b\\"},
		{"other OSC is no close", Level16, "a\x1b]0;title\ab", "out", "\x1b]8;;out\x1b\\a\x1b]0;title\ab\x1b]8;;\x1b\\"},
		{"nested over lines", Level16, "a" + Hyperlink(Level16, "b\nc", "in") + "d", "out", "\x1b]8;;out\x1b\\a\x1b]8;;in\x1b\\b\x1b]8;;\x1b\\\x1b]8;;\x1b\\\n\x1b]8;;out\x1b\\\x1b]8;;in\x1b\\c\x1b]8;;\x1b\\\x1b]8;;out\x1b\\d\x1b]8;;\x1b\\"},

		// A URL must not be able to end the sequence and talk to the
		// terminal: ESC, BEL and every other control byte are encoded.
		{"sequence injection with ST", Level16, "t", "http://x\x1b\\\x1b[2Jé", "\x1b]8;;http://x%1B\\%1B[2J%C3%A9\x1b\\t\x1b]8;;\x1b\\"},
		{"sequence injection with BEL", Level16, "t", "http://x\a\x1b]0;owned\a", "\x1b]8;;http://x%07%1B]0;owned%07\x1b\\t\x1b]8;;\x1b\\"},
		{"control bytes", Level16, "t", "a\x00b\nc\rd\te\x7ff", "\x1b]8;;a%00b%0Ac%0Dd%09e%7Ff\x1b\\t\x1b]8;;\x1b\\"},
		{"C1 control", Level16, "t", "a\u009cb", "\x1b]8;;a%C2%9Cb\x1b\\t\x1b]8;;\x1b\\"},
		{"invalid UTF-8", Level16, "t", "a\xff\x9cb", "\x1b]8;;a%FF%9Cb\x1b\\t\x1b]8;;\x1b\\"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Hyperlink(tt.level, tt.text, tt.url)
			if got != tt.want {
				t.Errorf("Hyperlink(%v, %q, %q) = %q; want %q", tt.level, tt.text, tt.url, got, tt.want)
			}

			if plain := Strip(got); plain != Strip(tt.text) {
				t.Errorf("Strip(Hyperlink(%v, %q, %q)) = %q; want %q", tt.level, tt.text, tt.url, plain, Strip(tt.text))
			}
		})
	}
}

// TestHyperlinkURLBytes checks the escaping for every byte value: the URL
// part of the sequence holds printable ASCII only.
func TestHyperlinkURLBytes(t *testing.T) {
	for b := range 256 {
		url := "u" + string([]byte{byte(b)})
		got := Hyperlink(Level16, "t", url)

		inner, ok := strings.CutPrefix(got, "\x1b]8;;")
		if !ok {
			t.Fatalf("Hyperlink(16, \"t\", %q) = %q; want it to start with the OSC 8 opener", url, got)
		}

		inner, _, ok = strings.Cut(inner, "\x1b\\t\x1b]8;;\x1b\\")
		if !ok {
			t.Fatalf("Hyperlink(16, \"t\", %q) = %q; want it to end with the text and the closing sequence", url, got)
		}

		for i := range len(inner) {
			if inner[i] < 0x21 || inner[i] > 0x7e {
				t.Errorf("Hyperlink(16, \"t\", %q) has byte %#x in the URL; want printable ASCII", url, inner[i])
			}
		}

		if printable := b >= 0x21 && b <= 0x7e; printable && inner != url {
			t.Errorf("Hyperlink(16, \"t\", %q) wrote the URL as %q; want it unchanged", url, inner)
		}
	}
}

func FuzzStrip(f *testing.F) {
	for _, seed := range []string{
		"", "plain", "\x1b[1;31mhi\x1b[0m", "\x1b]8;;https://x\x1b\\link\x1b]8;;\x1b\\",
		"\x1b]0;title\atext", "\x1b]0;a\x1bb\atext", "\x1b(Btext\x1b7", "text\x1b[38;5",
		"\x1bP1$r0m\x1b\\text", "a\x1b]8;;http://x", "a\x1b", "a\x1b\x1b[31mb",
		"\x1b[?25l\x1b[2K\rx", "\x1b[31\x01m", "é\x1b[4:3mü", "a\x1b #8b", "\x1bXa\x1b\\b",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		got := Strip(s)

		if strings.IndexByte(got, esc) >= 0 {
			t.Fatalf("Strip(%q) = %q; want no ESC in it", s, got)
		}

		if again := Strip(got); again != got {
			t.Fatalf("Strip(Strip(%q)) = %q; want %q", s, again, got)
		}

		if len(got) > len(s) {
			t.Fatalf("Strip(%q) = %q; want it no longer than the input", s, got)
		}

		if strings.IndexByte(s, esc) < 0 && got != s {
			t.Fatalf("Strip(%q) = %q; want text without ESC unchanged", s, got)
		}
	})
}
