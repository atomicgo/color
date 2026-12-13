package color_test

import (
	"fmt"
	"os"
	"time"

	"atomicgo.dev/color"
)

func Example() {
	// The fmt-style methods detect the terminal on every call. Output that
	// is piped, as in this example, stays plain.
	color.Red.Println("build failed")
	color.Green.Printf("%d passed\n", 12)

	title := color.NewStyle().WithForeground(color.Hex(0x8B8CF9)).WithAttrs(color.Bold)
	title.Println("Release notes")

	// Sprint mixes with plain fmt calls.
	fmt.Println("status:", color.Yellow.Sprint("pending"))
	// Output:
	// build failed
	// 12 passed
	// Release notes
	// status: pending
}

// A style renders for the level you pass in, so every terminal gets what it
// can show.
func Example_levels() {
	title := color.NewStyle().WithForeground(color.Hex(0x8B8CF9)).WithAttrs(color.Bold)

	for _, level := range []color.Level{
		color.LevelTrueColor, color.Level256, color.Level16, color.LevelMono, color.LevelNone,
	} {
		fmt.Printf("%-9s %q\n", level, title.Apply(level, "Hi"))
	}
	// Output:
	// truecolor "\x1b[1;38;2;139;140;249mHi\x1b[22;39m"
	// 256       "\x1b[1;38;5;105mHi\x1b[22;39m"
	// 16        "\x1b[1;94mHi\x1b[22;39m"
	// mono      "\x1b[1mHi\x1b[22m"
	// none      "Hi"
}

// A color can carry the colors to use on terminals with fewer colors.
func Example_fallbacks() {
	// The automatic conversion gives this violet the same basic color as a
	// light blue. The fallbacks keep the two apart on small palettes.
	iris := color.Hex(0x8B8CF9).With256(color.Index(105)).With16(color.Magenta)

	fmt.Println(iris.Convert(color.LevelTrueColor))
	fmt.Println(iris.Convert(color.Level256))
	fmt.Println(iris.Convert(color.Level16))
	fmt.Println(color.Hex(0x8B8CF9).Convert(color.Level16))
	// Output:
	// #8b8cf9/105/magenta
	// 105
	// magenta
	// brightblue
}

// Colors and styles can come from a flag, a config file or an environment
// variable.
func Example_parse() {
	c, err := color.Parse("#8b8cf9")
	fmt.Println(c, err)

	s, err := color.ParseStyle("bold underline red on 236")
	fmt.Println(s, err)
	fmt.Printf("%q\n", s.Apply(color.Level256, "x"))

	_, err = color.Parse("purple")
	fmt.Println(err)
	// Output:
	// #8b8cf9 <nil>
	// bold underline red on 236 <nil>
	// "\x1b[1;4;31;48;5;236mx\x1b[22;24;39;49m"
	// color: parse color "purple": invalid syntax
}

// A gradient gives one color per cell of a bar or a heat map.
func Example_gradient() {
	heat := color.NewGradient(color.Hex(0x7EE08A), color.Hex(0xF2B65A), color.Hex(0xFF7A85))

	for _, c := range heat.Colors(5) {
		fmt.Println(c)
	}
	// Output:
	// #7ee08a
	// #c2cd73
	// #f2b65a
	// #fa9a73
	// #ff7a85
}

func ExampleRGB() {
	fmt.Println(color.RGB(139, 140, 249))
	fmt.Println(color.Hex(0x8B8CF9))
	fmt.Println(color.Hex(0x8B8CF9) == color.RGB(139, 140, 249))
	// Output:
	// #8b8cf9
	// #8b8cf9
	// true
}

func ExampleIndex() {
	fmt.Println(color.Index(208))

	// The first 16 entries are the basic colors.
	fmt.Println(color.Index(1), color.Index(1) == color.Red)
	// Output:
	// 208
	// red true
}

func ExampleParse() {
	for _, s := range []string{"#8b8cf9", "bright-blue", "208", "none", "#8b8cf9/105/blue", "purple"} {
		c, err := color.Parse(s)
		fmt.Println(c, err)
	}
	// Output:
	// #8b8cf9 <nil>
	// brightblue <nil>
	// 208 <nil>
	// none <nil>
	// #8b8cf9/105/blue <nil>
	// none color: parse color "purple": invalid syntax
}

func ExampleColor_Convert() {
	orange := color.Hex(0xFF8800)

	fmt.Println(orange.Convert(color.LevelTrueColor))
	fmt.Println(orange.Convert(color.Level256))
	fmt.Println(orange.Convert(color.Level16))
	fmt.Println(orange.Convert(color.LevelMono))
	// Output:
	// #ff8800
	// 208
	// brightyellow
	// none
}

func ExampleColor_With16() {
	// Without a fallback, orange becomes bright yellow on 16 colors.
	orange := color.Hex(0xFF8800).With16(color.Red)
	fmt.Println(orange.Convert(color.Level16))

	// A None fallback leaves the text uncolored at that level.
	tint := color.Hex(0x454B5E).With16(color.None)
	fmt.Println(tint.Convert(color.Level16))
	// Output:
	// red
	// none
}

func ExampleColor_Mix() {
	red, green := color.Hex(0xFF0000), color.Hex(0x00FF00)

	fmt.Println(red.Mix(green, 0))
	fmt.Println(red.Mix(green, 0.5))
	fmt.Println(red.Mix(green, 1))
	// Output:
	// #ff0000
	// #d0a800
	// #00ff00
}

func ExampleColor_IsDark() {
	fmt.Println(color.Hex(0x1E1E2E).IsDark())
	fmt.Println(color.Hex(0xEFF1F5).IsDark())
	// Output:
	// true
	// false
}

func ExampleColor_Sprint() {
	// SetLevel stands in for a terminal here. A real program leaves the
	// level to Detect.
	color.SetLevel(color.Level16)
	defer color.ResetLevel()

	fmt.Printf("%q\n", "status: "+color.Yellow.Sprint("pending"))
	// Output:
	// "status: \x1b[33mpending\x1b[39m"
}

func ExampleColor_Print() {
	// Print adds no line break, like fmt.Print.
	color.Cyan.Print("downloading ", 3, " files")
	color.Cyan.Print("\n")
	// Output:
	// downloading 3 files
}

func ExampleColor_Fprintln() {
	// Standard output is a pipe in this example, so the text is plain.
	color.Red.Fprintln(os.Stdout, "error:", "disk full")
	// Output:
	// error: disk full
}

func ExampleNewStyle() {
	warning := color.NewStyle().
		WithForeground(color.Black).
		WithBackground(color.Yellow).
		WithAttrs(color.Bold | color.Underline)

	fmt.Println(warning)
	fmt.Printf("%q\n", warning.Apply(color.Level16, "careful"))
	// Output:
	// bold underline black on yellow
	// "\x1b[1;4;30;43mcareful\x1b[22;24;39;49m"
}

func ExampleParseStyle() {
	s, err := color.ParseStyle("bold underline red on 236")
	fmt.Println(s, err)
	fmt.Printf("%q\n", s.Apply(color.Level256, "x"))
	// Output:
	// bold underline red on 236 <nil>
	// "\x1b[1;4;31;48;5;236mx\x1b[22;24;39;49m"
}

func ExampleStyle_Apply() {
	title := color.NewStyle().WithForeground(color.Hex(0x8B8CF9)).WithAttrs(color.Bold)

	// Each line is styled on its own, and the line break stays outside.
	fmt.Printf("%q\n", title.Apply(color.Level256, "Release\nnotes"))
	// Output:
	// "\x1b[1;38;5;105mRelease\x1b[22;39m\n\x1b[1;38;5;105mnotes\x1b[22;39m"
}

func ExampleStyle_Apply_nested() {
	level := color.Level16
	bold := color.NewStyle().WithAttrs(color.Bold)

	// The inner style ends its own color and leaves the bold of the outer
	// style on.
	inner := color.NewStyle().WithForeground(color.Red).Apply(level, "failed")

	fmt.Printf("%q\n", bold.Apply(level, "2 tests "+inner+" in 3s"))
	// Output:
	// "\x1b[1m2 tests \x1b[31mfailed\x1b[39m in 3s\x1b[22m"
}

func ExampleStyle_WithAttrs() {
	s := color.NewStyle().WithAttrs(color.Bold)

	// WithAttrs replaces the attributes. To add one, pass the old ones too.
	fmt.Println(s.WithAttrs(color.Italic))
	fmt.Println(s.WithAttrs(s.Attrs() | color.Italic))
	// Output:
	// italic
	// bold italic
}

func ExampleStyle_Print() {
	header := color.NewStyle().WithAttrs(color.Bold)

	header.Print("Name", "\t", "Size", "\n")
	// Output:
	// Name	Size
}

func ExampleStyle_Fprintf() {
	header := color.NewStyle().WithAttrs(color.Bold)

	// Standard output is a pipe in this example, so the text is plain.
	header.Fprintf(os.Stdout, "%d packages\n", 12)
	// Output:
	// 12 packages
}

func ExampleDetect() {
	// Detect once per writer, then render with that level. Standard output
	// is a pipe in this example, which gets no escape sequences.
	level := color.Detect(os.Stdout)
	warn := color.NewStyle().WithForeground(color.Yellow).WithAttrs(color.Bold)

	fmt.Println(level)
	fmt.Println(warn.Apply(level, "warning:"), "disk almost full")
	// Output:
	// none
	// warning: disk almost full
}

func ExampleSetLevel() {
	// A --color=always flag.
	color.SetLevel(color.LevelTrueColor)
	defer color.ResetLevel()

	fmt.Printf("%q\n", color.Hex(0xFF8800).Sprint("always"))
	// Output:
	// "\x1b[38;2;255;136;0malways\x1b[39m"
}

func ExampleParseLevel() {
	// A --color-level flag: the value overrides Detect for the process.
	level, err := color.ParseLevel("256")
	if err != nil {
		fmt.Println(err)
		return
	}

	color.SetLevel(level)
	defer color.ResetLevel()

	fmt.Printf("%q\n", color.Hex(0xFF8800).Sprint("orange"))

	_, err = color.ParseLevel("always")
	fmt.Println(err)
	// Output:
	// "\x1b[38;5;208morange\x1b[39m"
	// color: parse level "always": invalid syntax
}

func ExampleNewGradient() {
	heat := color.NewGradient(color.Hex(0x7EE08A), color.Hex(0xF2B65A), color.Hex(0xFF7A85))

	fmt.Println(heat.At(0), heat.At(0.5), heat.At(1))
	fmt.Println(heat.At(0.25))
	// Output:
	// #7ee08a #f2b65a #ff7a85
	// #c2cd73
}

func ExampleAdaptive() {
	accent := color.Adaptive{Light: color.Hex(0x4B4DD8), Dark: color.Hex(0x8B8CF9)}

	fmt.Println(accent.Pick(color.Hex(0x1E1E2E).IsDark()))
	fmt.Println(accent.Pick(color.Hex(0xFAFAFA).IsDark()))
	// Output:
	// #8b8cf9
	// #4b4dd8
}

func ExampleQueryBackground() {
	accent := color.Adaptive{Light: color.Hex(0x4B4DD8), Dark: color.Hex(0x8B8CF9)}

	// Ask once, at the start of the program. In this example the input is
	// no terminal, so there is nobody to ask.
	bg, err := color.QueryBackground(os.Stdin, os.Stdout, 100*time.Millisecond)
	if err != nil {
		fmt.Println("unknown background, assuming dark")
	}

	fmt.Println(accent.Pick(err != nil || bg.IsDark()))
	// Output:
	// unknown background, assuming dark
	// #8b8cf9
}

func ExampleHyperlink() {
	fmt.Printf("%q\n", color.Hyperlink(color.Level16, "docs", "https://pterm.sh"))
	fmt.Printf("%q\n", color.Hyperlink(color.LevelNone, "docs", "https://pterm.sh"))
	// Output:
	// "\x1b]8;;https://pterm.sh\x1b\\docs\x1b]8;;\x1b\\"
	// "docs"
}

func ExampleStrip() {
	styled := color.NewStyle().WithForeground(color.Red).Apply(color.LevelTrueColor, "error")

	fmt.Println(len(styled), len(color.Strip(styled)), color.Strip(styled))
	// Output:
	// 15 5 error
}
