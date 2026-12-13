package color

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// QueryBackground returns the background color of the terminal behind in
// and out, to choose between a light and a dark palette with
// [Color.IsDark].
//
// It asks the terminal (OSC 11) and waits up to timeout for the answer.
// When it cannot ask, or gets no answer, it falls back to the COLORFGBG
// environment variable. A timeout of zero or less skips the question and
// only reads COLORFGBG.
//
// QueryBackground is safe to call from a library, because it only asks when
// all of this holds:
//
//   - in and out give access to a file descriptor, as [Detect] requires:
//     through a SyscallConn or an Fd method, as *os.File has
//   - in and out are the same terminal: the same device, or the
//     controlling terminal of the process and /dev/tty
//   - it is not a dumb terminal, the Linux console or GNU screen
//   - the process is in the foreground of that terminal
//   - no input is waiting to be read
//
// So it does not ask through a wrapper such as a bufio.Reader around
// os.Stdin, through two terminals, or on a terminal that is not the
// controlling terminal of the process. The question goes to the file
// descriptor of out directly, past any buffering of out.
//
// While it waits, the terminal is in raw mode. Keys pressed in that time
// are lost, except the interrupt, quit and suspend keys, which
// QueryBackground delivers as signals after it restored the terminal. It
// reads up to the end of the answer and nothing after it.
//
// Three cases remain that QueryBackground cannot handle:
//
//   - If the process is killed during the wait, by SIGTERM, SIGHUP or a
//     SIGINT from kill, the terminal stays in raw mode, without echo and
//     line editing. A program that catches these signals and then exits
//     should restore the terminal first, for example with the state it
//     saved with golang.org/x/term.GetState before the call. Otherwise
//     the user runs "stty sane" or "reset".
//   - On Linux, a line that the user has started to type but not ended is
//     committed as it stands: the program still reads it, but the user can
//     no longer erase it.
//   - An answer that arrives in part before the timeout and in part after
//     it is cut: the rest stays in the terminal's input and reaches
//     whoever reads next.
//
// An answer that arrives entirely after the timeout stays in the
// terminal's input too, and reaches the program itself or the shell after
// it, where it shows up as stray text on the prompt. Choose a timeout
// above the round trip to the terminal, which is a few milliseconds
// locally and can be far more over SSH. QueryBackground asks over SSH like
// everywhere else: a caller that cannot afford a long timeout there should
// check SSH_TTY or SSH_CONNECTION and not call it.
//
// QueryBackground must not run while another goroutine reads from in. The
// result is not cached. On Windows it does not ask the terminal and only
// reads COLORFGBG.
//
// The error wraps [errors.ErrUnsupported] when the terminal could not be
// asked or does not answer this question, and [os.ErrDeadlineExceeded] when
// it did not answer in time. In both cases COLORFGBG had nothing either.
func QueryBackground(in io.Reader, out io.Writer, timeout time.Duration) (Color, error) {
	return queryBackground(in, out, timeout, os.Getenv)
}

// queryBackground is QueryBackground with the environment explicit.
func queryBackground(in io.Reader, out io.Writer, timeout time.Duration, getenv func(string) string) (Color, error) {
	c, err := askBackground(in, out, timeout, getenv)
	if err == nil {
		return c, nil
	}

	if c, ok := parseColorFGBG(getenv("COLORFGBG")); ok {
		return c, nil
	}

	return None, fmt.Errorf("color: query background: %w", err)
}

// notAsked returns the error for a terminal that was not asked or has no
// answer to the question.
func notAsked(reason string) error {
	return fmt.Errorf("%s: %w", reason, errors.ErrUnsupported)
}

// askableTerm reports whether a terminal with this environment may be
// asked. Dumb terminals and Emacs print the question, the Linux console
// has no answer, and GNU screen answers the device attributes but drops
// OSC 11.
func askableTerm(getenv func(string) string) bool {
	term := strings.ToLower(getenv("TERM"))

	return term != "" && term != "dumb" && term != "linux" &&
		!strings.HasPrefix(term, "eterm") && getenv("STY") == ""
}

// parseColorFGBG reads the background from COLORFGBG, which rxvt, Konsole
// and iTerm2 set to "fg;bg" or "fg;default;bg" with basic color numbers.
func parseColorFGBG(v string) (Color, bool) {
	fields := strings.Split(v, ";")
	if len(fields) != 2 && len(fields) != 3 {
		return None, false
	}

	last := fields[len(fields)-1]
	if len(last) > 2 || !isDigits(last) {
		return None, false
	}

	n, err := strconv.ParseUint(last, 10, 4) // 4 bits: 0 to 15
	if err != nil {
		return None, false
	}

	return kindBasic | Color(n), true
}

// parseOSC11 reads the payload of an OSC 11 answer, the part between
// "\x1b]11;" and the terminator, in the forms of XParseColor:
// "rgb:R/G/B" with 1 to 4 hex digits per channel, scaled to the full range;
// the same with "rgba:" and a fourth channel; or "#RGB" with 1 to 4 hex
// digits per channel, which are the high bits of the channel.
func parseOSC11(payload string) (Color, bool) {
	if h, ok := strings.CutPrefix(payload, "#"); ok {
		n := len(h) / 3
		if n == 0 || n > 4 || len(h) != 3*n || !isHex(h) {
			return None, false
		}

		var rgb [3]uint8

		for i := range rgb {
			v, err := strconv.ParseUint(h[i*n:(i+1)*n], 16, 16)
			if err != nil {
				return None, false
			}

			// Shift the n digits into the top of 16 bits and keep the top 8.
			rgb[i] = uint8(min(v<<(16-4*n)>>8, 255))
		}

		return RGB(rgb[0], rgb[1], rgb[2]), true
	}

	scheme, spec, ok := strings.Cut(payload, ":")
	scheme = lowerASCII(scheme)

	if !ok || scheme != "rgb" && scheme != "rgba" {
		return None, false
	}

	channels := strings.Split(spec, "/")
	if scheme == "rgb" && len(channels) != 3 || scheme == "rgba" && len(channels) != 4 {
		return None, false
	}

	var rgb [3]uint8

	// The alpha channel of rgba is checked but not used.
	for i, ch := range channels {
		if ch == "" || len(ch) > 4 || !isHex(ch) {
			return None, false
		}

		v, err := strconv.ParseUint(ch, 16, 16)
		if err != nil {
			return None, false
		}

		if i < len(rgb) {
			// Scale the 4 to 16 bits of the channel to 8, rounding to
			// nearest.
			top := uint64(1)<<(4*len(ch)) - 1
			rgb[i] = uint8(min((v*255+top/2)/top, 255))
		}
	}

	return RGB(rgb[0], rgb[1], rgb[2]), true
}

// Limits of the reply parser. A real answer stays far below them, so
// reaching one means that something other than the terminal is talking.
const (
	maxReplyBytes = 256
	maxOSCBytes   = 64
	maxCSIBytes   = 32
)

// replyKey is a key that the terminal driver turns into a signal while it
// is in its normal mode.
type replyKey uint8

const (
	keyNone replyKey = iota
	keyInterrupt
	keyQuit
	keySuspend
)

type replyState uint8

const (
	replyGround replyState = iota
	replyEsc
	replyOSC
	replyOSCEsc
	replyCSI
)

// noKey is the value of a signal key that is switched off.
const noKey = -1

// replyParser reads the answer to backgroundQuery one byte at a time. Bytes
// that are no part of an answer are keys the user pressed during the wait.
type replyParser struct {
	intr, quit, susp int // control characters that send a signal, or noKey

	state replyState
	buf   []byte
	fed   int

	color    Color
	hasColor bool
	key      replyKey // the first signal key seen
}

// newReplyParser returns a parser that watches for the given control
// characters. Pass noKey for a key that sends no signal.
func newReplyParser(intr, quit, susp int) *replyParser {
	return &replyParser{intr: intr, quit: quit, susp: susp}
}

// feed takes the next byte of input. It reports done after the last byte of
// the device attributes answer, and overflow when the input is too long to
// be an answer.
func (p *replyParser) feed(c byte) (done, overflow bool) {
	p.fed++

	// A terminal acts on a control character in the middle of an escape
	// or control sequence and then goes on with the sequence. Inside a
	// string it ignores one, and the string ends the same way.
	if (p.state == replyEsc || p.state == replyCSI) && c < 0x20 && c != esc && p.signalKey(c) {
		return false, p.fed >= maxReplyBytes
	}

	switch p.state {
	case replyGround:
		p.ground(c)
	case replyEsc:
		switch c {
		case ']':
			p.state, p.buf = replyOSC, p.buf[:0]
		case '[':
			p.state, p.buf = replyCSI, p.buf[:0]
		case esc:
		default:
			p.state = replyGround
		}

	case replyOSC:
		switch {
		case c == 0x07:
			p.finishOSC()
			p.state = replyGround
		case c == esc:
			p.state = replyOSCEsc
		case len(p.buf) == maxOSCBytes:
			p.state = replyGround
		default:
			p.buf = append(p.buf, c)
		}

	case replyOSCEsc:
		p.finishOSC()

		// "ESC \" ends the string. urxvt ends its answer with a bare ESC,
		// which then belongs to the sequence that follows.
		switch c {
		case '[':
			p.state, p.buf = replyCSI, p.buf[:0]
		case ']':
			p.state, p.buf = replyOSC, p.buf[:0]
		case esc:
			p.state = replyEsc
		default:
			p.state = replyGround
		}

	case replyCSI:
		switch {
		case c >= 0x20 && c <= 0x3f && len(p.buf) < maxCSIBytes:
			p.buf = append(p.buf, c)
		case c == 'c' && len(p.buf) > 0 && p.buf[0] == '?':
			return true, false
		case c == esc:
			p.state = replyEsc
		default:
			p.state = replyGround
		}
	}

	return false, p.fed >= maxReplyBytes
}

func (p *replyParser) ground(c byte) {
	if c == esc {
		p.state = replyEsc
		return
	}

	p.signalKey(c)
}

// signalKey reports whether c is one of the signal keys, and remembers it
// if it is the first one.
func (p *replyParser) signalKey(c byte) bool {
	var key replyKey

	switch int(c) {
	case p.intr:
		key = keyInterrupt
	case p.quit:
		key = keyQuit
	case p.susp:
		key = keySuspend
	default:
		return false
	}

	if p.key == keyNone {
		p.key = key
	}

	return true
}

// finishOSC reads the color from a complete OSC string in p.buf.
func (p *replyParser) finishOSC() {
	payload, ok := strings.CutPrefix(string(p.buf), "11;")
	if !ok {
		return
	}

	if c, ok := parseOSC11(payload); ok {
		p.color, p.hasColor = c, true
	}
}
