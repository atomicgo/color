package color

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// openConsole opens the console input or output buffer of this process, or
// skips the test when the process has no console.
func openConsole(t *testing.T, name string) *os.File {
	t.Helper()

	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		t.Fatal(err)
	}

	handle, err := windows.CreateFile(path,
		windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Skipf("no console to open as %s: %v", name, err)
	}

	f := os.NewFile(uintptr(handle), name)

	t.Cleanup(func() { closeFile(t, f) })

	return f
}

func consoleMode(t *testing.T, f *os.File) uint32 {
	t.Helper()

	var mode uint32
	if err := windows.GetConsoleMode(windows.Handle(f.Fd()), &mode); err != nil {
		t.Fatalf("GetConsoleMode(%s): %v", f.Name(), err)
	}

	return mode
}

func setConsoleMode(t *testing.T, f *os.File, mode uint32) {
	t.Helper()

	if err := windows.SetConsoleMode(windows.Handle(f.Fd()), mode); err != nil {
		t.Fatalf("SetConsoleMode(%s, %#x): %v", f.Name(), mode, err)
	}
}

// TestDetectConsoleInput checks that Detect leaves a console input buffer
// alone. Its ENABLE_ECHO_INPUT has the value of
// ENABLE_VIRTUAL_TERMINAL_PROCESSING, so setting the one on an input handle
// turns the echo of a password prompt back on.
func TestDetectConsoleInput(t *testing.T) {
	in := openConsole(t, "CONIN$")

	saved := consoleMode(t, in)
	t.Cleanup(func() { setConsoleMode(t, in, saved) })

	modes := []struct {
		name string
		mode uint32
	}{
		{"password prompt", saved&^windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT},
		{"raw", saved &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT)},
	}

	for _, tt := range modes {
		t.Run(tt.name, func(t *testing.T) {
			setConsoleMode(t, in, tt.mode)
			before := consoleMode(t, in)

			if got := Detect(in); got != LevelNone {
				t.Errorf("Detect(CONIN$) = %v; want none", got)
			}

			if after := consoleMode(t, in); after != before {
				t.Errorf("console input mode after Detect = %#x; want it untouched: %#x", after, before)
			}
		})
	}
}

// TestDetectConsoleOutput checks that Detect counts a console screen buffer
// as a terminal and turns on virtual terminal processing for it.
func TestDetectConsoleOutput(t *testing.T) {
	out := openConsole(t, "CONOUT$")

	saved := consoleMode(t, out)
	t.Cleanup(func() { setConsoleMode(t, out, saved) })

	setConsoleMode(t, out, saved&^windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)

	got := Detect(out)

	mode := consoleMode(t, out)
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
		t.Skipf("this console has no virtual terminal processing (mode %#x)", mode)
	}

	if got < Level256 {
		t.Errorf("Detect(CONOUT$) = %v; want 256 or truecolor", got)
	}
}
