package color

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"sync"
	"testing"
	"time"
)

func TestDetectMatrix(t *testing.T) {
	var (
		tty     = probe{terminal: true}
		pipe    = probe{}
		console = probe{terminal: true, windows: true, console: LevelTrueColor}
		old     = probe{terminal: true, windows: true, console: Level256}
		legacy  = probe{legacy: true, windows: true}
		msys    = probe{terminal: true, windows: true}
		winPipe = probe{windows: true}
	)

	tests := []struct {
		name string
		env  map[string]string
		p    probe
		want Level
	}{
		{"pipe", map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, pipe, LevelNone},
		{"xterm-256color", map[string]string{"TERM": "xterm-256color"}, tty, Level256},
		{"COLORTERM", map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, tty, LevelTrueColor},
		{"COLORTERM 24bit", map[string]string{"TERM": "xterm", "COLORTERM": "24bit"}, tty, LevelTrueColor},
		{"COLORTERM in capitals", map[string]string{"TERM": "xterm", "COLORTERM": "TrueColor"}, tty, LevelTrueColor},
		{"COLORTERM with another value", map[string]string{"TERM": "xterm", "COLORTERM": "yes"}, tty, Level16},
		{"xterm", map[string]string{"TERM": "xterm"}, tty, Level16},
		{"TERM in capitals", map[string]string{"TERM": "XTERM-256COLOR"}, tty, Level256},
		{"linux console", map[string]string{"TERM": "linux"}, tty, Level16},
		{"dumb", map[string]string{"TERM": "dumb", "COLORTERM": "truecolor"}, tty, LevelNone},
		{"no TERM", map[string]string{}, tty, LevelNone},
		{"no TERM, CLICOLOR=1", map[string]string{"CLICOLOR": "1"}, tty, Level16},
		{"no TERM, COLORTERM", map[string]string{"COLORTERM": "truecolor"}, tty, LevelNone},
		{"kitty", map[string]string{"TERM": "xterm-kitty"}, tty, LevelTrueColor},
		{"ghostty", map[string]string{"TERM": "xterm-ghostty"}, tty, LevelTrueColor},
		{"alacritty", map[string]string{"TERM": "alacritty"}, tty, LevelTrueColor},
		{"wezterm", map[string]string{"TERM": "wezterm"}, tty, LevelTrueColor},
		{"foot", map[string]string{"TERM": "foot-extra"}, tty, LevelTrueColor},
		{"contour", map[string]string{"TERM": "contour"}, tty, LevelTrueColor},
		{"rio", map[string]string{"TERM": "rio"}, tty, LevelTrueColor},
		{"xterm-direct", map[string]string{"TERM": "xterm-direct"}, tty, LevelTrueColor},
		{"xterm-truecolor", map[string]string{"TERM": "xterm-truecolor"}, tty, LevelTrueColor},
		{"Apple Terminal", map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "Apple_Terminal"}, tty, Level256},
		{"iTerm", map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "iTerm.app"}, tty, LevelTrueColor},
		{"vscode", map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "vscode"}, tty, LevelTrueColor},
		{"Warp", map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "WarpTerminal"}, tty, LevelTrueColor},
		{"JetBrains", map[string]string{"TERM": "xterm-256color", "TERMINAL_EMULATOR": "JetBrains-JediTerm"}, tty, LevelTrueColor},
		{"ConEmu", map[string]string{"TERM": "xterm", "ConEmuANSI": "ON"}, tty, LevelTrueColor},
		{"ConEmu without ANSI", map[string]string{"TERM": "xterm", "ConEmuANSI": "OFF"}, tty, Level16},
		{"tmux", map[string]string{"TERM": "tmux-256color", "TERM_PROGRAM": "tmux", "TMUX": "/tmp/tmux"}, tty, Level256},
		{"tmux + COLORTERM", map[string]string{"TERM": "tmux-256color", "COLORTERM": "truecolor", "TMUX": "/tmp/tmux"}, tty, LevelTrueColor},
		{"tmux TERM=screen", map[string]string{"TERM": "screen", "TMUX": "/tmp/tmux"}, tty, Level16},
		{"screen", map[string]string{"TERM": "screen", "STY": "123.pts-0"}, tty, Level16},
		{"screen + COLORTERM", map[string]string{"TERM": "screen.xterm-256color", "COLORTERM": "truecolor", "STY": "123.pts-0"}, tty, Level256},
		{"screen + TERM_PROGRAM", map[string]string{"TERM": "screen", "TERM_PROGRAM": "iTerm.app", "STY": "123.pts-0"}, tty, Level16},

		{"NO_COLOR tty", map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor", "NO_COLOR": "1"}, tty, LevelMono},
		{"NO_COLOR pipe", map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1"}, pipe, LevelNone},
		{"NO_COLOR dumb", map[string]string{"TERM": "dumb", "NO_COLOR": "1"}, tty, LevelNone},
		{"NO_COLOR no TERM", map[string]string{"NO_COLOR": "1"}, tty, LevelNone},
		{"NO_COLOR=0 still counts", map[string]string{"TERM": "xterm", "NO_COLOR": "0"}, tty, LevelMono},
		{"NO_COLOR + FORCE_COLOR tty", map[string]string{"TERM": "xterm", "NO_COLOR": "1", "FORCE_COLOR": "3"}, tty, LevelMono},
		{"NO_COLOR + FORCE_COLOR pipe", map[string]string{"NO_COLOR": "1", "FORCE_COLOR": "1"}, pipe, LevelNone},
		{"NO_COLOR + CLICOLOR_FORCE pipe", map[string]string{"NO_COLOR": "1", "CLICOLOR_FORCE": "1"}, pipe, LevelNone},
		{"NO_COLOR + CLICOLOR_FORCE tty", map[string]string{"TERM": "xterm", "NO_COLOR": "1", "CLICOLOR_FORCE": "1"}, tty, LevelMono},
		{"NO_COLOR empty", map[string]string{"TERM": "xterm", "NO_COLOR": ""}, tty, Level16},

		{"FORCE_COLOR=1 pipe", map[string]string{"FORCE_COLOR": "1"}, pipe, Level16},
		{"FORCE_COLOR=true pipe", map[string]string{"FORCE_COLOR": "true"}, pipe, Level16},
		{"FORCE_COLOR=yes pipe", map[string]string{"FORCE_COLOR": "yes"}, pipe, Level16},
		{"FORCE_COLOR=2 pipe", map[string]string{"FORCE_COLOR": "2"}, pipe, Level256},
		{"FORCE_COLOR=3 pipe", map[string]string{"FORCE_COLOR": "3"}, pipe, LevelTrueColor},
		{"FORCE_COLOR=4 pipe", map[string]string{"FORCE_COLOR": "4"}, pipe, LevelTrueColor},
		{"FORCE_COLOR=10 pipe", map[string]string{"FORCE_COLOR": "10"}, pipe, LevelTrueColor},
		{"FORCE_COLOR huge pipe", map[string]string{"FORCE_COLOR": "99999999999999999999999"}, pipe, LevelTrueColor},
		{"FORCE_COLOR=02 pipe", map[string]string{"FORCE_COLOR": "02"}, pipe, Level256},
		{"FORCE_COLOR=00 pipe", map[string]string{"FORCE_COLOR": "00"}, pipe, LevelNone},
		{"FORCE_COLOR=-1 pipe", map[string]string{"FORCE_COLOR": "-1"}, pipe, Level16},
		{"FORCE_COLOR=1 pipe, 256 TERM", map[string]string{"TERM": "xterm-256color", "FORCE_COLOR": "1"}, pipe, Level256},
		{"FORCE_COLOR=2 pipe, COLORTERM", map[string]string{"TERM": "xterm", "COLORTERM": "truecolor", "FORCE_COLOR": "2"}, pipe, LevelTrueColor},
		{"FORCE_COLOR=3 tty, xterm", map[string]string{"TERM": "xterm", "FORCE_COLOR": "3"}, tty, LevelTrueColor},
		{"FORCE_COLOR=1 tty, COLORTERM", map[string]string{"TERM": "xterm", "COLORTERM": "truecolor", "FORCE_COLOR": "1"}, tty, LevelTrueColor},
		{"FORCE_COLOR=1 dumb", map[string]string{"TERM": "dumb", "FORCE_COLOR": "1"}, tty, Level16},
		{"FORCE_COLOR=1 no TERM", map[string]string{"FORCE_COLOR": "1"}, tty, Level16},
		{"FORCE_COLOR=0 tty", map[string]string{"TERM": "xterm-256color", "FORCE_COLOR": "0"}, tty, LevelMono},
		{"FORCE_COLOR=0 pipe", map[string]string{"FORCE_COLOR": "0"}, pipe, LevelNone},
		{"FORCE_COLOR=false pipe", map[string]string{"FORCE_COLOR": "false"}, pipe, LevelNone},
		{"FORCE_COLOR=FALSE tty", map[string]string{"TERM": "xterm", "FORCE_COLOR": "FALSE"}, tty, LevelMono},
		{"FORCE_COLOR=0 dumb", map[string]string{"TERM": "dumb", "FORCE_COLOR": "0"}, tty, LevelNone},
		{"FORCE_COLOR=0 + CLICOLOR_FORCE", map[string]string{"TERM": "xterm", "FORCE_COLOR": "0", "CLICOLOR_FORCE": "1"}, tty, LevelMono},
		{"FORCE_COLOR empty", map[string]string{"TERM": "xterm-256color", "FORCE_COLOR": ""}, pipe, LevelNone},
		{"FORCE_COLOR=1 GitHub Actions", map[string]string{"FORCE_COLOR": "1", "CI": "true", "GITHUB_ACTIONS": "true"}, pipe, LevelTrueColor},
		{"FORCE_COLOR=1 Gitea Actions", map[string]string{"FORCE_COLOR": "1", "GITEA_ACTIONS": "true"}, pipe, LevelTrueColor},
		{"FORCE_COLOR=1 CircleCI", map[string]string{"FORCE_COLOR": "1", "CIRCLECI": "true"}, pipe, LevelTrueColor},
		{"GitHub Actions, not forced", map[string]string{"CI": "true", "GITHUB_ACTIONS": "true"}, pipe, LevelNone},
		{"GitHub Actions variable on a tty", map[string]string{"TERM": "xterm", "GITHUB_ACTIONS": "true"}, tty, Level16},
		{"CI on tty", map[string]string{"TERM": "xterm-256color", "CI": "true"}, tty, Level256},

		{"CLICOLOR_FORCE=1 pipe", map[string]string{"CLICOLOR_FORCE": "1"}, pipe, Level16},
		{"CLICOLOR_FORCE=0 pipe", map[string]string{"CLICOLOR_FORCE": "0"}, pipe, LevelNone},
		{"CLICOLOR_FORCE=1 pipe, 256 TERM", map[string]string{"TERM": "xterm-256color", "CLICOLOR_FORCE": "1"}, pipe, Level256},
		{"CLICOLOR_FORCE=1 + CLICOLOR=0", map[string]string{"TERM": "xterm", "CLICOLOR_FORCE": "1", "CLICOLOR": "0"}, tty, Level16},
		{"CLICOLOR_FORCE=1 dumb", map[string]string{"TERM": "dumb", "CLICOLOR_FORCE": "1"}, tty, Level16},
		{"CLICOLOR=0 tty", map[string]string{"TERM": "xterm-256color", "CLICOLOR": "0"}, tty, LevelMono},
		{"CLICOLOR=0 pipe", map[string]string{"CLICOLOR": "0"}, pipe, LevelNone},
		{"CLICOLOR=0 no TERM", map[string]string{"CLICOLOR": "0"}, tty, LevelNone},
		{"CLICOLOR=1 pipe", map[string]string{"TERM": "xterm", "CLICOLOR": "1"}, pipe, LevelNone},
		{"CLICOLOR=1 tty", map[string]string{"TERM": "xterm-256color", "CLICOLOR": "1"}, tty, Level256},

		{"Windows Terminal", map[string]string{"WT_SESSION": "x"}, console, LevelTrueColor},
		{"Windows conhost", map[string]string{}, console, LevelTrueColor},
		{"Windows conhost old build", map[string]string{}, old, Level256},
		{"Windows Terminal old build", map[string]string{"WT_SESSION": "x"}, old, LevelTrueColor},
		{"Windows legacy console", map[string]string{}, legacy, LevelNone},
		{"Windows legacy console forced", map[string]string{"FORCE_COLOR": "1"}, legacy, LevelNone},
		{"Windows legacy console forced by CLICOLOR_FORCE", map[string]string{"CLICOLOR_FORCE": "1"}, legacy, LevelNone},
		{"Windows NO_COLOR", map[string]string{"NO_COLOR": "1"}, console, LevelMono},
		{"Windows CLICOLOR=0", map[string]string{"CLICOLOR": "0"}, console, LevelMono},
		{"Windows TERM=dumb", map[string]string{"TERM": "dumb"}, console, LevelNone},
		{"Git Bash mintty", map[string]string{"TERM": "xterm", "TERM_PROGRAM": "mintty"}, msys, LevelTrueColor},
		{"MSYS pty without TERM_PROGRAM", map[string]string{"TERM": "xterm-256color"}, msys, Level256},
		{"Windows pipe", map[string]string{}, winPipe, LevelNone},
		{"Windows pipe forced", map[string]string{"FORCE_COLOR": "1"}, winPipe, Level16},

		{"ssh, plain", map[string]string{"TERM": "xterm-256color", "SSH_TTY": "/dev/pts/1"}, tty, Level256},
		{"emacs shell", map[string]string{"TERM": "dumb", "INSIDE_EMACS": "30.1,comint"}, tty, LevelNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detect(env(tt.env), tt.p); got != tt.want {
				t.Errorf("detect(%v, %+v) = %v; want %v", tt.env, tt.p, got, tt.want)
			}
		})
	}
}

// closedFile is a file that was closed, so it has no descriptor left.
func closedFile(t *testing.T) *os.File {
	t.Helper()

	f, err := os.CreateTemp(t.TempDir(), "closed")
	if err != nil {
		t.Fatal(err)
	}

	closeFile(t, f)

	return f
}

// fdWriter has a descriptor behind an Fd method and no SyscallConn.
type fdWriter struct{ f *os.File }

func (w fdWriter) Write(p []byte) (int, error) { return w.f.Write(p) }
func (w fdWriter) Fd() uintptr                 { return w.f.Fd() }

func TestDetectWriters(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()
	defer w.Close()

	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	var nilFile *os.File

	writers := []struct {
		name string
		w    io.Writer
	}{
		{"bytes.Buffer", &bytes.Buffer{}},
		{"io.Discard", io.Discard},
		{"pipe", w},
		{"file", file},
		{"bufio.Writer around a pipe", bufio.NewWriter(w)},
		{"writer with Fd", fdWriter{file}},
		{"closed file", closedFile(t)},
		{"nil file", nilFile},
		{"nil writer", nil},
	}

	for _, tt := range writers {
		t.Run(tt.name, func(t *testing.T) {
			if got := Detect(tt.w); got != LevelNone {
				t.Errorf("Detect(%s) = %v; want none", tt.name, got)
			}
		})
	}

	// The environment reaches Detect through the same writers.
	t.Run("forced", func(t *testing.T) {
		t.Setenv("FORCE_COLOR", "3")

		if got := Detect(w); got != LevelTrueColor {
			t.Errorf("Detect(pipe) with FORCE_COLOR=3 = %v; want truecolor", got)
		}

		t.Setenv("NO_COLOR", "1")

		if got := Detect(w); got != LevelNone {
			t.Errorf("Detect(pipe) with FORCE_COLOR=3 and NO_COLOR=1 = %v; want none", got)
		}
	})
}

// TestDetectKeepsDeadlines checks that Detect does not call Fd on a file,
// which would put a pipe into blocking mode for good.
func TestDetectKeepsDeadlines(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()
	defer w.Close()

	if err := w.SetWriteDeadline(time.Time{}); err != nil {
		t.Skipf("pipes have no deadlines on this platform: %v", err)
	}

	for _, f := range []*os.File{r, w} {
		if got := Detect(f); got != LevelNone {
			t.Errorf("Detect(pipe) = %v; want none", got)
		}
	}

	if err := w.SetWriteDeadline(time.Now().Add(time.Hour)); err != nil {
		t.Errorf("SetWriteDeadline after Detect: %v; want nil", err)
	}

	// A deadline in the past ends a read on the empty pipe at once.
	if err := r.SetReadDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatalf("SetReadDeadline after Detect: %v; want nil", err)
	}

	if _, err := r.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("Read on the empty pipe after Detect: %v; want a deadline error", err)
	}
}

func TestSetLevel(t *testing.T) {
	t.Cleanup(ResetLevel)
	t.Setenv("NO_COLOR", "1")

	var buf bytes.Buffer

	for _, l := range []Level{LevelTrueColor, Level256, Level16, LevelMono, LevelNone} {
		SetLevel(l)

		if got := Detect(&buf); got != l {
			t.Errorf("Detect after SetLevel(%v) = %v; want %v", l, got, l)
		}
	}

	SetLevel(LevelTrueColor)
	ResetLevel()

	if got := Detect(&buf); got != LevelNone {
		t.Errorf("Detect after ResetLevel = %v; want none", got)
	}

	// SetLevel wins over an environment that forces colors, also to turn
	// them off.
	t.Setenv("NO_COLOR", "")
	t.Setenv("FORCE_COLOR", "3")
	SetLevel(LevelNone)

	if got := Detect(&buf); got != LevelNone {
		t.Errorf("Detect after SetLevel(none) with FORCE_COLOR=3 = %v; want none", got)
	}

	ResetLevel()

	if got := Detect(&buf); got != LevelTrueColor {
		t.Errorf("Detect after ResetLevel with FORCE_COLOR=3 = %v; want truecolor", got)
	}

	t.Setenv("FORCE_COLOR", "")
	ResetLevel() // a second reset is harmless

	if got := Detect(&buf); got != LevelNone {
		t.Errorf("Detect after a second ResetLevel = %v; want none", got)
	}
}

// TestSetLevelConcurrent is for the race detector: the override may change
// while other goroutines detect and print.
func TestSetLevelConcurrent(t *testing.T) {
	t.Cleanup(ResetLevel)

	var wg sync.WaitGroup

	for i := range 8 {
		wg.Go(func() {
			for j := range 500 {
				switch (i + j) % 3 {
				case 0:
					SetLevel(Level(j % 5))
				case 1:
					ResetLevel()
				default:
					if got := Detect(io.Discard); got > LevelTrueColor {
						t.Errorf("Detect(io.Discard) = %v; want a level up to truecolor", got)
					}
				}
			}
		})
	}

	wg.Wait()
}

func TestIsPtyPipeName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{`\msys-1888ae32e00d56aa-pty0-to-master`, true},
		{`\msys-1888ae32e00d56aa-pty0-from-master`, true},
		{`\cygwin-e022582115c10879-pty12-to-master`, true},
		{`\cygwin-e022582115c10879-pty1-from-master`, true},
		{`\msys-1888ae32e00d56aa-pty3-to-master-nat`, true},
		{`\cygwin-e022582115c10879-pty3-from-master-nat`, true},
		{`\cygwin-e022582115c10879-pty3-to-master-cyg`, true},
		{`\Device\NamedPipe\msys-1888ae32e00d56aa-pty0-to-master`, true},
		{`\MSYS-1888AE32E00D56AA-pty0-to-master`, false},
		{`msys-1888ae32e00d56aa-pty0-to-master`, false},
		{`\msys-1888ae32e00d56aa-pty0-to-master-xyz`, false},
		{`\msys-1888ae32e00d56aa-pty0-to-master-nat-x`, false},
		{`\msys-1888ae32e00d56aa-pty-to-master`, false},
		{`\msys-1888ae32e00d56aa-ptyx-to-master`, false},
		{`\msys-1888ae32e00d56aa-tty0-to-master`, false},
		{`\msys-xyz-pty0-to-master`, false},
		{`\msys--pty0-to-master`, false},
		{`\msys-1888ae32e00d56aa-pty0-into-master`, false},
		{`\msys-1888ae32e00d56aa-pty0-to-slave`, false},
		{`\msys-1888ae32e00d56aa-pty0-to`, false},
		{`\mintty-1888ae32e00d56aa-pty0-to-master`, false},
		{`\go-build-pipe`, false},
		{``, false},
	}

	for _, tt := range tests {
		if got := isPtyPipeName(tt.name); got != tt.want {
			t.Errorf("isPtyPipeName(%q) = %v; want %v", tt.name, got, tt.want)
		}
	}
}
