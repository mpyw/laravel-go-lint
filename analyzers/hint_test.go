package analyzers_test

import (
	"errors"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/analyzers"
)

// TestNoWantLeavesOutAHint runs every analyzer on every fixture. analysistest takes a
// want that matches a part of a report, and the oracle knows only the framework's words,
// so without this test, a want without the hint of its report would pass both.
func TestNoWantLeavesOutAHint(t *testing.T) {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: "../testdata"}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	// The oracle has only test files.
	pkgs = slices.DeleteFunc(pkgs, func(p *packages.Package) bool { return len(p.GoFiles) == 0 })
	// The race detector has to see the analyzers run at once. But checker starts a
	// goroutine for each analyzer on each package, for which the detector takes 14 GB, and
	// a runner of CI has 16. So each half of the fixtures gets one goroutine.
	var graphs [2]*checker.Graph
	var errs [2]error
	var halves sync.WaitGroup
	for i := range graphs {
		half := pkgs[i*len(pkgs)/2 : (i+1)*len(pkgs)/2]
		halves.Go(func() {
			graphs[i], errs[i] = checker.Analyze(analyzers.All, half, &checker.Options{Sequential: true})
		})
	}
	halves.Wait()
	if err := errors.Join(errs[:]...); err != nil {
		t.Fatal(err)
	}
	var actions []*checker.Action
	for _, graph := range graphs {
		actions = slices.AppendSeq(actions, graph.All())
	}
	hints := 0
	for _, action := range actions {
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
	if hints < 100 {
		t.Errorf("only %d reports have a hint", hints)
	}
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
