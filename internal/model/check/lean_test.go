//go:build leanmodel

package check

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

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
