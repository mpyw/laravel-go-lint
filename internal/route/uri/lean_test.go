//go:build leanmodel

// The test holds uri.go's parser to the Lean model, so it joins its
// namespace.
//
//declscope:namespace uri

package uri

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// genSegments are the segments of generated paths. The plain ones repeat,
// so that a path gets past its first segments.
var genSegments = []string{
	"a", "a", "users", "users", "{a}", "{b}", "{b}", "{_c1}", "{a:slug}", "é", ".",
	"{a?}", "{b?}", "{b:slug?}", "{a...}", "{b...}",
	"", "{", "}", "{a", "a}", "x{a}", "{a}x", "{é}x", `"{a}`,
	"{}", "{?}", "{...}", "{a-b}", "{1a}", "{é}", "{a}{b}", "{a:}", "{:a}", "{a:1}", "{a:b:c}", "{a:b...}", "{a...?}", "{a?...}", "{ a}",
	"b c", "\t",
}

// genParts gives the prefixes of a router and a route's path, with slashes
// at their ends or not.
var genParts = rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
	slashes := rapid.SampledFrom([]string{"", "/", "//"})
	segments := rapid.SliceOfN(rapid.SampledFrom(genSegments), 0, 3).Draw(t, "segments")

	return slashes.Draw(t, "before") + strings.Join(segments, "/") + slashes.Draw(t, "after")
}), 1, 3)

// routeProblem is the Lean model's Problem.
type routeProblem struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// uriMessage is p in the framework's words, which
// TestTheParserIsTheFrameworks holds uri.go's to.
func (p routeProblem) uriMessage() string {
	switch p.Kind {
	case "spaces":
		return "a route's path can't contain spaces"
	case "empty":
		return "a path can't have an empty segment"
	case "mixes":
		return fmt.Sprintf("%q mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}", p.Text)
	case "notParameter":
		return fmt.Sprintf("%q isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores", p.Text)
	case "followsOptional":
		return fmt.Sprintf("only the last parameters of a path may be optional, and %q follows one", p.Text)
	case "notLast":
		return fmt.Sprintf("%q matches the rest of the path, so it must come last", p.Text)
	case "twice":
		return fmt.Sprintf("the parameter %q appears twice", p.Text)
	}

	return p.Kind
}

// TestProblemAgreesWithLean holds Problem to the Lean model's Path.analyze
// on generated prefixes and paths: the same problem, with the same text.
// uri.go's parser is the framework's own, so it holds the model of the
// framework, Path.runtime, to it too.
func TestProblemAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	counts := map[string]int{}
	random.Check(t, 20000, func(t *rapid.T) {
		parts := genParts.Draw(t, "parts")
		var lean *routeProblem
		model.Ask(t, map[string]any{"fn": "routePath", "parts": parts}, &lean)
		want, kind := "", "none"
		if lean != nil {
			want, kind = lean.uriMessage(), lean.Kind
		}
		if got := Problem(parts...); got != want {
			t.Errorf("Problem(%q) is %q, but the Lean model's is %q", parts, got, want)
		}
		counts[kind]++
		last := len(parts) - 1
		if lean != nil && Problem(parts[:last]...) == "" && Problem(parts[last]) == "" {
			counts[kind+" of the whole path only"]++
		}
	})
	t.Logf("problems: %v", counts)
	// A generator that never makes a problem would compare less than it
	// claims.
	for _, k := range []string{
		"none", "spaces", "empty", "mixes", "notParameter", "followsOptional", "notLast", "twice",
		"followsOptional of the whole path only", "notLast of the whole path only", "twice of the whole path only",
	} {
		if counts[k] < 20 {
			t.Errorf("only %d generated paths have the problem %s: %v", counts[k], k, counts)
		}
	}
}
