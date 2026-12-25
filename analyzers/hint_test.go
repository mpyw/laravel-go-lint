package analyzers_test

import (
	"go/ast"
	"go/types"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/analyzers"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/once"
)

// TestNoWantLeavesOutAHint runs every analyzer on every fixture. analysistest takes a
// want that matches a part of a report, and the oracle knows only the framework's words,
// so without this test, a want without the hint of its report would pass both.
func TestNoWantLeavesOutAHint(t *testing.T) {
	pkgs := loadHintPackages(t)
	// The oracle has only test files.
	pkgs = slices.DeleteFunc(pkgs, func(p *packages.Package) bool { return len(p.GoFiles) == 0 })
	if !once.Runs {
		// checker starts a goroutine for each analyzer on each package, which the race
		// detector is here to see. For the packages that only the fixtures import, whose
		// facts it takes too, the detector needs 14 GB, and a runner of CI has 16.
		// coverage.sh runs this with them, without the detector.
		for _, p := range pkgs {
			maps.DeleteFunc(p.Imports, func(path string, _ *packages.Package) bool {
				return !strings.HasPrefix(path, "example.com/app/")
			})
		}
	}
	hints := 0
	for _, group := range hintRuns(pkgs) {
		hints += checkHints(t, group)
	}
	if hints < 100 {
		t.Errorf("only %d reports have a hint", hints)
	}
}

// loadHintPackages loads the fixtures as packages.Load does for packages.LoadAllSyntax, but
// type-checks one package after the other. packages.Load checks several at once, for which
// go/types of Go 1.27 has a data race, and the race detector fails the test: two packages
// expand the type of a value, such as the ai.Pending[string] of ai.Prompt, when the package
// that has the value never does. That one is the framework's here, so the fix isn't a line
// in a fixture, as in testdata/app/writing/flags.
func loadHintPackages(t *testing.T) []*packages.Package {
	t.Helper()
	// Without the module, the analyzers take the fixtures for another's, which has fewer reports.
	mode := packages.LoadAllSyntax&^(packages.NeedTypes|packages.NeedTypesInfo) | packages.NeedModule
	pkgs, err := packages.Load(&packages.Config{Mode: mode, Dir: "../testdata"}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	// Visit gives a package after all that it imports.
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if len(p.Errors) > 0 {
			t.Fatal(p.Errors)
		}
		// Without -race, the analyzers read unsafe for facts too.
		p.TypesInfo = &types.Info{
			Types:        map[ast.Expr]types.TypeAndValue{},
			Defs:         map[*ast.Ident]types.Object{},
			Uses:         map[*ast.Ident]types.Object{},
			Implicits:    map[ast.Node]types.Object{},
			Instances:    map[*ast.Ident]types.Instance{},
			Scopes:       map[ast.Node]*types.Scope{},
			Selections:   map[*ast.SelectorExpr]*types.Selection{},
			FileVersions: map[*ast.File]string{},
		}
		if p.PkgPath == "unsafe" {
			p.Types = types.Unsafe

			return
		}
		config := types.Config{Importer: hintImporter(p.Imports), Sizes: p.TypesSizes, FakeImportC: true}
		if p.Module != nil && p.Module.GoVersion != "" {
			config.GoVersion = "go" + p.Module.GoVersion
		}
		if p.Types, err = config.Check(p.PkgPath, p.Fset, p.Syntax, p.TypesInfo); err != nil {
			t.Fatal(err)
		}
	})

	return pkgs
}

// A hintImporter gives the packages that one imports, by the paths in its files.
type hintImporter map[string]*packages.Package

func (i hintImporter) Import(path string) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}

	return i[path].Types, nil
}

// hintRuns gives the packages of each call of checker.Analyze. With the race detector, each
// folder of fixtures has its own: in one call for all, the detector misses a write to a
// result that two analyzers share, since the goroutines of the other packages run between
// the two. Without it, one call is for all, since each call reads the framework's
// packages again.
func hintRuns(pkgs []*packages.Package) [][]*packages.Package {
	if once.Runs {
		return [][]*packages.Package{pkgs}
	}
	folders := map[string][]*packages.Package{}
	for _, p := range pkgs {
		// The folder of a fixture is testdata/<area>/<name>.
		parts := strings.Split(strings.TrimPrefix(p.PkgPath, "example.com/app/"), "/")
		folder := strings.Join(parts[:min(2, len(parts))], "/")
		folders[folder] = append(folders[folder], p)
	}

	return slices.Collect(maps.Values(folders))
}

// checkHints runs every analyzer on pkgs, and gives the number of reports with a hint.
func checkHints(t *testing.T, pkgs []*packages.Package) (hints int) {
	t.Helper()
	graph, err := checker.Analyze(analyzers.All, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}
	for action := range graph.All() {
		if !action.IsRoot {
			continue
		}
		for _, d := range action.Diagnostics {
			at := action.Package.Fset.Position(d.Pos)
			whole, left := false, ""
			for _, want := range hintWants(t, at.Filename, at.Line) {
				whole = whole || regexp.MustCompile(`^(?:`+want+`)$`).MatchString(d.Message)
				if found := regexp.MustCompile(want).FindStringIndex(d.Message); found != nil {
					if rest := d.Message[found[1]:]; strings.HasPrefix(rest, " (") && strings.HasSuffix(rest, ")") {
						left = rest
					}
				}
				if whole && strings.Contains(want, "(?<hint>") {
					hints++
				}
			}
			if !whole && left != "" {
				t.Errorf("%s: the want of %s leaves out the hint%s", at, action.Analyzer.Name, left)
			}
		}
	}

	return hints
}

var hintComment = regexp.MustCompile(`// want (.*)$`)

// hintWants returns the patterns of the want on a line of file.
func hintWants(t *testing.T, file string, line int) (patterns []string) {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	comment := hintComment.FindStringSubmatch(strings.Split(string(src), "\n")[line-1])
	if comment == nil {
		return nil
	}
	for rest := comment[1]; ; {
		quoted, err := strconv.QuotedPrefix(strings.TrimSpace(rest))
		if err != nil {
			return patterns
		}
		pattern, _ := strconv.Unquote(quoted)
		patterns = append(patterns, pattern)
		rest = strings.TrimSpace(rest)[len(quoted):]
	}
}
