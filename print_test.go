package color

import (
	"bytes"
	"errors"
	"testing"
)

// failingWriter fails every write.
type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestFprint(t *testing.T) {
	style := NewStyle().WithForeground(Red).WithAttrs(Bold)

	tests := []struct {
		name  string
		print func(*bytes.Buffer) (int, error)
		plain string
		want  string // at Level16
	}{
		{"Style.Fprint", func(b *bytes.Buffer) (int, error) { return style.Fprint(b, "a", 1, 2, "b") }, "a1 2b", "\x1b[1;31ma1 2b\x1b[22;39m"},
		{"Style.Fprintln", func(b *bytes.Buffer) (int, error) { return style.Fprintln(b, "a", 1) }, "a 1\n", "\x1b[1;31ma 1\x1b[22;39m\n"},
		{"Style.Fprintf", func(b *bytes.Buffer) (int, error) { return style.Fprintf(b, "%03d\n%s", 7, "x") }, "007\nx", "\x1b[1;31m007\x1b[22;39m\n\x1b[1;31mx\x1b[22;39m"},
		{"Color.Fprint", func(b *bytes.Buffer) (int, error) { return Red.Fprint(b, "a", 1, 2, "b") }, "a1 2b", "\x1b[31ma1 2b\x1b[39m"},
		{"Color.Fprintln", func(b *bytes.Buffer) (int, error) { return Red.Fprintln(b, "a", 1) }, "a 1\n", "\x1b[31ma 1\x1b[39m\n"},
		{"Color.Fprintf", func(b *bytes.Buffer) (int, error) { return Red.Fprintf(b, "%03d", 7) }, "007", "\x1b[31m007\x1b[39m"},
		{"None.Fprint", func(b *bytes.Buffer) (int, error) { return None.Fprint(b, "a") }, "a", "a"},
		{"zero Style.Fprintln", func(b *bytes.Buffer) (int, error) { return NewStyle().Fprintln(b) }, "\n", "\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(ResetLevel)

			// A buffer is no terminal, so the text arrives plain.
			var buf bytes.Buffer

			n, err := tt.print(&buf)
			if got := buf.String(); got != tt.plain || n != len(tt.plain) || err != nil {
				t.Errorf("%s to a buffer wrote %q and returned %d, %v; want %q, %d, nil", tt.name, got, n, err, tt.plain, len(tt.plain))
			}

			SetLevel(Level16)
			buf.Reset()

			n, err = tt.print(&buf)
			if got := buf.String(); got != tt.want || n != len(tt.want) || err != nil {
				t.Errorf("%s at level 16 wrote %q and returned %d, %v; want %q, %d, nil", tt.name, got, n, err, tt.want, len(tt.want))
			}
		})
	}
}

func TestFprintError(t *testing.T) {
	want := errors.New("disk full")
	w := failingWriter{want}

	if _, err := Red.Fprint(w, "x"); !errors.Is(err, want) {
		t.Errorf("Red.Fprint to a failing writer: error = %v; want %v", err, want)
	}

	if _, err := NewStyle().Fprintf(w, "x"); !errors.Is(err, want) {
		t.Errorf("Style.Fprintf to a failing writer: error = %v; want %v", err, want)
	}
}

func TestSprint(t *testing.T) {
	t.Cleanup(ResetLevel)

	// Standard output is a pipe under go test, but not when somebody runs
	// the test binary by hand. A dumb terminal gets plain text either way.
	t.Setenv("TERM", "dumb")

	style := NewStyle().WithBackground(Blue)

	tests := []struct {
		name  string
		got   func() string
		plain string
		want  string // at LevelTrueColor
	}{
		{"Style.Sprint", func() string { return style.Sprint("a", 1, 2) }, "a1 2", "\x1b[44ma1 2\x1b[49m"},
		{"Style.Sprintln", func() string { return style.Sprintln("a", 1) }, "a 1\n", "\x1b[44ma 1\x1b[49m\n"},
		{"Style.Sprintf", func() string { return style.Sprintf("%5.1f%%", 12.34) }, " 12.3%", "\x1b[44m 12.3%\x1b[49m"},
		{"Color.Sprint", func() string { return Hex(0x8B8CF9).Sprint("a") }, "a", "\x1b[38;2;139;140;249ma\x1b[39m"},
		{"Color.Sprintln", func() string { return Green.Sprintln("a") }, "a\n", "\x1b[32ma\x1b[39m\n"},
		{"Color.Sprintf", func() string { return Green.Sprintf("%q", "a") }, `"a"`, "\x1b[32m\"a\"\x1b[39m"},
	}

	for _, tt := range tests {
		ResetLevel()

		if got := tt.got(); got != tt.plain {
			t.Errorf("%s on a dumb terminal = %q; want %q", tt.name, got, tt.plain)
		}

		SetLevel(LevelTrueColor)

		if got := tt.got(); got != tt.want {
			t.Errorf("%s at level truecolor = %q; want %q", tt.name, got, tt.want)
		}
	}
}
