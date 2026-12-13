//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package color

import (
	"io"
	"time"
)

// askBackground asks nothing: this platform has no terminal query.
func askBackground(io.Reader, io.Writer, time.Duration, func(string) string) (Color, error) {
	return None, notAsked("no terminal query on this platform")
}
