//go:build leanmodel

// The tests hold suggest.go's distance and Nearest to the Lean model, so
// they join its namespace.
//
//declscope:namespace suggest

package suggest

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// leanWord gives words of up to n runes. The runes have one, two and three
// bytes, so a model that counted bytes instead of runes would disagree.
func leanWord(n int) *rapid.Generator[string] {
	return rapid.StringOfN(rapid.RuneFrom([]rune("abcé日")), 0, n, -1)
}

func TestDistanceAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	random.Check(t, 3000, func(t *rapid.T) {
		a, b := leanWord(6).Draw(t, "a"), leanWord(6).Draw(t, "b")
		var want int
		model.Ask(t, map[string]any{"fn": "distance", "a": a, "b": b}, &want)
		if got := distance(a, b); got != want {
			t.Errorf("distance(%q, %q) = %d, but the Lean model gives %d", a, b, got, want)
		}
	})
}

func TestNearestAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	random.Check(t, 3000, func(t *rapid.T) {
		name, names := leanWord(6).Draw(t, "name"), rapid.SliceOfN(leanWord(5), 0, 5).Draw(t, "names")
		var want string
		model.Ask(t, map[string]any{"fn": "nearest", "name": name, "names": names}, &want)
		if got := Nearest(name, names); got != want {
			t.Errorf("Nearest(%q, %q) = %q, but the Lean model gives %q", name, names, got, want)
		}
	})
}
