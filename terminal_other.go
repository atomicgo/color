//go:build !unix && !windows

package color

const isWindows = false

// probeFd leaves p alone: this platform has no terminals Detect knows.
func probeFd(uintptr, *probe) {}
