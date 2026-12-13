//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package color

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// fdSetSize is the highest file descriptor select can watch, plus one.
const fdSetSize = 1024

// backgroundQuery asks for the background color (OSC 11) and then for the
// device attributes (DA1). Almost every terminal answers the second
// question, and answers come in order, so that answer ends the exchange
// even when the terminal does not know the first question.
const backgroundQuery = "\x1b]11;?\x1b\\\x1b[c"

// askBackground asks the terminal behind in and out for its background
// color, if the guards allow it.
func askBackground(in io.Reader, out io.Writer, timeout time.Duration, getenv func(string) string) (Color, error) {
	if timeout <= 0 {
		return None, notAsked("no timeout")
	}

	if !askableTerm(getenv) {
		return None, notAsked("terminal type has no answer")
	}

	var (
		c   Color
		key replyKey
	)

	// The exchange runs inside withFd, which keeps both descriptors open
	// until it is over.
	err := notAsked("not a terminal")

	withFd(in, func(inFd uintptr) {
		withFd(out, func(outFd uintptr) {
			c, key, err = exchange(int(inFd), int(outFd), timeout)
		})
	})

	// The terminal has its modes back. Deliver a key that would have been
	// a signal as that signal, to the foreground process group as the
	// terminal does.
	if sig := keySignal(key); sig != 0 {
		_ = unix.Kill(0, sig) // sending a signal to the own process group cannot fail.
	}

	return c, err
}

// withFd calls fn with the file descriptor behind v, found as Detect finds
// it: through SyscallConn, or else through Fd. It does not call fn when v
// has no descriptor or the file is closed.
func withFd(v any, fn func(fd uintptr)) {
	if sc, ok := v.(syscall.Conn); ok {
		if conn, err := sc.SyscallConn(); err == nil {
			_ = conn.Control(fn) // Control fails only for a closed file.
		}

		return
	}

	if f, ok := v.(interface{ Fd() uintptr }); ok {
		fn(f.Fd())
	}
}

func keySignal(key replyKey) syscall.Signal {
	switch key {
	case keyInterrupt:
		return unix.SIGINT
	case keyQuit:
		return unix.SIGQUIT
	case keySuspend:
		return unix.SIGTSTP
	default:
		return 0
	}
}

// exchange checks the guards that need the descriptors and then asks.
func exchange(inFd, outFd int, timeout time.Duration) (Color, replyKey, error) {
	if !sameTerminal(inFd, outFd) {
		return None, keyNone, notAsked("input and output are not the same terminal")
	}

	// A background job that changes the terminal modes or reads from the
	// terminal is stopped by SIGTTOU or SIGTTIN.
	if pgrp, err := unix.IoctlGetInt(inFd, unix.TIOCGPGRP); err != nil || pgrp != unix.Getpgrp() {
		return None, keyNone, notAsked("not in the foreground")
	}

	if max(inFd, outFd) >= fdSetSize {
		return None, keyNone, notAsked("file descriptor too high for select")
	}

	return ask(inFd, outFd, timeout)
}

// ask sends the query to outFd and reads the answer from the terminal fd.
// It returns the signal key that was pressed during the wait, if any.
//
// The query goes to the descriptor and not through the writer it came
// from: a writer that buffers would hold it back until the timeout.
func ask(fd, outFd int, timeout time.Duration) (Color, replyKey, error) {
	saved, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return None, keyNone, notAsked("not a terminal")
	}

	// Deliver every byte at once and unchanged: no line editing, no echo
	// and no signal keys. The output modes stay, so other goroutines can
	// keep printing. The set call applies at once and discards no input.
	raw := *saved
	raw.Lflag &^= unix.ICANON | unix.ECHO | unix.ISIG
	raw.Cc[unix.VMIN] = 1
	raw.Cc[unix.VTIME] = 0

	if unix.IoctlSetTermios(fd, ioctlSetTermios, &raw) != nil {
		return None, keyNone, notAsked("not a terminal")
	}

	defer func() {
		_ = unix.IoctlSetTermios(fd, ioctlSetTermios, saved) // nothing left to try if the terminal is gone.
	}()

	// Typed-ahead input would be read as part of the answer and lost.
	if ready, waitErr := waitFd(fd, false, 0); waitErr != nil || ready {
		return None, keyNone, notAsked("input is waiting")
	}

	deadline := time.Now().Add(timeout)

	if writeErr := writeAll(outFd, backgroundQuery, deadline); writeErr != nil {
		return None, keyNone, notAsked("write failed")
	}

	// A key only sends a signal if the terminal had signal keys switched
	// on before the exchange.
	signalKey := func(index int) int {
		if saved.Lflag&unix.ISIG == 0 || saved.Cc[index] == ccDisabled {
			return noKey
		}

		return int(saved.Cc[index])
	}

	p := newReplyParser(signalKey(unix.VINTR), signalKey(unix.VQUIT), signalKey(unix.VSUSP))

	c, err := readReply(fd, p, deadline)

	return c, p.key, err
}

// sameTerminal reports whether both descriptors are the same terminal
// device. An answer to a question asked on one terminal never arrives on
// another.
func sameTerminal(inFd, outFd int) bool {
	var in, out unix.Stat_t

	if unix.Fstat(inFd, &in) != nil || unix.Fstat(outFd, &out) != nil {
		return false
	}

	if in.Mode&unix.S_IFMT != unix.S_IFCHR || out.Mode&unix.S_IFMT != unix.S_IFCHR {
		return false
	}

	if _, err := unix.IoctlGetTermios(outFd, ioctlGetTermios); err != nil {
		return false
	}

	if in.Rdev == out.Rdev {
		return true
	}

	// /dev/tty is a device of its own that stands for the controlling
	// terminal. TIOCGPGRP fails on every other terminal of the process.
	var tty unix.Stat_t
	if unix.Stat("/dev/tty", &tty) != nil {
		return false
	}

	switch tty.Rdev {
	case in.Rdev:
		return isControllingTerminal(outFd)
	case out.Rdev:
		return isControllingTerminal(inFd)
	default:
		return false
	}
}

// isControllingTerminal reports whether fd is the controlling terminal of
// the process.
func isControllingTerminal(fd int) bool {
	_, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP)

	return err == nil
}

// readReply feeds the parser byte by byte until the answer is complete, so
// that nothing after the answer is taken from the terminal.
func readReply(fd int, p *replyParser, deadline time.Time) (Color, error) {
	var buf [1]byte

	for {
		ready, err := waitFd(fd, false, time.Until(deadline))
		if err != nil {
			return None, notAsked("read failed")
		}

		if !ready {
			// A color without the end of the exchange is still the answer.
			if p.hasColor {
				return p.color, nil
			}

			return None, fmt.Errorf("no answer: %w", os.ErrDeadlineExceeded)
		}

		n, err := unix.Read(fd, buf[:])

		switch {
		case errors.Is(err, unix.EINTR), errors.Is(err, unix.EAGAIN):
			continue
		case err != nil || n == 0:
			return None, notAsked("terminal closed")
		}

		done, overflow := p.feed(buf[0])

		switch {
		case done && p.hasColor:
			return p.color, nil
		case done:
			return None, notAsked("terminal does not report its background")
		case overflow:
			return None, notAsked("no answer in the input")
		}
	}
}

// writeAll writes s to fd. It waits until the deadline for a terminal that
// takes no output, such as one stopped with the stop key.
func writeAll(fd int, s string, deadline time.Time) error {
	for s != "" {
		n, err := unix.Write(fd, []byte(s))

		switch {
		case errors.Is(err, unix.EINTR):
			continue

		case errors.Is(err, unix.EAGAIN):
			if ready, waitErr := waitFd(fd, true, time.Until(deadline)); waitErr != nil || !ready {
				return fmt.Errorf("write: %w", os.ErrDeadlineExceeded)
			}

			continue

		case err != nil:
			return err
		}

		s = s[n:]
	}

	return nil
}

// waitFd waits until fd has input, or room for output if write is true, or
// the time is over. It uses select because poll does not work on terminals
// on macOS.
func waitFd(fd int, write bool, timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)

	for {
		var set unix.FdSet

		set.Set(fd)

		readSet, writeSet := &set, (*unix.FdSet)(nil)
		if write {
			readSet, writeSet = nil, &set
		}

		tv := unix.NsecToTimeval(max(time.Until(deadline), 0).Nanoseconds())

		n, err := unix.Select(fd+1, readSet, writeSet, nil, &tv)
		if errors.Is(err, unix.EINTR) {
			continue
		}

		return n > 0, err
	}
}
