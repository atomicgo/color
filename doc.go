// Package color styles terminal output with colors and text attributes, and
// writes only what the terminal on the other end can show.
//
// The quick way is the fmt-style methods on [Color] and [Style]. They
// detect the terminal on every call, so output that is piped into a file
// stays plain:
//
//	color.Red.Println("build failed")
//	color.Green.Fprintf(os.Stderr, "%d passed\n", n)
//
//	title := color.NewStyle().WithForeground(color.Hex(0x8B8CF9)).WithAttrs(color.Bold)
//	title.Println("Release notes")
//
// # Colors
//
// A [Color] is None, one of the 16 basic colors ([Red], [BrightBlue]), an
// entry of the 256-color palette ([Index]) or a 24-bit value ([RGB],
// [Hex]). [Parse] reads all of them from text. A terminal that cannot show
// a color gets the closest one it has ([Color.Convert]), or the fallback
// you chose with [Color.With256] and [Color.With16].
//
// # Levels
//
// A [Level] says which escape sequences a writer gets:
//
//	LevelNone       no escape sequences: pipes, files, dumb terminals
//	LevelMono       text attributes and hyperlinks, but no colors
//	Level16         the 16 basic colors
//	Level256        the 256-color palette
//	LevelTrueColor  24-bit RGB colors
//
// [Detect] finds the level of a writer from the environment and from
// whether the writer is a terminal. The first rule that applies decides:
//
//  1. NO_COLOR turns colors off. Text attributes such as bold stay, so a
//     terminal gets LevelMono. Pipes, files and dumb terminals get
//     LevelNone.
//  2. FORCE_COLOR and CLICOLOR_FORCE turn colors on, also for pipes, files
//     and dumb terminals.
//  3. CLICOLOR=0 turns colors off as NO_COLOR does.
//  4. A writer that is not a terminal gets LevelNone.
//  5. The terminal decides between Level16, Level256 and LevelTrueColor.
//
// The environment variables, in the order Detect reads them:
//
//	NO_COLOR        any value: no colors, attributes stay on a terminal
//	FORCE_COLOR     "0" or "false": no colors, as with NO_COLOR
//	                "2": at least 256 colors
//	                "3" and higher: true color
//	                any other value: at least 16 colors
//	CLICOLOR_FORCE  any value but "0": at least 16 colors
//	CLICOLOR        "0": no colors, as with NO_COLOR
//	TERM            "dumb": no escape sequences at all
//	                otherwise: how many colors the terminal shows
//	COLORTERM       "truecolor" or "24bit": true color
//	TERM_PROGRAM    a known terminal: how many colors it shows
//
// A variable that is set to the empty string counts as not set. The
// documentation of [Detect] has the exact rules.
//
// A program with a flag such as --color=never overrides Detect with
// [SetLevel]. [ParseLevel] reads a level from text such as "256".
//
// # Explicit rendering
//
// Libraries and programs that manage their own output call [Detect] once
// per writer and then use the pure functions, which take the level as an
// argument: [Style.Apply], [Color.Convert], [Hyperlink] and [Strip].
//
//	level := color.Detect(w)
//	io.WriteString(w, title.Apply(level, "Release notes")+"\n")
//
// # State
//
// The package keeps no state, with one exception: [SetLevel] overrides
// [Detect] for the whole process. Every function is safe for concurrent
// use. [QueryBackground] reads from the terminal and has rules of its own.
//
// # Coming from v0.1
//
// Version 0.2 is a new API. The names of v0.1 map to it like this:
//
//	color.Red("text")                   color.Red.Sprint("text")
//	color.ANSIRed, color.ANSIBrightRed  color.Red, color.BrightRed
//	color.ANSI256Color(208)             color.Index(208)
//	color.NewColorFromRGB(r, g, b)      color.RGB(r, g, b)
//	color.NewColorFromHex("#ff8800")    color.Hex(0xFF8800), or color.Parse for input
//	color.NoColor                       color.None
//	color.NewStyle(fg, bg, color.Bold)  color.NewStyle().WithForeground(fg).
//	                                      WithBackground(bg).WithAttrs(color.Bold)
//	color.Faint                         color.Dim
//	style.Sequence()                    style.Apply(level, text)
//	color.Mode, color.TrueColor, ...    color.Level and color.Detect(w)
//	color.Writer                        Fprint on the writer, Print for standard output
//	color.Printfln, color.Fprintfln     Printf and Fprintf with "\n"
//	color.Success, Info, Warning, ...   removed: build a Style of your own
//	color.Reset                         not needed: a style ends itself
//
// Output changes too: text for a pipe or a file is plain, NO_COLOR and the
// other variables are honored, an RGB color is converted for terminals with
// fewer colors, and a style ends with the codes that turn off what it
// turned on, not with a full reset.
package color
