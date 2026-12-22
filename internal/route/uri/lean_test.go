//go:build leanmodel

// The test holds uri.go's parser to the Lean model, so it joins its
// namespace.
//
//declscope:namespace uri

package uri

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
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

// genParts generates the prefixes of a router and a route's path, with
// slashes at their ends or not.
func genParts(r *rand.Rand) []string {
	parts := make([]string, 1+r.IntN(3))
	for i := range parts {
		slash := func() {
			for range r.IntN(3) {
				parts[i] += "/"
			}
		}
		slash()
		for j := range r.IntN(4) {
			if j > 0 {
				parts[i] += "/"
			}
			parts[i] += genSegments[r.IntN(len(genSegments))]
		}
		slash()
	}

	return parts
}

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
	r := rand.New(rand.NewPCG(7, 3))
	var paths [][]string
	var requests []map[string]any
	for range 20000 {
		parts := genParts(r)
		paths = append(paths, parts)
		requests = append(requests, map[string]any{"fn": "routePath", "parts": parts})
	}
	counts := map[string]int{}
	for i, answer := range leanmodel.Ask(t, requests) {
		var lean *routeProblem
		if err := json.Unmarshal(answer, &lean); err != nil {
			t.Fatal(err)
		}
		want, kind := "", "none"
		if lean != nil {
			want, kind = lean.uriMessage(), lean.Kind
		}
		if got := Problem(paths[i]...); got != want {
			t.Errorf("Problem(%q) is %q, but the Lean model's is %q", paths[i], got, want)
		}
		counts[kind]++
		if lean != nil && Problem(paths[i][:len(paths[i])-1]...) == "" && Problem(paths[i][len(paths[i])-1]) == "" {
			counts[kind+" of the whole path only"]++
		}
	}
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
