//go:build unix

package color

import "golang.org/x/term"

const isWindows = false

// probeFd fills in what the file descriptor fd says about a writer.
func probeFd(fd uintptr, p *probe) {
	p.terminal = term.IsTerminal(int(fd))
}
