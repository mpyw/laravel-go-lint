package table

import (
	"bytes"
	"flag"
	"os"
	"slices"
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
	needs, wrong := derive(framework.All(t))
	for _, w := range wrong {
		t.Error(w)
	}
	want := render(needs)
	if *update {
		if err := os.WriteFile("table.go", want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile("table.go")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got, want) {
		return
	}
	t.Error("table.go isn't what the framework's source gives")
	for name, fn := range needs {
		if Needs[name] != fn {
			t.Errorf("%s panics as %q, but table.go has %q", name, fn, Needs[name])
		}
	}
	for name := range Needs {
		if needs[name] == "" {
			t.Errorf("%s is in table.go, but the source doesn't show that it panics", name)
		}
	}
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
