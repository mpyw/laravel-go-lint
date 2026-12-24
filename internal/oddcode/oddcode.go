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
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/oddcode/change"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/rewrite"
)

// batch is how many variants the analyzers get at once. All of the fixtures' would
// take 12 GB of memory.
const batch = 800

// Check fails for each panic of an analyzer on the packages, which were loaded with
// packages.LoadAllSyntax, as they are and with the changes, each at every place where
// the package compiles with it. A package gets every share-th change, and the next
// package the ones after those: 1 is for every change, and 0 for none.
//
// Check says nothing of the reports. With -artifacts, go test keeps the source of the
// variants that fail.
func Check(t *testing.T, analyzers []*analysis.Analyzer, pkgs []*packages.Package, share int) {
	t.Helper()
	known := rewrite.Importer{}
	packages.Visit(pkgs, func(p *packages.Package) bool {
		known[p.PkgPath] = p.Types

		return true
	}, nil)
	report(t, analyzers, pkgs, nil)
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
		if share == 1 && !made {
			t.Errorf("no package builds with this change: %s", c.Name)
		}
		if len(variants) >= batch || j == len(change.All)-1 {
			report(t, analyzers, nil, variants)
			variants = nil
		}
	}
	t.Logf("%d packages have %d variants", len(pkgs), count)
}

// report fails for each panic of an analyzer on the packages and the variants.
func report(t *testing.T, analyzers []*analysis.Analyzer, pkgs []*packages.Package, variants []*rewrite.Variant) {
	t.Helper()
	of := map[*types.Package]*rewrite.Variant{}
	for _, v := range variants {
		pkgs, of[v.Types] = append(pkgs, v.Package), v
	}
	panics, err := run(analyzers, pkgs)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range panics {
		if strings.Contains(p.words, reported) {
			continue
		}
		v := of[p.pkg]
		if v == nil {
			t.Errorf("%s panics on %s: %s", p.analyzer, p.pkg.Path(), p.words)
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
		t.Errorf("%s panics on %s with %s, as written in %s: %s", p.analyzer, p.pkg.Path(), v.Change, dir, p.words)
	}
}

// reported is where broadcastchannel takes the first argument of a method expression
// that is given the results of one call. #119 fixes it: take this out then.
const reported = "internal/event/pattern/pattern.go:39"

// panicked is what an analyzer did on a package.
type panicked struct {
	analyzer string
	pkg      *types.Package
	words    string // the value, and where it was raised
}

// run runs the analyzers, and gives each panic of one of them, or of one that
// they require. An analyzer that never returns, or that overflows the stack, ends
// the test itself.
func run(analyzers []*analysis.Analyzer, pkgs []*packages.Package) (all []panicked, err error) {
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
					all = append(all, panicked{a.Name, pass.Pkg, fmt.Sprintf("%v, at %s", value, raised(string(debug.Stack())))})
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
	_, err = checker.Analyze(analyzers, pkgs, nil)

	return all, err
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
