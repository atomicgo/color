package color

import "golang.org/x/sys/unix"

const (
	ioctlGetTermios = unix.TCGETS
	ioctlSetTermios = unix.TCSETS

	// ccDisabled is the value of a control character that is switched off.
	ccDisabled = 0
)
