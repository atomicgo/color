//go:build darwin || freebsd || netbsd || openbsd || dragonfly

package color

import "golang.org/x/sys/unix"

const (
	ioctlGetTermios = unix.TIOCGETA
	ioctlSetTermios = unix.TIOCSETA

	// ccDisabled is the value of a control character that is switched off.
	ccDisabled = 0xff
)
