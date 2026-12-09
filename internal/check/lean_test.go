//go:build leanmodel

package check

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/schema"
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
		if got := nearest(name, names); got != want {
			t.Errorf("nearest(%q, %q) = %q, but the Lean model gives %q", name, names, got, want)
		}
	}
}

func TestFixableAgreesWithLean(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	names := []string{"user", "commentable", "posts", "tags"}
	var requests []map[string]any
	var models []*schema.Model
	for range 3000 {
		m := &schema.Model{}
		encoded := []any{}
		for range r.IntN(6) {
			rel := &schema.Relation{Name: names[r.IntN(len(names))], Kind: schema.HasMany}
			if r.IntN(3) == 0 {
				rel.Kind = schema.MorphTo
			}
			m.Relations = append(m.Relations, rel)
			encoded = append(encoded, []any{rel.Name, rel.Kind == schema.MorphTo})
		}
		last := r.IntN(2) == 0
		models = append(models, m)
		requests = append(requests, map[string]any{"fn": "fixable", "relations": encoded, "last": last})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want []string
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		if got := fixable(models[i], requests[i]["last"].(bool)); !slices.Equal(got, want) {
			t.Errorf("fixable(%v, last %v) = %q, but the Lean model gives %q", requests[i]["relations"], requests[i]["last"], got, want)
		}
	}
}
