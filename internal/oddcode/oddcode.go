// Package oddcode rewrites the packages of a program into code that says the
// same, or nearly the same, in forms that hardly anyone writes: a call given
// the results of another, a method expression, a naked return, an empty body.
//
// The tests give the variants to the analyzers, which must not panic on any.
// An analyzer that takes an argument, or the first statement of a body, for
// granted panics on code that compiles, and with it go every other report.
//
// The tests alone use it, so it ships nothing.
package oddcode

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/oddcode/change"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/once"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/rewrite"
)

// batch is how many packages or variants the analyzers get at once. All variants of the
// fixtures would take 12 GB of memory, and all examples of the docs 10.
const batch = 200

// Check fails for each panic of an analyzer on the packages, which were loaded with
// packages.LoadAllSyntax, as they are and with the changes, each at every place where
// the package compiles with it. A package gets every share-th change, and the next
// package the ones after those: 1 is for every change, and 0 for none. They have to
// make at least so many variants, so that none is lost unseen. With 0, for a part of
// the packages, a change may also be made nowhere.
//
// Check says nothing of the reports. With -artifacts, go test keeps the source of the
// variants that fail.
func Check(t *testing.T, analyzers []*analysis.Analyzer, pkgs []*packages.Package, share, least int) {
	t.Helper()
	if !once.Runs {
		t.Skip("coverage.sh runs the tests of odd code, without -race and the tag leanmodel")
	}
	known := rewrite.Importer{}
	packages.Visit(pkgs, func(p *packages.Package) bool {
		known[p.PkgPath] = p.Types

		return true
	}, nil)
	for some := range slices.Chunk(pkgs, batch) {
		report(t, analyzers, some, nil)
	}
	if share == 0 {
		return
	}
	rewrites := make([]*rewrite.Rewrite, len(pkgs))
	for i, pkg := range pkgs {
		var err error
		if rewrites[i], err = rewrite.New(pkg, known); err != nil {
			t.Fatal(err)
		}
	}
	var variants []*rewrite.Variant
	count := 0
	for j, c := range change.All {
		made := false
		for i, r := range rewrites {
			if (i+j)%share != 0 {
				continue
			}
			r.Restart()
			c.Make(r)
			if v := r.Check(c.Name); v != nil {
				made, count = true, count+1
				variants = append(variants, v)
			}
		}
		// A change that is made nowhere finds nothing.
		if share == 1 && least > 0 && !made {
			t.Errorf("no package builds with this change: %s", c.Name)
		}
		if len(variants) >= batch || j == len(change.All)-1 {
			if !report(t, analyzers, nil, variants) {
				// One batch shows the panic, and the others take minutes.
				t.FailNow()
			}
			variants = nil
		}
	}
	t.Logf("%d packages have %d variants", len(pkgs), count)
	if count < least {
		t.Errorf("%d packages have %d variants, fewer than %d: a change builds in fewer places than it did", len(pkgs), count, least)
	}
}

// report fails for each panic of an analyzer on the packages and the variants, and
// says whether there is none.
func report(t *testing.T, analyzers []*analysis.Analyzer, pkgs []*packages.Package, variants []*rewrite.Variant) bool {
	t.Helper()
	of := map[*types.Package]*rewrite.Variant{}
	for _, v := range variants {
		pkgs, of[v.Types] = append(pkgs, v.Package), v
	}
	_, panics, err := Analyze(analyzers, pkgs)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range panics {
		v := of[p.Pkg]
		if v == nil {
			t.Errorf("%s panics on %s: %s", p.Analyzer, p.Pkg.Path(), p.Words)
			continue
		}
		dir := filepath.Join(t.ArtifactDir(), v.Change, strconv.Itoa(i))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range v.Files {
			if err := os.WriteFile(filepath.Join(dir, filepath.Base(name)), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Errorf("%s panics on %s with %s, as written in %s: %s", p.Analyzer, p.Pkg.Path(), v.Change, dir, p.Words)
	}

	return len(panics) == 0
}

// Panic is what an analyzer did on a package.
type Panic struct {
	Analyzer string
	Pkg      *types.Package
	Words    string // the value, and where it was raised
}

// Analyze runs the analyzers on the packages, and gives their graph, with each
// panic of one of them, or of one that they require. It fails when one doesn't
// run. An analyzer that never returns, or that overflows the stack, ends the
// test itself.
func Analyze(analyzers []*analysis.Analyzer, pkgs []*packages.Package) (graph *checker.Graph, all []Panic, err error) {
	var mu sync.Mutex
	runs := map[*analysis.Analyzer]func(*analysis.Pass) (any, error){}
	defer func() {
		for a, run := range runs {
			a.Run = run
		}
	}()
	var watch func(*analysis.Analyzer)
	watch = func(a *analysis.Analyzer) {
		if runs[a] != nil {
			return
		}
		// The results are kept by analyzer, so each stays the one it is.
		run := a.Run
		runs[a] = run
		a.Run = func(pass *analysis.Pass) (result any, err error) {
			defer func() {
				if value := recover(); value != nil {
					mu.Lock()
					defer mu.Unlock()
					all = append(all, Panic{a.Name, pass.Pkg, fmt.Sprintf("%v, at %s", value, raised(string(debug.Stack())))})
					err = fmt.Errorf("panic: %v", value)
				}
			}()

			return run(pass)
		}
		for _, required := range a.Requires {
			watch(required)
		}
	}
	for _, a := range analyzers {
		watch(a)
	}
	graph, err = checker.Analyze(analyzers, pkgs, nil)
	if err != nil {
		return nil, nil, err
	}
	// A panic is an error too, and one of each analyzer that requires this one.
	for act := range graph.All() {
		if act.Err != nil && len(all) == 0 {
			return nil, nil, fmt.Errorf("%s: %w", act, act.Err)
		}
	}

	return graph, all, nil
}

// raised gives the lines of a stack from where the panic was raised on, without
// those of the runtime.
func raised(stack string) string {
	_, stack, _ = strings.Cut(stack, "\npanic(")
	var places []string
	for _, line := range strings.Split(stack, "\n") {
		if at, ok := strings.CutPrefix(line, "\t"); ok && !strings.Contains(at, "/runtime/") && len(places) < 5 {
			at, _, _ = strings.Cut(at, " +")
			places = append(places, at)
		}
	}

	return strings.Join(places, ", ")
}
