package random

import (
	"slices"
	"testing"
	"time"
)

// TestShrinkFindsTheSmallestCase makes lists small that fail for two of their
// numbers, whatever is around those.
func TestShrinkFindsTheSmallestCase(t *testing.T) {
	draw := func(r Rand) []int {
		list := make([]int, r.IntN(20))
		for i := range list {
			list[i] = r.IntN(1000)
		}

		return list
	}
	batches := 0
	check := func(cases [][]int, fail Fail) {
		batches++
		for i, list := range cases {
			big := slices.DeleteFunc(slices.Clone(list), func(n int) bool { return n < 300 })
			if len(big) > 1 {
				fail(i, "%v", big)
			}
		}
	}
	failed := record(draw, func(n int) int { return n - 1 })
	smallest, why := shrink(failed, 50, time.Now().Add(time.Minute), draw, check)
	if !slices.Equal(smallest.value, []int{300, 300}) || why != "[300 300]" {
		t.Errorf("the smallest case is %v, for %s", smallest.value, why)
	}
	// Each batch is a program.
	if batches > 40 {
		t.Errorf("shrink ran %d batches", batches)
	}
	if again, why := shrink(failed, 50, time.Now(), draw, check); why != "" || !slices.Equal(again.value, failed.value) {
		t.Errorf("without time, shrink gives %v, for %q", again.value, why)
	}
}
