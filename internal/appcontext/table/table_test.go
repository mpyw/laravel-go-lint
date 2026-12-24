package table

import (
	"bytes"
	"flag"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

var update = flag.Bool("update", false, "write table.go from the framework's source")

// TestTableIsTheFrameworks holds table.go to the framework's source. When an
// upgrade changes it, write it with
// go test ./internal/appcontext/table -args -update, and read the difference:
// the oracle needs a call of each new function. A name that left the table
// needs a look too, since the function may only have become harder to read.
func TestTableIsTheFrameworks(t *testing.T) {
	source, wrong := read(framework.All(t))
	for _, w := range wrong {
		t.Error(w)
	}
	for file, want := range map[string][]byte{"table.go": render(source.needs), "unbound.go": renderUnbound(source)} {
		if *update {
			if err := os.WriteFile(file, want, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(got, want) {
			continue
		}
		t.Errorf("%s isn't what the framework's source gives", file)
		for _, line := range changes(string(got), string(want)) {
			t.Error(line)
		}
	}
}

// changes are the lines that only one of two files has.
func changes(got, want string) (lines []string) {
	count := map[string]int{}
	for line := range strings.Lines(got) {
		count[strings.Join(strings.Fields(line), " ")]++
	}
	for line := range strings.Lines(want) {
		count[strings.Join(strings.Fields(line), " ")]--
	}
	for _, line := range slices.Sorted(maps.Keys(count)) {
		switch n := count[line]; {
		case n > 0:
			lines = append(lines, "only the table has "+line)
		case n < 0:
			lines = append(lines, "the table lacks "+line)
		}
	}

	return lines
}

// TestSourceReadsEachShape runs the reader over a small framework, so that each
// way that a function has to return first keeps it out of the table.
func TestSourceReadsEachShape(t *testing.T) {
	needs, wrong := derive(shapes(t))
	want := map[string]string{
		"go.laravel.com/shape.Always":              "shape.Always",
		"go.laravel.com/shape.AfterAnotherMistake": "shape.AfterAnotherMistake",
		"go.laravel.com/shape.AfterLoop":           "shape.AfterLoop",
		"go.laravel.com/shape.BothWays":            "shape.BothWays",
		"go.laravel.com/shape.Fresh":               "shape.Fresh",
		"go.laravel.com/shape.OwnValue":            "shape.OwnValue",
		"go.laravel.com/shape.Ranges":              "shape.Ranges",
		"go.laravel.com/shape.Second":              "shape.Second",
		"go.laravel.com/shape.Wrapped":             "shape.Wrapped",
		"(go.laravel.com/shape.Handle).Always":     "shape.Handle.Always",
	}
	for name, fn := range needs {
		if want[name] != fn {
			t.Errorf("%s is said to panic as %q, want %q", name, fn, want[name])
		}
	}
	for name := range want {
		if needs[name] == "" {
			t.Errorf("%s isn't said to panic", name)
		}
	}
	if len(wrong) != len(guarded) || !slices.IsSorted(wrong) {
		t.Errorf("a framework without the guarded functions gives the errors %q", wrong)
	}
}

// TestSourceReadsEachReceiver does so for the receivers without an application
// of their own: a method that may give one with an application, or change one,
// is in no table.
func TestSourceReadsEachReceiver(t *testing.T) {
	got, wrong := read(shapes(t))
	names := func(of map[string]*state) map[string]string {
		out := map[string]string{}
		for name, st := range of {
			out[name] = st.name
		}
		return out
	}
	check := func(what string, got, want map[string]string) {
		t.Helper()
		if !maps.Equal(got, want) {
			t.Errorf("%s are %v, want %v", what, got, want)
		}
	}
	check("the constructors", names(got.starts), map[string]string{
		"go.laravel.com/shape.Table":   "go.laravel.com/shape.Both",
		"go.laravel.com/shape.Both":    "go.laravel.com/shape.Both",
		"go.laravel.com/shape.Build":   "go.laravel.com/shape.Build",
		"go.laravel.com/shape.NewBag":  "go.laravel.com/shape.NewBag",
		"go.laravel.com/shape.NewLock": "go.laravel.com/shape.NewLock",
	})
	check("the constructors that need a string", names(got.named), map[string]string{"go.laravel.com/shape.Use": "go.laravel.com/shape.Use"})
	check("the functions that return one", got.returned, map[string]string{"go.laravel.com/shape.Once": "shape.Once"})
	needs := map[string]map[string]string{
		"go.laravel.com/shape.Both": {
			"(*go.laravel.com/shape.Query).Get":      "shape.Query.Get",
			"(*go.laravel.com/shape.Query).All":      "shape.Query.Get",
			"(*go.laravel.com/shape.Query).Through":  "shape.Query.Get",
			"(*go.laravel.com/shape.Query).ByMethod": "shape.Query.Get",
		},
		"go.laravel.com/shape.NewBag":  {"(*go.laravel.com/shape.Bag).Get": "shape.Bag.Get"},
		"go.laravel.com/shape.NewLock": {"(*go.laravel.com/shape.Lock).Take": "shape.Lock.Take"},
		"go.laravel.com/shape.Use":     {"(*go.laravel.com/shape.Store).Get": "shape.Use"},
		"go.laravel.com/shape.Build":   {},
		"(*go.laravel.com/shape.Store).Key of go.laravel.com/shape.Use": {
			"(*go.laravel.com/shape.Key).Drop": "shape.Use",
			"(*go.laravel.com/shape.Key).Read": "shape.Use",
		},
	}
	gives := map[string]map[string]string{
		"go.laravel.com/shape.Both":   {},
		"go.laravel.com/shape.NewBag": {"(*go.laravel.com/shape.Bag).Twice": "go.laravel.com/shape.NewBag"},
		"go.laravel.com/shape.Build": {
			"(*go.laravel.com/shape.Builder).Name":  "go.laravel.com/shape.Build",
			"(*go.laravel.com/shape.Builder).Query": "go.laravel.com/shape.Both",
		},
		"go.laravel.com/shape.Use": {"(*go.laravel.com/shape.Store).Key": "(*go.laravel.com/shape.Store).Key of go.laravel.com/shape.Use"},
	}
	for _, method := range []string{"Where", "If", "Named", "Copied"} {
		gives["go.laravel.com/shape.Both"]["(*go.laravel.com/shape.Query)."+method] = "go.laravel.com/shape.Both"
	}
	for _, st := range got.all {
		check("the needs of "+st.name, st.needs, needs[st.name])
		check("what gives another of "+st.name, names(st.next), gives[st.name])
	}
	if len(got.all) != len(needs) {
		t.Errorf("there are %d receivers, want %d", len(got.all), len(needs))
	}
	if len(wrong) != len(guarded)+len(stored)+len(unchanging) {
		t.Errorf("a framework without the listed functions, fields, and types gives the errors %q", wrong)
	}
}
