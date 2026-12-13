//go:build linux || darwin

package color

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// waitLimit bounds every wait for the other end of a pseudo terminal. It is
// far above what a loaded machine needs and only ends a test that hangs.
const waitLimit = 20 * time.Second

// replyTimeout is the timeout of a case in which the test sends a reply that
// does not end the exchange. It must leave the test time to see the query
// and send the reply on a loaded machine, since the call only ends with the
// timeout.
const replyTimeout = time.Second

const (
	oscAnswer = "\x1b]11;rgb:1e1e/1e1e/2e2e\x1b\\"
	daAnswer  = "\x1b[?62;22c"
)

// fakeTerminal is a pseudo terminal whose master end the test holds: the
// test plays the terminal emulator and the user in front of it.
type fakeTerminal struct {
	t      *testing.T
	master *os.File
	slave  *os.File
	output chan []byte // what the program wrote, closed with the terminal
	seen   []byte
}

func newFakeTerminal(t *testing.T) *fakeTerminal {
	t.Helper()

	master, slave, err := openPty()
	if err != nil {
		t.Skipf("no pseudo terminal on this machine: %v", err)
	}

	ft := &fakeTerminal{t: t, master: master, slave: slave, output: make(chan []byte)}

	// The reader ends when the last descriptor of the slave is closed,
	// which makes the read on the master fail.
	go func() {
		defer close(ft.output)

		buf := make([]byte, 1024)

		for {
			n, err := master.Read(buf)
			if n > 0 {
				ft.output <- bytes.Clone(buf[:n])
			}

			if err != nil {
				return
			}
		}
	}()

	t.Cleanup(func() {
		closeFile(t, slave)

		for range ft.output {
		}

		closeFile(t, master)
	})

	// A terminal as a shell leaves it: line editing, echo and signal keys.
	modes := ft.modes()
	modes.Lflag |= unix.ICANON | unix.ECHO | unix.ISIG
	modes.Cc[unix.VINTR] = 0x03
	modes.Cc[unix.VQUIT] = 0x1c
	modes.Cc[unix.VSUSP] = 0x1a
	ft.setModes(modes)

	return ft
}

func (ft *fakeTerminal) fd() int { return int(ft.slave.Fd()) }

func (ft *fakeTerminal) modes() *unix.Termios {
	ft.t.Helper()

	modes, err := unix.IoctlGetTermios(ft.fd(), ioctlGetTermios)
	if err != nil {
		ft.t.Fatalf("reading the terminal modes: %v", err)
	}

	return settings(modes)
}

// settings returns modes without PENDIN. That flag is no setting: the
// kernel raises it by itself while input waits to be read again.
func settings(modes *unix.Termios) *unix.Termios {
	modes.Lflag &^= unix.PENDIN

	return modes
}

func (ft *fakeTerminal) setModes(modes *unix.Termios) {
	ft.t.Helper()

	if err := unix.IoctlSetTermios(ft.fd(), ioctlSetTermios, modes); err != nil {
		ft.t.Fatalf("setting the terminal modes: %v", err)
	}
}

// send types s into the terminal, or answers a query with it.
func (ft *fakeTerminal) send(s string) {
	ft.t.Helper()

	if _, err := io.WriteString(ft.master, s); err != nil {
		ft.t.Fatalf("writing to the terminal: %v", err)
	}
}

// expect waits until the program has written want.
func (ft *fakeTerminal) expect(want string) {
	ft.t.Helper()

	limit := time.NewTimer(waitLimit)
	defer limit.Stop()

	for !bytes.Contains(ft.seen, []byte(want)) {
		select {
		case chunk, ok := <-ft.output:
			if !ok {
				ft.t.Fatalf("the terminal closed after the program wrote %q; want %q in it", ft.seen, want)
			}

			ft.seen = append(ft.seen, chunk...)

		case <-limit.C:
			ft.t.Fatalf("the program wrote %q; want %q in it", ft.seen, want)
		}
	}
}

// print writes s to the terminal as a program on it does.
func (ft *fakeTerminal) print(s string) {
	ft.t.Helper()

	if _, err := io.WriteString(ft.slave, s); err != nil {
		ft.t.Fatalf("writing to the terminal as the program: %v", err)
	}
}

// readLine reads the next line a program on the terminal gets.
func (ft *fakeTerminal) readLine() string {
	ft.t.Helper()

	type result struct {
		line string
		err  error
	}

	// The read cannot be interrupted, so it runs in a goroutine that ends
	// with the line. If no line comes, the test sends a line break itself.
	done := make(chan result, 1)

	go func() {
		line, err := bufio.NewReader(ft.slave).ReadString('\n')
		done <- result{line, err}
	}()

	select {
	case res := <-done:
		if res.err != nil {
			ft.t.Fatalf("reading from the terminal: %v", res.err)
		}

		return res.line

	case <-time.After(waitLimit):
		ft.send("\n")

		res := <-done
		ft.t.Fatalf("no line to read from the terminal within %v; a line break then gave %q", waitLimit, res.line)

		return ""
	}
}

// TestAsk runs the exchange with the terminal on a pseudo terminal. The
// guards that look at the process come later, in
// TestQueryBackgroundTerminal.
func TestAsk(t *testing.T) {
	dark := Hex(0x1E1E2E)

	tests := []struct {
		name    string
		raw     bool   // the terminal has signal keys switched off
		typed   string // typed before the program asks
		reply   string // sent when the query arrives
		timeout time.Duration
		want    Color
		wantErr error
		key     replyKey
		quick   bool   // the call must end before the timeout
		later   string // sent after the call; it must stay in the input
		left    string // the input after the call, up to the line break
	}{
		{name: "answer", reply: oscAnswer + daAnswer, timeout: waitLimit, want: dark, quick: true},
		{name: "answer with BEL", reply: "\x1b]11;rgb:ffff/ffff/ffff\a" + daAnswer, timeout: waitLimit, want: Hex(0xFFFFFF), quick: true},
		{name: "answer ended by a bare ESC", reply: "\x1b]11;rgb:0000/0000/0000\x1b" + daAnswer, timeout: waitLimit, want: Hex(0x000000), quick: true},
		{name: "device attributes only", reply: daAnswer, timeout: waitLimit, wantErr: errors.ErrUnsupported, quick: true},
		{name: "unreadable color", reply: "\x1b]11;?\a" + daAnswer, timeout: waitLimit, wantErr: errors.ErrUnsupported, quick: true},
		{name: "garbage", reply: strings.Repeat("x", maxReplyBytes), timeout: waitLimit, wantErr: errors.ErrUnsupported, quick: true},
		{name: "no answer", timeout: 20 * time.Millisecond, wantErr: os.ErrDeadlineExceeded},
		{name: "late answer", timeout: 20 * time.Millisecond, wantErr: os.ErrDeadlineExceeded, later: oscAnswer + daAnswer + "\n", left: oscAnswer + daAnswer + "\n"},
		{name: "color without the end", reply: oscAnswer, timeout: replyTimeout, want: dark},
		{name: "keys during the wait are lost", reply: "ab" + oscAnswer + "c" + daAnswer, timeout: waitLimit, want: dark, quick: true, later: "\n", left: "\n"},
		// macOS shows input that came in during the exchange only with
		// the next line break, so the line ends after the call.
		{name: "input after the answer stays", reply: oscAnswer + daAnswer + "next", timeout: waitLimit, want: dark, quick: true, later: "\n", left: "next\n"},
		{name: "interrupt key", reply: "\x03" + oscAnswer + daAnswer, timeout: waitLimit, want: dark, key: keyInterrupt, quick: true},
		{name: "quit key, no color", reply: "\x1c" + daAnswer, timeout: waitLimit, wantErr: errors.ErrUnsupported, key: keyQuit, quick: true},
		{name: "suspend key, no answer", reply: "\x1a", timeout: replyTimeout, wantErr: os.ErrDeadlineExceeded, key: keySuspend},
		{name: "signal keys are off", raw: true, reply: "\x03" + oscAnswer + daAnswer, timeout: waitLimit, want: dark, quick: true},
		{name: "typed ahead", typed: "ab", timeout: waitLimit, wantErr: errors.ErrUnsupported, quick: true, later: "\n", left: "ab\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := newFakeTerminal(t)

			if tt.raw {
				modes := ft.modes()
				modes.Lflag &^= unix.ISIG
				ft.setModes(modes)
			}

			if tt.typed != "" {
				// The echo shows that the input has reached the terminal.
				ft.send(tt.typed)
				ft.expect(tt.typed)
			}

			before := *ft.modes()

			type result struct {
				c       Color
				key     replyKey
				err     error
				elapsed time.Duration
			}

			// The call runs next to the test, which answers as the
			// terminal. The goroutine ends with the call.
			done := make(chan result, 1)

			go func() {
				start := time.Now()

				c, key, err := ask(ft.fd(), ft.fd(), tt.timeout)
				done <- result{c, key, err, time.Since(start)}
			}()

			if tt.reply != "" {
				ft.expect(backgroundQuery)
				ft.send(tt.reply)
			}

			var res result
			select {
			case res = <-done:
			case <-time.After(2 * waitLimit):
				t.Fatalf("ask did not return within %v", 2*waitLimit)
			}

			if res.c != tt.want || !errors.Is(res.err, tt.wantErr) || res.key != tt.key {
				t.Errorf("ask = %v, %v, %v; want %v, %v, %v", res.c, res.key, res.err, tt.want, tt.key, tt.wantErr)
			}

			if tt.quick && res.elapsed >= tt.timeout {
				t.Errorf("ask took %v; want less than the timeout of %v", res.elapsed, tt.timeout)
			}

			if !tt.quick && res.elapsed < tt.timeout {
				t.Errorf("ask took %v; want the whole timeout of %v", res.elapsed, tt.timeout)
			}

			if after := *ft.modes(); after != before {
				t.Errorf("terminal modes after ask = %+v; want them restored to %+v", after, before)
			}

			// A marker written after the call shows what came before it.
			ft.print("<end>")
			ft.expect("<end>")

			// The terminal shows the echo of typed-ahead keys, or the query,
			// and nothing else: the answer and keys during the wait are not
			// echoed.
			wantSeen := backgroundQuery + "<end>"
			if tt.typed != "" {
				wantSeen = tt.typed + "<end>"
			}

			if string(ft.seen) != wantSeen {
				t.Errorf("terminal output = %q; want %q", ft.seen, wantSeen)
			}

			if tt.later != "" {
				ft.send(tt.later)
			}

			if tt.left != "" {
				if got := ft.readLine(); got != tt.left {
					t.Errorf("input after ask = %q; want %q", got, tt.left)
				}
			}
		})
	}
}

// TestQueryBackgroundProcessGuards runs QueryBackground on a terminal that
// is not the terminal of this process. The foreground guard stops it before
// anything reaches the terminal.
func TestQueryBackgroundProcessGuards(t *testing.T) {
	ft := newFakeTerminal(t)
	other := newFakeTerminal(t)
	xterm := env(map[string]string{"TERM": "xterm-256color"})

	before := *ft.modes()

	tests := []struct {
		name string
		in   io.Reader
		out  io.Writer
	}{
		{"terminal of another session", ft.slave, ft.slave},
		{"two terminals", ft.slave, other.slave},
		{"terminal and pipe", ft.slave, ft.master},
		{"closed terminal", closedFile(t), ft.slave},
	}

	for _, tt := range tests {
		got, err := queryBackground(tt.in, tt.out, waitLimit, xterm)
		if got != None || !errors.Is(err, errors.ErrUnsupported) {
			t.Errorf("%s: queryBackground = %v, %v; want none, unsupported", tt.name, got, err)
		}
	}

	if after := *ft.modes(); after != before {
		t.Errorf("terminal modes after queryBackground = %+v; want them untouched: %+v", after, before)
	}

	for _, term := range []*fakeTerminal{ft, other} {
		term.print("<end>")
		term.expect("<end>")

		if !bytes.Equal(term.seen, []byte("<end>")) {
			t.Errorf("queryBackground wrote %q to a terminal it may not ask; want nothing", bytes.TrimSuffix(term.seen, []byte("<end>")))
		}
	}
}

func TestSameTerminal(t *testing.T) {
	a, b := newFakeTerminal(t), newFakeTerminal(t)

	second, err := os.OpenFile(a.slave.Name(), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer second.Close()

	file, err := os.CreateTemp(t.TempDir(), "file")
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer null.Close()

	type pair struct {
		name    string
		in, out *os.File
		want    bool
	}

	tests := []pair{
		{"same descriptor", a.slave, a.slave, true},
		{"same terminal opened twice", a.slave, second, true},
		{"two terminals", a.slave, b.slave, false},
		{"terminal and file", a.slave, file, false},
		{"file and terminal", file, a.slave, false},
		{"the null device twice", null, null, false},
		{"terminal and its master", a.slave, a.master, false},
	}

	// /dev/tty stands for the controlling terminal of the process, which
	// the pseudo terminals of the test are not. TestQueryBackgroundTerminal
	// checks it together with the controlling terminal.
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		defer tty.Close()

		tests = append(tests,
			pair{"/dev/tty and another terminal", tty, a.slave, false},
			pair{"another terminal and /dev/tty", a.slave, tty, false},
		)
	}

	for _, tt := range tests {
		if got := sameTerminal(int(tt.in.Fd()), int(tt.out.Fd())); got != tt.want {
			t.Errorf("sameTerminal(%s) = %v; want %v", tt.name, got, tt.want)
		}
	}
}

// The helper process gets its settings through these variables, because
// TestMain clears the ones QueryBackground reads.
const (
	helperVar        = "COLOR_TEST_HELPER"
	helperTermVar    = "COLOR_TEST_TERM"
	helperScreenVar  = "COLOR_TEST_STY"
	helperTimeoutVar = "COLOR_TEST_TIMEOUT"
)

// TestQueryBackgroundTerminal runs QueryBackground in a child process that
// has a pseudo terminal as its controlling terminal, as a program started
// from a shell has. Only there the foreground guard passes, and a signal
// for the process group reaches nobody else.
func TestQueryBackgroundTerminal(t *testing.T) {
	tests := []struct {
		name    string
		term    string
		screen  string // value of STY
		timeout time.Duration
		reply   string
		asked   bool
		want    string // the report of the helper
	}{
		{
			name: "answer", term: "xterm-256color", timeout: waitLimit, reply: oscAnswer + daAnswer, asked: true,
			want: "color=#1e1e2e unsupported=false deadline=false restored=true\n",
		},
		{
			name: "no background color", term: "xterm-256color", timeout: waitLimit, reply: daAnswer, asked: true,
			want: "color=none unsupported=true deadline=false restored=true\n",
		},
		{
			name: "no answer", term: "xterm-256color", timeout: 20 * time.Millisecond, asked: true,
			want: "color=none unsupported=false deadline=true restored=true\n",
		},
		{
			name: "interrupt key", term: "xterm-256color", timeout: waitLimit, reply: "\x03" + oscAnswer + daAnswer, asked: true,
			want: "color=#1e1e2e unsupported=false deadline=false restored=true\nsignal=interrupt\n",
		},
		{
			name: "files with Fd only", term: "xterm-256color", timeout: waitLimit, reply: oscAnswer + daAnswer, asked: true,
			want: "color=#1e1e2e unsupported=false deadline=false restored=true\n",
		},
		{
			name: "standard input and /dev/tty", term: "xterm-256color", timeout: waitLimit, reply: oscAnswer + daAnswer, asked: true,
			want: "color=#1e1e2e unsupported=false deadline=false restored=true\n",
		},
		{
			name: "/dev/tty and standard output", term: "xterm-256color", timeout: waitLimit, reply: oscAnswer + daAnswer, asked: true,
			want: "color=#1e1e2e unsupported=false deadline=false restored=true\n",
		},
		{
			name: "/dev/tty and another terminal", term: "xterm-256color", timeout: waitLimit,
			want: "color=none unsupported=true deadline=false restored=true\n",
		},
		{
			name: "buffered output", term: "xterm-256color", timeout: waitLimit, reply: oscAnswer + daAnswer, asked: true,
			want: "color=#1e1e2e unsupported=false deadline=false restored=true\n",
		},
		{
			name: "dumb terminal", term: "dumb", timeout: waitLimit,
			want: "color=none unsupported=true deadline=false restored=true\n",
		},
		{
			name: "linux console", term: "linux", timeout: waitLimit,
			want: "color=none unsupported=true deadline=false restored=true\n",
		},
		{
			name: "screen", term: "screen-256color", screen: "123.pts-0", timeout: waitLimit,
			want: "color=none unsupported=true deadline=false restored=true\n",
		},
		{
			name: "zero timeout", term: "xterm-256color", timeout: 0,
			want: "color=none unsupported=true deadline=false restored=true\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := newFakeTerminal(t)

			reportR, reportW, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}

			defer reportR.Close()

			ctx, cancel := context.WithTimeout(t.Context(), 2*waitLimit)
			defer cancel()

			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestQueryHelper$") //nolint:gosec // the test binary starts itself.
			cmd.Env = []string{
				helperVar + "=" + tt.name,
				helperTermVar + "=" + tt.term,
				helperScreenVar + "=" + tt.screen,
				helperTimeoutVar + "=" + tt.timeout.String(),
				// A binary built with the race detector waits a second
				// before it exits, unless told otherwise.
				"GORACE=atexit_sleep_ms=0",
			}
			cmd.Stdin, cmd.Stdout, cmd.Stderr = ft.slave, ft.slave, os.Stderr
			cmd.ExtraFiles = []*os.File{reportW}
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}

			if startErr := cmd.Start(); startErr != nil {
				t.Fatal(startErr)
			}

			closeFile(t, reportW)

			if tt.reply != "" {
				ft.expect(backgroundQuery)
				ft.send(tt.reply)
			}

			ft.expect("<end>")

			report, err := io.ReadAll(reportR)
			if err != nil {
				t.Fatal(err)
			}

			if waitErr := cmd.Wait(); waitErr != nil {
				t.Errorf("the helper process failed: %v", waitErr)
			}

			if string(report) != tt.want {
				t.Errorf("report of QueryBackground on a terminal =\n%s\nwant\n%s", report, tt.want)
			}

			if asked := bytes.Contains(ft.seen, []byte(backgroundQuery)); asked != tt.asked {
				t.Errorf("QueryBackground wrote the query: %v; want %v (terminal output %q)", asked, tt.asked, ft.seen)
			}
		})
	}
}

// fdReader is a reader that gives access to its file descriptor only through
// Fd, as many wrappers around *os.File do.
type fdReader struct{ f *os.File }

func (r fdReader) Read(p []byte) (int, error) { return r.f.Read(p) }
func (r fdReader) Fd() uintptr                { return r.f.Fd() }

// bufferedFile is a file that keeps what is written to it until it is
// flushed. Its descriptor is still reachable through SyscallConn.
type bufferedFile struct {
	*os.File

	buf bytes.Buffer
}

func (f *bufferedFile) Write(p []byte) (int, error)       { return f.buf.Write(p) }
func (f *bufferedFile) WriteString(s string) (int, error) { return f.buf.WriteString(s) }

// openTTY opens the controlling terminal of the process.
func openTTY(fail func(error)) *os.File {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		fail(err)
	}

	return tty
}

// TestQueryHelper is the child process of TestQueryBackgroundTerminal. Its
// standard input and output are the pseudo terminal, and it reports through
// the pipe on descriptor 3.
func TestQueryHelper(t *testing.T) {
	name := os.Getenv(helperVar)
	if name == "" {
		t.Skip("runs as the child process of TestQueryBackgroundTerminal")
	}

	report := os.NewFile(3, "report")

	fail := func(err error) {
		fmt.Fprintln(report, "helper:", err)
		os.Exit(1)
	}

	timeout, err := time.ParseDuration(os.Getenv(helperTimeoutVar))
	if err != nil {
		fail(err)
	}

	t.Setenv("TERM", os.Getenv(helperTermVar))
	t.Setenv("STY", os.Getenv(helperScreenVar))

	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)

	before, err := unix.IoctlGetTermios(0, ioctlGetTermios)
	if err != nil {
		fail(err)
	}

	before = settings(before)

	var (
		in  io.Reader = os.Stdin
		out io.Writer = os.Stdout
	)

	switch name {
	case "buffered output":
		out = &bufferedFile{File: os.Stdout}
	case "files with Fd only":
		in, out = fdReader{os.Stdin}, fdWriter{os.Stdout}
	case "standard input and /dev/tty":
		out = openTTY(fail)
	case "/dev/tty and standard output":
		in = openTTY(fail)
	case "/dev/tty and another terminal":
		_, other, ptyErr := openPty()
		if ptyErr != nil {
			fail(ptyErr)
		}

		in, out = openTTY(fail), other
	}

	c, err := QueryBackground(in, out, timeout)

	after, modesErr := unix.IoctlGetTermios(0, ioctlGetTermios)
	if modesErr != nil {
		fail(modesErr)
	}

	fmt.Fprintf(report, "color=%v unsupported=%v deadline=%v restored=%v\n",
		c, errors.Is(err, errors.ErrUnsupported), errors.Is(err, os.ErrDeadlineExceeded), *before == *settings(after))

	if name == "interrupt key" {
		<-interrupts
		fmt.Fprintln(report, "signal=interrupt")
	}

	if _, err := io.WriteString(os.Stdout, "<end>"); err != nil {
		fail(err)
	}

	if err := report.Close(); err != nil {
		os.Exit(1)
	}

	os.Exit(0)
}
