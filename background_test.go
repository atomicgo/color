package color

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseColorFGBG(t *testing.T) {
	tests := []struct {
		in   string
		want Color
		ok   bool
	}{
		{"15;0", Black, true},
		{"0;15", BrightWhite, true},
		{"0;default;15", BrightWhite, true},
		{"12;8", BrightBlack, true},
		{"0;7", White, true},
		{"7;00", Black, true},
		{"default;default", None, false},
		{"", None, false},
		{"7", None, false},
		{"1;2;3;4", None, false},
		{"0;16", None, false},
		{"0;255", None, false},
		{"0;-1", None, false},
		{"0;", None, false},
		{"0;1x", None, false},
		{"0; 1", None, false},
	}

	for _, tt := range tests {
		got, ok := parseColorFGBG(tt.in)
		if got != tt.want || ok != tt.ok {
			t.Errorf("parseColorFGBG(%q) = %v, %v; want %v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}

	// The three examples of the documentation, as a caller sees them.
	for in, dark := range map[string]bool{"15;0": true, "0;15": false, "12;8": true} {
		if c, _ := parseColorFGBG(in); c.IsDark() != dark {
			t.Errorf("parseColorFGBG(%q).IsDark() = %v; want %v", in, c.IsDark(), dark)
		}
	}
}

func TestParseOSC11(t *testing.T) {
	tests := []struct {
		in   string
		want Color
		ok   bool
	}{
		{"rgb:1e1e/1e1e/2e2e", Hex(0x1E1E2E), true},
		{"rgb:ff/ff/ff", Hex(0xFFFFFF), true},
		{"rgb:FFFF/0000/8080", Hex(0xFF0080), true},
		{"rgb:f/0/8", Hex(0xFF0088), true},
		{"rgb:fff/800/000", Hex(0xFF8000), true},
		{"rgb:0000/0000/0000", Hex(0x000000), true},
		{"rgb:7fff/8000/80ff", Hex(0x7F8080), true},
		{"rgba:0000/0000/0000/ffff", Hex(0x000000), true},
		{"rgba:1e1e/1e1e/2e2e/8000", Hex(0x1E1E2E), true},
		{"#1e1e2e", Hex(0x1E1E2E), true},
		{"#1E1E2E", Hex(0x1E1E2E), true},
		// The digits of the # forms are the high bits of the channel.
		{"#fff", Hex(0xF0F0F0), true},
		{"#1e2", Hex(0x10E020), true},
		{"#1e01e02e0", Hex(0x1E1E2E), true},
		{"#1e101e102e10", Hex(0x1E1E2E), true},
		{"#FFFFFFFFFFFF", Hex(0xFFFFFF), true},
		{"RGB:1e1e/1e1e/2e2e", Hex(0x1E1E2E), true},
		{"RGBA:1e1e/1e1e/2e2e/FFFF", Hex(0x1E1E2E), true},
		{"rgba:1e1e/1e1e/2e2e/zz", None, false},
		{"rgba:1e1e/1e1e/2e2e/", None, false},
		{"rgba:1e1e/1e1e/2e2e/12345", None, false},
		{"#1e1e", None, false},
		{"#1e1e2e1e2e", None, false},
		{"#1e1e2e1e2e1e2", None, false},
		{"#", None, false},
		{"", None, false},
		{"rgb:", None, false},
		{"rgb:1e1e/1e1e", None, false},
		{"rgb:1e1e/1e1e/2e2e/ffff", None, false},
		{"rgba:1e1e/1e1e/2e2e", None, false},
		{"rgb:zz/00/00", None, false},
		{"rgb:12345/0/0", None, false},
		{"rgb://", None, false},
		{"rgb:+1/0/0", None, false},
		{"hsl:1/2/3", None, false},
		{"#1e1e2", None, false},
		{"#1e1e2e1", None, false},
		{"#gggggg", None, false},
		{"#+1e1e2", None, false},
		{"1e1e2e", None, false},
	}

	for _, tt := range tests {
		got, ok := parseOSC11(tt.in)
		if got != tt.want || ok != tt.ok {
			t.Errorf("parseOSC11(%q) = %v, %v; want %v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestReplyParser(t *testing.T) {
	const (
		da     = "\x1b[?62;22c"
		answer = "\x1b]11;rgb:1e1e/1e1e/2e2e\x1b\\"
	)

	dark := Hex(0x1E1E2E)

	tests := []struct {
		name     string
		in       string
		want     Color
		hasColor bool
		done     bool
		overflow bool
		key      replyKey
		rest     string // input after the byte that ended the exchange
	}{
		{name: "xterm", in: answer + da, want: dark, hasColor: true, done: true},
		{name: "VTE with BEL", in: "\x1b]11;rgb:ffff/ffff/ffff\a\x1b[?65;1;9c", want: Hex(0xFFFFFF), hasColor: true, done: true},
		{name: "kitty", in: "\x1b]11;rgb:1818/1818/1818\x1b\\\x1b[?62;c", want: Hex(0x181818), hasColor: true, done: true},
		{name: "urxvt with a bare ESC", in: "\x1b]11;rgb:0000/0000/0000\x1b\x1b[?1;2c", want: Hex(0x000000), hasColor: true, done: true},
		{name: "bare ESC shared with the next answer", in: "\x1b]11;rgb:0000/0000/0000\x1b[?1;2c", want: Hex(0x000000), hasColor: true, done: true},
		{name: "rgba", in: "\x1b]11;rgba:1e1e/1e1e/2e2e/ffff\x1b\\" + da, want: dark, hasColor: true, done: true},
		{name: "hex form", in: "\x1b]11;#1e1e2e\a" + da, want: dark, hasColor: true, done: true},
		{name: "device attributes only", in: da, done: true},
		{name: "another OSC first", in: "\x1b]10;rgb:ffff/ffff/ffff\x1b\\" + answer + da, want: dark, hasColor: true, done: true},
		{name: "unreadable color", in: "\x1b]11;unknown\x1b\\" + da, done: true},
		{name: "last color wins", in: answer + "\x1b]11;#ffffff\a" + da, want: Hex(0xFFFFFF), hasColor: true, done: true},
		{name: "nothing after the end is read", in: answer + da + "ls\n", want: dark, hasColor: true, done: true, rest: "ls\n"},
		{name: "second device attributes are not read", in: da + da, done: true, rest: da},

		{name: "keys before the answer", in: "ls -la" + answer + da, want: dark, hasColor: true, done: true},
		{name: "keys between the answers", in: answer + "q" + da, want: dark, hasColor: true, done: true},
		{name: "arrow key", in: "\x1b[A" + answer + da, want: dark, hasColor: true, done: true},
		{name: "alt key", in: "\x1bx" + answer + da, want: dark, hasColor: true, done: true},
		{name: "function key", in: "\x1bOP" + answer + da, want: dark, hasColor: true, done: true},
		{name: "ESC key then answer", in: "\x1b" + answer + da, want: dark, hasColor: true, done: true},
		{name: "cursor position report", in: "\x1b[12;40R" + answer + da, want: dark, hasColor: true, done: true},
		{name: "secondary device attributes", in: "\x1b[>1;10;0c" + answer + da, want: dark, hasColor: true, done: true},
		{name: "CSI cut off by an answer", in: "\x1b[12" + answer + da, want: dark, hasColor: true, done: true},
		{name: "OSC cut off by an answer", in: "\x1b]11;rgb:00" + answer + da, want: dark, hasColor: true, done: true},
		{name: "OSC cut off by an OSC", in: "\x1b]52;x\x1b]11;#1e1e2e\a" + da, want: dark, hasColor: true, done: true},

		{name: "interrupt", in: "\x03" + answer + da, want: dark, hasColor: true, done: true, key: keyInterrupt},
		{name: "quit", in: answer + "\x1c" + da, want: dark, hasColor: true, done: true, key: keyQuit},
		{name: "suspend", in: "\x1a" + da, done: true, key: keySuspend},
		{name: "first signal key wins", in: "\x1a\x03\x1c" + da, done: true, key: keySuspend},
		{name: "signal key and no answer", in: "abc\x03", key: keyInterrupt},
		{name: "signal byte inside a string is data", in: "\x1b]11;\x03\a" + da, done: true},
		{name: "signal key after ESC", in: "\x1b\x03" + answer + da, want: dark, hasColor: true, done: true, key: keyInterrupt},
		{name: "signal key inside a CSI", in: "\x1b[\x03" + answer + da, want: dark, hasColor: true, done: true, key: keyInterrupt},
		{name: "suspend key inside a CSI", in: "\x1b[1\x1a" + da, done: true, key: keySuspend},

		{name: "no answer", in: ""},
		{name: "answer without the end", in: answer, want: dark, hasColor: true},
		{name: "keys only", in: "hello"},
		{name: "too much input", in: strings.Repeat("x", maxReplyBytes), overflow: true},
		{name: "too much input after the color", in: answer + strings.Repeat("x", maxReplyBytes), want: dark, hasColor: true, overflow: true, rest: strings.Repeat("x", len(answer))},
		{name: "oversized OSC", in: "\x1b]11;" + strings.Repeat("f", maxOSCBytes+1) + "\a" + da, done: true},
		// The OSC limit drops the string, and what follows is keys again.
		{name: "OSC at the limit", in: "\x1b]" + strings.Repeat("x", maxOSCBytes) + "y\x03" + da, done: true, key: keyInterrupt},
		{name: "OSC below the limit", in: "\x1b]" + strings.Repeat("x", maxOSCBytes-2) + "y\x03\a" + da, done: true},
		{name: "oversized CSI", in: "\x1b[?" + strings.Repeat("1", maxCSIBytes) + "c" + answer + da, want: dark, hasColor: true, done: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newReplyParser(0x03, 0x1c, 0x1a)

			var (
				done, overflow bool
				read           int
			)

			// The answer arrives byte by byte, as readReply reads it.
			for read < len(tt.in) && !done && !overflow {
				done, overflow = p.feed(tt.in[read])
				read++
			}

			if done != tt.done || overflow != tt.overflow {
				t.Errorf("feed(%q) done, overflow = %v, %v; want %v, %v", tt.in, done, overflow, tt.done, tt.overflow)
			}

			if p.color != tt.want || p.hasColor != tt.hasColor {
				t.Errorf("feed(%q) color = %v, %v; want %v, %v", tt.in, p.color, p.hasColor, tt.want, tt.hasColor)
			}

			if p.key != tt.key {
				t.Errorf("feed(%q) key = %v; want %v", tt.in, p.key, tt.key)
			}

			if rest := tt.in[read:]; rest != tt.rest {
				t.Errorf("feed(%q) left %q unread; want %q", tt.in, rest, tt.rest)
			}
		})
	}
}

func TestReplyParserWithoutSignalKeys(t *testing.T) {
	p := newReplyParser(noKey, noKey, noKey)

	for _, c := range []byte("\x00\x03\x1a\x1c\xff") {
		p.feed(c)
	}

	if p.key != keyNone {
		t.Errorf("key after control bytes with signal keys off = %v; want none", p.key)
	}
}

func TestAskableTerm(t *testing.T) {
	tests := []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{"TERM": "xterm-256color"}, true},
		{map[string]string{"TERM": "tmux-256color", "TMUX": "/tmp/tmux"}, true},
		{map[string]string{"TERM": "screen"}, true},
		{map[string]string{}, false},
		{map[string]string{"TERM": "dumb"}, false},
		{map[string]string{"TERM": "DUMB"}, false},
		{map[string]string{"TERM": "linux"}, false},
		{map[string]string{"TERM": "eterm-color"}, false},
		{map[string]string{"TERM": "screen", "STY": "123.pts-0"}, false},
		{map[string]string{"TERM": "xterm-256color", "STY": "123.pts-0"}, false},
	}

	for _, tt := range tests {
		if got := askableTerm(env(tt.env)); got != tt.want {
			t.Errorf("askableTerm(%v) = %v; want %v", tt.env, got, tt.want)
		}
	}
}

// TestQueryBackgroundNotAsked covers the guards that need no terminal: the
// terminal is not asked, so nothing is written, and COLORFGBG decides.
func TestQueryBackgroundNotAsked(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()

	xterm := map[string]string{"TERM": "xterm-256color"}

	tests := []struct {
		name    string
		timeout time.Duration
		env     map[string]string
		pipes   bool // use the pipe in place of plain buffers
		want    Color
		wantErr error
	}{
		{name: "not a terminal", timeout: time.Hour, env: xterm, wantErr: errors.ErrUnsupported},
		{name: "pipes", timeout: time.Hour, env: xterm, pipes: true, wantErr: errors.ErrUnsupported},
		{name: "zero timeout", timeout: 0, env: xterm, pipes: true, wantErr: errors.ErrUnsupported},
		{name: "negative timeout", timeout: -time.Second, env: xterm, wantErr: errors.ErrUnsupported},
		{name: "dumb terminal", timeout: time.Hour, env: map[string]string{"TERM": "dumb"}, pipes: true, wantErr: errors.ErrUnsupported},
		{name: "screen", timeout: time.Hour, env: map[string]string{"TERM": "screen", "STY": "1.pts-0"}, pipes: true, wantErr: errors.ErrUnsupported},
		{name: "no TERM", timeout: time.Hour, env: map[string]string{}, wantErr: errors.ErrUnsupported},
		{name: "COLORFGBG dark", timeout: time.Hour, env: map[string]string{"TERM": "xterm", "COLORFGBG": "15;0"}, want: Black},
		{name: "COLORFGBG light", timeout: 0, env: map[string]string{"COLORFGBG": "0;default;15"}, pipes: true, want: BrightWhite},
		{name: "COLORFGBG unknown", timeout: 0, env: map[string]string{"COLORFGBG": "default;default"}, wantErr: errors.ErrUnsupported},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				buf bytes.Buffer
				got Color
			)

			if tt.pipes {
				got, err = queryBackground(r, w, tt.timeout, env(tt.env))
			} else {
				got, err = queryBackground(strings.NewReader("typed ahead"), &buf, tt.timeout, env(tt.env))
			}

			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("queryBackground = %v, %v; want %v, %v", got, err, tt.want, tt.wantErr)
			}

			if err != nil && !strings.HasPrefix(err.Error(), "color: query background: ") {
				t.Errorf("queryBackground error = %q; want the prefix %q", err, "color: query background: ")
			}

			if buf.Len() != 0 {
				t.Errorf("queryBackground wrote %q; want nothing", buf.String())
			}
		})
	}

	// Closing the write end shows whether anything went into the pipe.
	closeFile(t, w)

	if data, err := io.ReadAll(r); len(data) != 0 || err != nil {
		t.Errorf("the output pipe holds %q, read error %v; want nothing", data, err)
	}
}

// TestQueryBackgroundExported runs the exported function, which reads the
// real environment. TestMain cleared it, so the test sets what it needs.
func TestQueryBackgroundExported(t *testing.T) {
	var buf bytes.Buffer

	got, err := QueryBackground(strings.NewReader(""), &buf, time.Hour)
	if got != None || !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("QueryBackground without a terminal = %v, %v; want none, unsupported", got, err)
	}

	t.Setenv("COLORFGBG", "0;15")

	got, err = QueryBackground(strings.NewReader(""), &buf, time.Hour)
	if got != BrightWhite || err != nil {
		t.Errorf("QueryBackground with COLORFGBG=0;15 = %v, %v; want brightwhite, nil", got, err)
	}

	if buf.Len() != 0 {
		t.Errorf("QueryBackground wrote %q; want nothing", buf.String())
	}
}
