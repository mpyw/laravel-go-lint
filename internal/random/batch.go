package random

import (
	"cmp"
	"flag"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
	"time"
)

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
		failed, from := cases[at], first+batch*size+at
		for deadline := time.Now().Add(limit); at >= 0; {
			at = -1
			for tries := range slices.Chunk(smallerThan(failed, draw), size) {
				if time.Now().After(deadline) {
					break
				}
				var reason string
				if at, reason = smallestFailure(tries, check); at >= 0 {
					failed, why = tries[at], reason
					break
				}
			}
		}
		t.Fatalf("%s\nTo begin with this case before it was made smaller, give -run and -rapid.seed=%d", why, from)
	}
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
		for _, less := range []int{1, n / 2, n - 1} {
			if 0 <= less && less < n {
				try(c.choices[:i], []int{less}, c.choices[i+1:])
			}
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
