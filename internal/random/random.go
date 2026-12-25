// Package random runs a test on random inputs, which pgregory.net/rapid draws
// and, when one fails, shrinks to a smaller one that fails too.
//
// The inputs are the same in each run, so CI tests what a pull request's
// author did. A failure names the seed of its input: go test, with the test's
// -run and that -rapid.seed, begins with it. -rapid.seed and -rapid.checks
// also look at other inputs, or more of them.
//
// The tests alone use it, so it ships nothing.
package random

import (
	"flag"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"pgregory.net/rapid"
)

// seed is the seed of the first input. rapid makes the others' from it.
const seed = 1

// Check runs prop on so many inputs. It takes over rapid's flags, which the
// whole process shares, so its test can't be parallel.
func Check(t *testing.T, checks int, prop func(*rapid.T)) {
	t.Helper()
	set(t, "checks", strconv.Itoa(checks))
	set(t, "seed", strconv.Itoa(seed))
	// The seed repeats a failure, so rapid leaves no file in testdata/rapid,
	// which later runs would read.
	set(t, "nofailfile", "true")
	rapid.Check(t, prop)
}

// given holds the flags of rapid that the command line or the environment sets.
var given = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{}
	flag.VisitAll(func(f *flag.Flag) {
		if name, ok := strings.CutPrefix(f.Name, "rapid."); ok {
			_, names[name] = os.LookupEnv("RAPID_" + strings.ToUpper(name))
		}
	})
	flag.Visit(func(f *flag.Flag) {
		names[strings.TrimPrefix(f.Name, "rapid.")] = true
	})

	return names
})

// set sets a flag of rapid, unless whoever runs the test did.
func set(t *testing.T, name, value string) {
	t.Helper()
	if !given()[name] {
		force(t, name, value)
	}
}

func force(t *testing.T, name, value string) {
	t.Helper()
	if err := flag.Set("rapid."+name, value); err != nil {
		t.Fatal(err)
	}
}
