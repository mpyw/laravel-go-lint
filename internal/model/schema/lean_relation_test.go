//go:build leanmodel

// The tests hold relation.go's reading of a relationship's tag options to
// the Lean model. They read its private options and tables, so they join
// its namespace.
//
//declscope:namespace relation

package schema

import (
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

var leanRelationKinds = []Kind{BelongsTo, HasOne, HasMany, BelongsToMany, MorphTo, MorphOne, MorphMany, MorphToMany, MorphedByMany, HasOneThrough, HasManyThrough}

// leanRelationProblem names the problem a message of readRelationOptions
// states, as Tag.lean's Problem does.
func leanRelationProblem(t rapid.TB, message string) string {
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
	model := leanmodel.Start(t)
	keys := rapid.SampledFrom([]string{"foreign_key", "owner_key", "local_key", "of_many", "scope", "table", "parent_column", "related_column", "name", "through", "bogus"})
	values := rapid.SampledFrom([]string{"", "a", "b", "latest", "oldest", "max:votes", "min:at", "max:", "avg:x", "x.y", "x.y.z"})
	// Most options have a value, some have none, and some are empty.
	options := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
		switch rapid.IntRange(0, 7).Draw(t, "shape") {
		case 0:
			return ""
		case 1:
			return keys.Draw(t, "key")
		}

		return keys.Draw(t, "key") + "=" + values.Draw(t, "value")
	}), 0, 3)
	random.Check(t, 4000, func(t *rapid.T) {
		kind := rapid.SampledFrom(leanRelationKinds).Draw(t, "kind")
		opts := strings.Join(options.Draw(t, "options"), ",")
		var want struct {
			Problem string      `json:"problem"`
			Options [][2]string `json:"options"`
		}
		model.Ask(t, map[string]any{"fn": "tagOptions", "kind": string(kind), "opts": opts}, &want)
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
	})
}

func TestRelationTagOptionTablesAgreeWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	for _, k := range leanRelationKinds {
		var want []string
		model.Ask(t, map[string]any{"fn": "takes", "kind": string(k)}, &want)
		if got := relationTagOptions[k]; !slices.Equal(got, want) {
			t.Errorf("%s takes %q in Go, but %q in the Lean model", k, got, want)
		}
	}
}
