// Package suggest finds the name that a wrong one was likely meant to be,
// for the "did you mean" part of a report. It knows nothing of any area of
// the framework, so every analyzer that reports a name can use it.
package suggest

import "fmt"

// Hint is the hint of a report that suggests near, or "" when that is empty.
func Hint(near string) string {
	if near == "" {
		return ""
	}

	return fmt.Sprintf("did you mean %q?", near)
}

// Nearest returns the one name in names closest to name by edit distance,
// when it is close enough to be a typo of it, or "".
func Nearest(name string, names []string) string {
	best, bestDistance, tie := "", 0, false
	for _, n := range names {
		d := distance(name, n)
		switch {
		case best == "" || d < bestDistance:
			best, bestDistance, tie = n, d, false
		case d == bestDistance:
			tie = true
		}
	}
	if best == "" || tie || bestDistance > max(1, len([]rune(name))/3) {
		return ""
	}

	return best
}

// distance is the optimal string alignment distance between a and b, by
// rune: the edits to turn one into the other, each an insertion, a
// deletion, a substitution, or a swap of two neighbors, as in nmae.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}

	return d[len(ra)][len(rb)]
}
