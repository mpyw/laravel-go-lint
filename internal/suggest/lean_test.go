//go:build leanmodel

// The tests hold suggest.go's distance and Nearest to the Lean model, so
// they join its namespace.
//
//declscope:namespace suggest

package suggest

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
)

// leanAlphabet has runes of one, two and three bytes, so a model that
// counted bytes instead of runes would disagree.
var leanAlphabet = []rune("abcé日")

func leanWord(r *rand.Rand, maxLen int) string {
	n := r.IntN(maxLen + 1)
	w := make([]rune, n)
	for i := range w {
		w[i] = leanAlphabet[r.IntN(len(leanAlphabet))]
	}

	return string(w)
}

func TestDistanceAgreesWithLean(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var requests []map[string]any
	for range 3000 {
		requests = append(requests, map[string]any{"fn": "distance", "a": leanWord(r, 6), "b": leanWord(r, 6)})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want int
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		a, b := requests[i]["a"].(string), requests[i]["b"].(string)
		if got := distance(a, b); got != want {
			t.Errorf("distance(%q, %q) = %d, but the Lean model gives %d", a, b, got, want)
		}
	}
}

func TestNearestAgreesWithLean(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var requests []map[string]any
	for range 3000 {
		names := make([]string, r.IntN(6))
		for i := range names {
			names[i] = leanWord(r, 5)
		}
		requests = append(requests, map[string]any{"fn": "nearest", "name": leanWord(r, 6), "names": names})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want string
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		name, names := requests[i]["name"].(string), requests[i]["names"].([]string)
		if got := Nearest(name, names); got != want {
			t.Errorf("Nearest(%q, %q) = %q, but the Lean model gives %q", name, names, got, want)
		}
	}
}
