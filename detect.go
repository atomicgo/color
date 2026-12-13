package color

import (
	"io"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
)

// override holds the level set by SetLevel, or nil.
var override atomic.Pointer[Level]

// SetLevel makes [Detect] return l for every writer, whatever the
// environment and the writer say. It is the only mutable state of the
// package and exists for two cases: a flag like --color=always, and tests.
// It changes the output of the fmt-style methods of [Color] and [Style] and
// of every caller of Detect in the process, so only package main and tests
// should call it. Undo it with [ResetLevel].
func SetLevel(l Level) {
	override.Store(&l)
}

// ResetLevel undoes [SetLevel], so [Detect] looks at the environment and the
// writer again.
func ResetLevel() {
	override.Store(nil)
}

// Detect returns the level to use for output written to w. Pass the writer
// itself: standard output can be a terminal while standard error goes to a
// file. Detect is for writers only. Its answer for an input such as
// os.Stdin means nothing; on Windows a console input never counts as a
// terminal.
//
// The first rule that applies decides. "Terminal" means that w is a
// terminal and TERM is not "dumb".
//
//  1. A level set with [SetLevel].
//  2. NO_COLOR is set and not empty: [LevelMono] on a terminal, [LevelNone]
//     elsewhere. Attributes stay, colors go, and no later rule turns colors
//     back on.
//  3. FORCE_COLOR is set and not empty: colors are on, also for pipes,
//     files and dumb terminals. "2" means at least 256 colors, "3" and
//     every higher number true color, and every other value at least 16.
//     The values "0" and "false", in any case, do the opposite: they turn
//     colors off as in rule 2.
//  4. CLICOLOR_FORCE is set to anything but "0" or empty: at least 16
//     colors, also for pipes, files and dumb terminals.
//  5. CLICOLOR is "0": colors off, as in rule 2.
//  6. w is not a terminal: [LevelNone].
//  7. The terminal decides. COLORTERM, TERM, TERM_PROGRAM and a few
//     variables of single terminals tell [Level16], [Level256] and
//     [LevelTrueColor] apart.
//
// A writer is a terminal if it gives access to a file descriptor, as
// *os.File does with its SyscallConn and Fd methods, and that descriptor is
// a terminal. Every other writer, such as a bytes.Buffer or a bufio.Writer
// around os.Stdout, is not. Outside Windows, a terminal without TERM counts
// as dumb unless CLICOLOR is set to something other than "0".
//
// On Windows, Detect turns on virtual terminal processing for the console
// that w writes to and leaves it on. A console that cannot do that gets
// [LevelNone], even when colors are forced. Turning it on again is harmless,
// so other code may do the same for the same console. For a pipe, Detect
// reads the name of the pipe, which tells the terminal of mintty and Git
// Bash apart. Windows makes that call wait while another goroutine is
// blocked in a read or a write on the same pipe handle, until that is
// done.
//
// Detect reads the environment on every call and keeps no state.
func Detect(w io.Writer) Level {
	if l := override.Load(); l != nil {
		return *l
	}

	return detect(os.Getenv, probeWriter(w))
}

// probe is what the platform knows about a writer.
type probe struct {
	terminal bool  // w is a terminal that takes escape sequences
	legacy   bool  // w is a Windows console without virtual terminal processing
	console  Level // color depth of a Windows console, LevelNone elsewhere
	windows  bool
}

// probeWriter looks at the file descriptor behind w.
func probeWriter(w io.Writer) probe {
	p := probe{windows: isWindows}

	// SyscallConn comes first: Fd on an *os.File puts the file into
	// blocking mode, which breaks the deadlines of a pipe.
	if sc, ok := w.(syscall.Conn); ok {
		conn, err := sc.SyscallConn()
		if err != nil {
			return p
		}

		// Without a descriptor Control fails and p stays "not a terminal".
		_ = conn.Control(func(fd uintptr) { probeFd(fd, &p) })

		return p
	}

	if f, ok := w.(interface{ Fd() uintptr }); ok {
		probeFd(f.Fd(), &p)
	}

	return p
}

// detect is Detect with every input explicit.
func detect(getenv func(string) string, p probe) Level {
	term := strings.ToLower(getenv("TERM"))
	cliColor := getenv("CLICOLOR")
	dumb := term == "dumb" || term == "" && !p.windows && (cliColor == "" || cliColor == "0")

	colorless := LevelNone
	if p.terminal && !dumb {
		colorless = LevelMono
	}

	if getenv("NO_COLOR") != "" {
		return colorless
	}

	forced := LevelNone

	if force := getenv("FORCE_COLOR"); force != "" {
		// A number counts by its value, as in chalk: "02" is 2, and
		// everything from 3 up is true color.
		switch n := strings.TrimLeft(force, "0"); {
		case !isDigits(force):
			if lowerASCII(force) == "false" {
				return colorless
			}

			forced = Level16

		case n == "":
			return colorless
		case n == "1":
			forced = Level16
		case n == "2":
			forced = Level256
		default:
			forced = LevelTrueColor
		}
	} else if force := getenv("CLICOLOR_FORCE"); force != "" && force != "0" {
		forced = Level16
	}

	if forced != LevelNone {
		if p.legacy {
			return LevelNone
		}

		return max(forced, depth(getenv, term, p))
	}

	if cliColor == "0" {
		return colorless
	}

	if !p.terminal || dumb {
		return LevelNone
	}

	return depth(getenv, term, p)
}

// depth returns how many colors the terminal shows, Level16 at least.
func depth(getenv func(string) string, term string, p probe) Level {
	has256 := strings.Contains(term, "256color")

	// The log viewers of these CI systems show true color. Their output is
	// a pipe, so this only counts when colors are forced.
	if !p.terminal && (getenv("GITHUB_ACTIONS") != "" || getenv("GITEA_ACTIONS") != "" || getenv("CIRCLECI") != "") {
		return LevelTrueColor
	}

	// GNU screen passes COLORTERM through from the outer terminal, and
	// before version 5 it misreads 38;2;r;g;b as separate codes.
	if getenv("STY") != "" {
		if has256 {
			return Level256
		}

		return Level16
	}

	switch strings.ToLower(getenv("COLORTERM")) {
	case "truecolor", "24bit":
		return LevelTrueColor
	}

	if strings.HasSuffix(term, "-direct") || strings.HasSuffix(term, "-truecolor") {
		return LevelTrueColor
	}

	name := strings.TrimPrefix(term, "xterm-")
	for _, prefix := range []string{"kitty", "ghostty", "alacritty", "wezterm", "foot", "contour", "rio"} {
		if strings.HasPrefix(name, prefix) {
			return LevelTrueColor
		}
	}

	if getenv("WT_SESSION") != "" || getenv("ConEmuANSI") == "ON" || getenv("TERMINAL_EMULATOR") == "JetBrains-JediTerm" {
		return LevelTrueColor
	}

	switch getenv("TERM_PROGRAM") {
	case "iTerm.app", "WezTerm", "vscode", "ghostty", "Hyper", "rio", "Tabby", "WarpTerminal", "mintty":
		return LevelTrueColor
	case "Apple_Terminal":
		return Level256
	}

	if has256 {
		return Level256
	}

	if p.console != LevelNone {
		return p.console
	}

	return Level16
}

// isPtyPipeName reports whether name is the name of a pipe that an MSYS2 or
// Cygwin terminal such as mintty (Git Bash) uses as the terminal of a native
// Windows program: \msys-<hex>-pty<n>-to-master, the same with "cygwin" or
// "from", and with "-nat" or "-cyg" at the end in newer versions. It lives
// in this file so that every platform tests it.
func isPtyPipeName(name string) bool {
	name = strings.TrimPrefix(name, `\Device\NamedPipe`)

	fields := strings.Split(name, "-")
	if len(fields) != 5 && len(fields) != 6 {
		return false
	}

	if fields[0] != `\msys` && fields[0] != `\cygwin` {
		return false
	}

	if fields[1] == "" || !isHex(fields[1]) {
		return false
	}

	if n, ok := strings.CutPrefix(fields[2], "pty"); !ok || !isDigits(n) {
		return false
	}

	if fields[3] != "to" && fields[3] != "from" || fields[4] != "master" {
		return false
	}

	return len(fields) == 5 || fields[5] == "nat" || fields[5] == "cyg"
}
