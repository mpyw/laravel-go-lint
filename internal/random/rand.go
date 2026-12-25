package random

import (
	"math/bits"

	"pgregory.net/rapid"
)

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
