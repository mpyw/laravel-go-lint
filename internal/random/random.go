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
	"cmp"
	"flag"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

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
	if given()[name] {
		return
	}
	if err := flag.Set("rapid."+name, value); err != nil {
		t.Fatal(err)
	}
}

// A Rand picks evenly, as the one of math/rand/v2 does, where rapid's ranges
// favor the small numbers: the shares in a generator are those that its code
// says. A failing input shrinks towards 0 at each place, so 0 should be the
// plainest choice. Where the last case of a switch is that one, write
// switch n - 1 - r.IntN(n).
//
// A generator that takes a Rand serves Check, by From, and Batch.
type Rand struct{ pick func(n int) int }

// From is a Rand of rapid's bits. Use it in a rapid.Custom, since rapid logs
// each bit of a failing input outside of one.
func From(t *rapid.T) Rand {
	return Rand{func(n int) int {
		for {
			picked := 0
			for range bits.Len(uint(n - 1)) {
				picked <<= 1
				if rapid.Bool().Draw(t, "bit") {
					picked++
				}
			}
			if picked < n {
				return picked
			}
		}
	}}
}

// IntN picks a number from 0 up to n, without n.
func (r Rand) IntN(n int) int { return r.pick(n) }

// OneIn is true once in n times. The smallest input says no, so a generator that
// asks it for the rare shapes shrinks to the common ones.
func (r Rand) OneIn(n int) bool { return r.IntN(n) == n-1 }

// Perm gives the numbers from 0 up to n, without n, in any order. The smallest
// input gives them in theirs.
//
//declscope:ignore overexported // the gen_test.go files of internal/model/check and internal/validation/form, behind tags
func (r Rand) Perm(n int) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	for i := range order {
		j := i + r.IntN(n-i)
		order[i], order[j] = order[j], order[i]
	}

	return order
}

// Pick picks one of the values. The smallest input gives the first.
func Pick[E any](r Rand, of ...E) E { return of[r.IntN(len(of))] }

// Fail fails the case of a batch at a place, and says why.
type Fail func(at int, format string, args ...any)

// Batch draws size cases and gives them to check at once, batches times. It is
// for a check that builds a program, which takes too long for each case.
//
// rapid shrinks a case by one try after another, and each would build a
// program. So Batch shrinks the first case that fails itself: it gives check
// many smaller ones at once, and goes on from the smallest that fails.
// -rapid.seed and -rapid.shrinktime are for it too.
func Batch[C any](t *testing.T, batches, size int, draw func(Rand) C, check func(cases []C, fail Fail)) {
	t.Helper()
	first, err := strconv.Atoi(option(t, "seed", strconv.Itoa(seed)))
	if err != nil {
		t.Fatal(err)
	}
	limit, err := time.ParseDuration(option(t, "shrinktime", "2m"))
	if err != nil {
		t.Fatal(err)
	}
	for batch := range batches {
		cases := make([]drawn[C], size)
		for i := range cases {
			cases[i] = record(draw, rand.New(rand.NewPCG(uint64(first+batch*size+i), 0)).IntN)
		}
		at, why := smallestFailure(cases, check)
		if at < 0 {
			continue
		}
		if _, smaller := shrink(cases[at], size, time.Now().Add(limit), draw, check); smaller != "" {
			why = smaller
		}
		t.Fatalf("%s\nTo begin with this case before it was made smaller, give -run and -rapid.seed=%d", why, first+batch*size+at)
	}
}

// shrink gives the smallest case that it finds, from failed on, until the
// deadline, and why it fails, or "" when none is smaller than failed.
func shrink[C any](failed drawn[C], size int, deadline time.Time, draw func(Rand) C, check func([]C, Fail)) (smallest drawn[C], why string) {
	for found := true; found; {
		found = false
		for tries := range slices.Chunk(smallerThan(failed, draw), size) {
			if time.Now().After(deadline) {
				break
			}
			if at, reason := smallestFailure(tries, check); at >= 0 {
				failed, why, found = tries[at], reason, true
				break
			}
		}
	}

	return failed, why
}

// drawn is a case, and the numbers that it was drawn with, without the 0s at
// the end.
type drawn[C any] struct {
	choices []int
	value   C
}

func (d drawn[C]) less(than drawn[C]) bool {
	return cmp.Or(cmp.Compare(len(d.choices), len(than.choices)), slices.Compare(d.choices, than.choices)) < 0
}

// record draws a case with the numbers of pick.
func record[C any](draw func(Rand) C, pick func(n int) int) drawn[C] {
	d := drawn[C]{}
	d.value = draw(Rand{func(n int) int {
		d.choices = append(d.choices, pick(n))
		return d.choices[len(d.choices)-1]
	}})
	for len(d.choices) > 0 && d.choices[len(d.choices)-1] == 0 {
		d.choices = d.choices[:len(d.choices)-1]
	}

	return d
}

// replay gives the choices again, then 0 on and on. A choice that is too large
// for its place becomes the largest one there.
func replay(choices []int) func(n int) int {
	return func(n int) int {
		if len(choices) == 0 {
			return 0
		}
		at := min(choices[0], n-1)
		choices = choices[1:]

		return at
	}
}

// smallestFailure gives the place of the smallest case that fails, or -1, and
// why it fails.
func smallestFailure[C any](cases []drawn[C], check func([]C, Fail)) (smallest int, why string) {
	values := make([]C, len(cases))
	for i, c := range cases {
		values[i] = c.value
	}
	smallest = -1
	check(values, func(at int, format string, args ...any) {
		if smallest < 0 || cases[at].less(cases[smallest]) {
			smallest, why = at, fmt.Sprintf(format, args...)
		}
	})

	return smallest, why
}

// smallerThan gives the cases that are smaller than c: without some of its
// choices, with 0 for some, or with a smaller number for one. Those that change
// most come first.
func smallerThan[C any](c drawn[C], draw func(Rand) C) []drawn[C] {
	var all []drawn[C]
	seen := map[string]bool{}
	try := func(parts ...[]int) {
		d := record(draw, replay(slices.Concat(parts...)))
		if key := fmt.Sprint(d.choices); d.less(c) && !seen[key] {
			seen[key], all = true, append(all, d)
		}
	}
	for span := len(c.choices); span > 0; span /= 2 {
		for i := 0; i+span <= len(c.choices); i += max(span/2, 1) {
			try(c.choices[:i], c.choices[i+span:])
			try(c.choices[:i], make([]int, span), c.choices[i+span:])
		}
	}
	for i, n := range c.choices {
		for less := n / 2; less > 0; less /= 2 {
			try(c.choices[:i], []int{n - less}, c.choices[i+1:])
		}
	}

	return all
}

// option is the value of a flag of rapid, or our own when it isn't given.
func option(t *testing.T, name, own string) string {
	t.Helper()
	set(t, name, own)

	return flag.Lookup("rapid." + name).Value.String()
}
