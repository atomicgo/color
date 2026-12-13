package color

import (
	"flag"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

// update rewrites the golden files in testdata. It has no effect when the CI
// variable is set, so a CI run can never bless its own output.
var update = flag.Bool("update", false, "rewrite golden files")

// detectVars lists every environment variable that Detect and
// QueryBackground read.
var detectVars = []string{
	"NO_COLOR", "FORCE_COLOR", "CLICOLOR", "CLICOLOR_FORCE",
	"TERM", "COLORTERM", "TERM_PROGRAM", "TERMINAL_EMULATOR", "WT_SESSION",
	"ConEmuANSI", "STY", "GITHUB_ACTIONS", "GITEA_ACTIONS", "CIRCLECI",
	"COLORFGBG",
}

// TestMain removes the color variables of the machine that runs the tests.
// Tests and examples that go through Detect then see the same environment
// everywhere, and a test that needs a variable sets it itself.
func TestMain(m *testing.M) {
	ci := os.Getenv("CI") != ""

	for _, name := range detectVars {
		os.Unsetenv(name)
	}

	flag.Parse()

	if ci {
		*update = false
	}

	os.Exit(m.Run())
}

// newRand returns a source of test inputs that gives the same sequence on
// every run.
func newRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed)) //nolint:gosec // test inputs, nothing secret.
}

// closeFile closes a file of the test and reports a failure to do so.
func closeFile(t testing.TB, c io.Closer) {
	t.Helper()

	if err := c.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

// env returns a getenv function that knows only the given variables.
func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}
