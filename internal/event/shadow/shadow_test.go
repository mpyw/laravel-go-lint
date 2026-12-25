package shadow

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFact(t *testing.T) {
	var fact analysis.Fact = new(Fact)
	fact.AFact()
	if len(Analyzer.FactTypes) != 1 || reflect.TypeOf(Analyzer.FactTypes[0]) != reflect.TypeOf(fact) {
		t.Errorf("the analyzer lists the facts %v, without %T", Analyzer.FactTypes, fact)
	}
}

// matches is (*routing.Channels).match for one pattern (routing/channels.go:280, :293).
func matches(pattern, name string) bool {
	parts, values := strings.Split(pattern, "."), strings.Split(name, ".")
	if len(parts) != len(values) {
		return false
	}
	for i, part := range parts {
		if values[i] == "" || !strings.HasPrefix(part, "{") && part != values[i] {
			return false
		}
	}

	return true
}

// TestCoversIsWhatEachNameShows compares covers with the names of random patterns. The
// part z is in no pattern, so a name with it shows that a text doesn't match any part.
func TestCoversIsWhatEachNameShows(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	some := func(parts ...string) string {
		chosen := make([]string, 1+r.IntN(3))
		for i := range chosen {
			chosen[i] = parts[r.IntN(len(parts))]
		}

		return strings.Join(chosen, ".")
	}
	var names []string
	for _, a := range []string{"", ".a", ".b", ".z"} {
		for _, b := range []string{"", ".a", ".b", ".z"} {
			for _, c := range []string{"a", "b", "z"} {
				names = append(names, c+a+b)
			}
		}
	}
	covered := 0
	for range 2000 {
		a, b := some("a", "b", "{x}", "{y}"), some("a", "b", "{x}", "{y}")
		want := true
		for _, name := range names {
			want = want && (!matches(b, name) || matches(a, name))
		}
		if got := covers(a, b); got != want {
			t.Errorf("covers(%s, %s) is %t, but the names say %t", a, b, got, want)
		}
		if want {
			covered++
		}
	}
	if covered < 100 {
		t.Errorf("only %d of the pairs are covered", covered)
	}
}
