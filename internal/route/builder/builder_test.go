package builder

import (
	"bytes"
	"flag"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

var update = flag.Bool("update", false, "write table.go and others.golden from the framework's source")

// TestBuildersAreTheFrameworks holds table.go and others.golden to the framework's
// source. When an upgrade changes them, write them with
// go test ./internal/route/builder -args -update, and read the difference. A new line
// of others.golden is of a function that does more than return a copy, or that
// derive can't read. When it does nothing that a program can see, add the effect to
// harmless with the reason.
func TestBuildersAreTheFrameworks(t *testing.T) {
	pkgs := framework.All(t)
	prog, _ := ssautil.Packages(pkgs, 0)
	prog.Build()
	d := derive(prog, pkgs, harmless)
	for _, unused := range d.unused {
		t.Errorf("harmless has an effect that the framework doesn't have: %s", unused)
	}
	if !*update && !maps.EqualFunc(Builders, d.builders, func(a, b Builder) bool { return reflect.DeepEqual(a, b) }) {
		t.Error("Builders isn't what the framework's source gives")
	}
	for file, want := range map[string][]byte{"table.go": d.table(), "others.golden": d.rest()} {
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
			lines = append(lines, "only the file has "+line)
		case n < 0:
			lines = append(lines, "the file lacks "+line)
		}
	}

	return lines
}
