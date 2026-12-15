//go:build leanmodel

// The tests hold relation.go's reading of a relationship's tag options to
// the Lean model. They read its private options and tables, so they join
// its namespace.
//
//declscope:namespace relation

package schema

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
)

var leanRelationKinds = []Kind{BelongsTo, HasOne, HasMany, BelongsToMany, MorphTo, MorphOne, MorphMany, MorphToMany, MorphedByMany, HasOneThrough, HasManyThrough}

// leanRelationProblem names the problem a message of readRelationOptions
// states, as Tag.lean's Problem does.
func leanRelationProblem(t *testing.T, message string) string {
	t.Helper()
	for part, name := range map[string]string{
		"takes no options":   "takesNoOptions",
		"each with a value":  "badOption",
		"but of_many is":     "badOfMany",
		"names the morph_to": "needsName",
		"intermediate model": "needsThrough",
	} {
		if strings.Contains(message, part) {
			return name
		}
	}
	t.Fatalf("readRelationOptions gave a message Tag.lean has no problem for: %s", message)

	return ""
}

func TestRelationTagOptionsAgreeWithLean(t *testing.T) {
	keys := []string{"foreign_key", "owner_key", "local_key", "of_many", "scope", "table", "parent_column", "related_column", "name", "through", "bogus"}
	values := []string{"", "a", "b", "latest", "oldest", "max:votes", "min:at", "max:", "avg:x", "x.y", "x.y.z"}
	r := rand.New(rand.NewPCG(5, 6))
	var requests []map[string]any
	for range 4000 {
		var opts []string
		for range r.IntN(4) {
			switch r.IntN(8) {
			case 0:
				opts = append(opts, keys[r.IntN(len(keys))])
			case 1:
				opts = append(opts, "")
			default:
				opts = append(opts, keys[r.IntN(len(keys))]+"="+values[r.IntN(len(values))])
			}
		}
		kind := leanRelationKinds[r.IntN(len(leanRelationKinds))]
		requests = append(requests, map[string]any{"fn": "tagOptions", "kind": string(kind), "opts": strings.Join(opts, ",")})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want struct {
			Problem string      `json:"problem"`
			Options [][2]string `json:"options"`
		}
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		kind, opts := Kind(requests[i]["kind"].(string)), requests[i]["opts"].(string)
		rel := &Relation{Kind: kind}
		got := struct {
			Problem string
			Options [][2]string
		}{}
		if message := readRelationOptions(rel, opts); message != "" {
			got.Problem = leanRelationProblem(t, message)
		} else {
			for _, o := range rel.options {
				got.Options = append(got.Options, [2]string{o.key, o.value})
			}
		}
		if got.Problem != want.Problem || (want.Problem == "" && !slices.Equal(got.Options, want.Options)) {
			t.Errorf("%s %q: Go gives %+v, but the Lean model gives %+v", kind, opts, got, want)
		}
	}
}

func TestRelationTagOptionTablesAgreeWithLean(t *testing.T) {
	var requests []map[string]any
	for _, k := range leanRelationKinds {
		requests = append(requests, map[string]any{"fn": "takes", "kind": string(k)})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want []string
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		if got := relationTagOptions[leanRelationKinds[i]]; !slices.Equal(got, want) {
			t.Errorf("%s takes %q in Go, but %q in the Lean model", leanRelationKinds[i], got, want)
		}
	}
}
