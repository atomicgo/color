//go:build windows

package color

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const isWindows = true

// trueColorBuild is the first Windows 10 build whose console shows 24-bit
// colors. Older builds with virtual terminal processing show 256.
const trueColorBuild = 14931

// probeFd fills in what the handle fd says about a writer. It turns on
// virtual terminal processing for a console that has it off and leaves it
// on. Setting a mode that is already set changes nothing, so this works
// next to other code that does the same.
func probeFd(fd uintptr, p *probe) {
	handle := windows.Handle(fd)

	var mode uint32
	if windows.GetConsoleMode(handle, &mode) != nil {
		// Not a console. mintty and Git Bash hand native programs a pipe
		// with a telling name as their terminal.
		p.terminal = isPtyPipe(handle)

		return
	}

	// A console input buffer is no place to write to. Its mode must stay
	// as it is: ENABLE_ECHO_INPUT has the value of
	// ENABLE_VIRTUAL_TERMINAL_PROCESSING, and SetConsoleMode applies the
	// flag even when it reports an error.
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(handle, &info) != nil {
		return
	}

	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
		if windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
			p.legacy = true

			return
		}
	}

	p.terminal = true
	p.console = Level256

	if _, _, build := windows.RtlGetNtVersionNumbers(); build >= trueColorBuild {
		p.console = LevelTrueColor
	}
}

// isPtyPipe reports whether handle is a pipe that an MSYS2 or Cygwin
// terminal uses as the terminal of the program.
func isPtyPipe(handle windows.Handle) bool {
	if t, err := windows.GetFileType(handle); err != nil || t != windows.FILE_TYPE_PIPE {
		return false
	}

	// FILE_NAME_INFO: the length of the name in bytes, then the name in
	// UTF-16 without a terminator.
	var info struct {
		length uint32
		name   [windows.MAX_PATH]uint16
	}

	err := windows.GetFileInformationByHandleEx(
		handle, windows.FileNameInfo,
		(*byte)(unsafe.Pointer(&info)), //nolint:gosec // the call fills the struct through this pointer.
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		return false
	}

	n := min(int(info.length/2), len(info.name))

	return isPtyPipeName(windows.UTF16ToString(info.name[:n]))
}
