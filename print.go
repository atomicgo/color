package color

import (
	"fmt"
	"io"
	"os"
)

// Sprint formats like [fmt.Sprint] and styles the result for standard
// output, at the level Detect(os.Stdout) returns. For text that goes
// somewhere else, use [Style.Fprint] or [Style.Apply].
func (s Style) Sprint(a ...any) string {
	return s.Apply(Detect(os.Stdout), fmt.Sprint(a...))
}

// Sprintln formats like [fmt.Sprintln] and styles the result for standard
// output. The trailing newline stays outside the styling.
func (s Style) Sprintln(a ...any) string {
	return s.Apply(Detect(os.Stdout), fmt.Sprintln(a...))
}

// Sprintf formats like [fmt.Sprintf] and styles the result for standard
// output.
func (s Style) Sprintf(format string, a ...any) string {
	return s.Apply(Detect(os.Stdout), fmt.Sprintf(format, a...))
}

// Fprint formats like [fmt.Fprint], styles the result at the level
// Detect(w) returns and writes it to w.
func (s Style) Fprint(w io.Writer, a ...any) (n int, err error) {
	return io.WriteString(w, s.Apply(Detect(w), fmt.Sprint(a...)))
}

// Fprintln formats like [fmt.Fprintln], styles the result at the level
// Detect(w) returns and writes it to w.
func (s Style) Fprintln(w io.Writer, a ...any) (n int, err error) {
	return io.WriteString(w, s.Apply(Detect(w), fmt.Sprintln(a...)))
}

// Fprintf formats like [fmt.Fprintf], styles the result at the level
// Detect(w) returns and writes it to w.
func (s Style) Fprintf(w io.Writer, format string, a ...any) (n int, err error) {
	return io.WriteString(w, s.Apply(Detect(w), fmt.Sprintf(format, a...)))
}

// Print formats like [fmt.Print] and writes the styled result to standard
// output. It discards the write error. Use [Style.Fprint] to get it.
func (s Style) Print(a ...any) {
	_, _ = s.Fprint(os.Stdout, a...) // Print has no error result, like log.Print.
}

// Println formats like [fmt.Println] and writes the styled result to
// standard output. It discards the write error.
func (s Style) Println(a ...any) {
	_, _ = s.Fprintln(os.Stdout, a...) // See Print.
}

// Printf formats like [fmt.Printf] and writes the styled result to standard
// output. It discards the write error.
func (s Style) Printf(format string, a ...any) {
	_, _ = s.Fprintf(os.Stdout, format, a...) // See Print.
}

// Sprint formats like [fmt.Sprint] and colors the result with c as
// foreground, for standard output. See [Style.Sprint].
func (c Color) Sprint(a ...any) string { return Style{fg: c}.Sprint(a...) }

// Sprintln formats like [fmt.Sprintln] and colors the result with c as
// foreground, for standard output.
func (c Color) Sprintln(a ...any) string { return Style{fg: c}.Sprintln(a...) }

// Sprintf formats like [fmt.Sprintf] and colors the result with c as
// foreground, for standard output.
func (c Color) Sprintf(format string, a ...any) string { return Style{fg: c}.Sprintf(format, a...) }

// Fprint formats like [fmt.Fprint], colors the result with c as foreground
// at the level Detect(w) returns and writes it to w.
func (c Color) Fprint(w io.Writer, a ...any) (n int, err error) { return Style{fg: c}.Fprint(w, a...) }

// Fprintln formats like [fmt.Fprintln], colors the result with c as
// foreground at the level Detect(w) returns and writes it to w.
func (c Color) Fprintln(w io.Writer, a ...any) (n int, err error) {
	return Style{fg: c}.Fprintln(w, a...)
}

// Fprintf formats like [fmt.Fprintf], colors the result with c as
// foreground at the level Detect(w) returns and writes it to w.
func (c Color) Fprintf(w io.Writer, format string, a ...any) (n int, err error) {
	return Style{fg: c}.Fprintf(w, format, a...)
}

// Print formats like [fmt.Print] and writes the result to standard output,
// with c as foreground. It discards the write error.
func (c Color) Print(a ...any) { Style{fg: c}.Print(a...) }

// Println formats like [fmt.Println] and writes the result to standard
// output, with c as foreground. It discards the write error.
func (c Color) Println(a ...any) { Style{fg: c}.Println(a...) }

// Printf formats like [fmt.Printf] and writes the result to standard
// output, with c as foreground. It discards the write error.
func (c Color) Printf(format string, a ...any) { Style{fg: c}.Printf(format, a...) }
