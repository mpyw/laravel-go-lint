// Package readme_test checks that every example in the README reports what
// the README says, and that the examples it lists as silent report nothing.
package readme_test

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/modelrelation"
	"github.com/mpyw/laravel-go-lint/modeltag"
)

// An example is a table row of the README: its code, and the report the
// README gives for it, or "" for a row of the silent table.
type example struct {
	code, report string
}

var (
	rowPattern    = regexp.MustCompile("(?s)<td>\\s*```go\\n(.*?)```\\s*</td>\\s*<td>(.*?)</td>")
	reportPattern = regexp.MustCompile(`^<code>(.*?)</code>`)
)

func examples(t *testing.T) []example {
	t.Helper()
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	reported, silent, ok := strings.Cut(string(readme), "## When it stays silent")
	if !ok {
		t.Fatal("the README has no silent table")
	}
	var es []example
	for _, m := range rowPattern.FindAllStringSubmatch(reported, -1) {
		r := reportPattern.FindStringSubmatch(strings.TrimSpace(m[2]))
		if r == nil {
			t.Fatalf("the README's row for %q gives no report", m[1])
		}
		es = append(es, example{m[1], html.UnescapeString(r[1])})
	}
	for _, m := range rowPattern.FindAllStringSubmatch(silent, -1) {
		es = append(es, example{m[1], ""})
	}

	return es
}

// The preamble declares what the examples use, as the README's models
// package and its surroundings do.
const preamble = `package %s

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	ctx       context.Context
	u         User
	c         Comment
	a         Address
	name      string
	comments  func(*model.Builder[Comment]) *model.Builder[Comment]
	users     *factory.Factory[User]
	posts     *factory.Factory[Post]
	userRoles *factory.Factory[UserRole]
	_         = db.Values{}
	_         = []any{ctx, u, c, a, name, comments, users, posts, userRoles}
)
`

// standalone holds the source around an example that the preamble can't
// hold: one that declares a method of Land needs its own Land, one that
// names Broken needs a model whose tags are wrong, and one of shops a
// model whose relationship reads a model with no ID.
var standalone = map[string]string{
	"func (Land)": `package %s

import "go.laravel.com/model"

type Land struct{ ID int64 }

func tableFromConfig() string { return "lands" }

var _ = model.Query[Land]().Where("lands.whatever", "=", 1)
`,
	"shops": preamble + `
type Nokey struct{ Name string }

type Shop struct {
	ID      int64
	OwnerID int64
	Owner   *Nokey ` + "`model:\"belongs_to\"`" + `
}

var shops *factory.Factory[Shop]
`,
	"Broken": preamble + `
type Broken struct {
	ID    int64
	Posts []Post ` + "`model:\"hasmany\"`" + `
}
`,
}

// write puts the example in a package of its own, and returns the lines
// the example spans.
func write(t *testing.T, dir string, i int, e example) (string, int, int) {
	t.Helper()
	pkg := fmt.Sprintf("example%d", i)
	src := preamble
	for key, s := range standalone {
		if strings.Contains(e.code, key) {
			src = s
		}
	}
	src = fmt.Sprintf(src, pkg) + "\n"
	// The README splits long tags across lines, as Go can't.
	code := strings.ReplaceAll(e.code, "` +\n\t\t`", "")
	start := strings.Count(src, "\n") + 1
	if strings.HasPrefix(code, "type ") || strings.HasPrefix(code, "func ") {
		src += code
	} else {
		src += "func _() {\n" + code + "}\n"
	}
	end := strings.Count(src, "\n")
	path := filepath.Join(dir, pkg, pkg+".go")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	return path, start, end
}

func TestREADMEExamplesReportWhatTheREADMESays(t *testing.T) {
	es := examples(t)
	if len(es) < 20 {
		t.Fatalf("found only %d examples in the README", len(es))
	}
	testdata, err := filepath.Abs("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(testdata, "readme")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	type span struct {
		path       string
		start, end int
	}
	spans := make([]span, len(es))
	for i, e := range es {
		path, start, end := write(t, dir, i, e)
		spans[i] = span{path, start, end}
	}
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: testdata, Tests: false}
	pkgs, err := packages.Load(cfg, "./"+filepath.Base(dir)+"/...")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("the README's examples don't build")
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{modelrelation.Analyzer, modelcolumn.Analyzer, modeltag.Analyzer}, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := make([][]string, len(es))
	for act := range graph.All() {
		if !act.IsRoot {
			continue
		}
		for _, d := range act.Diagnostics {
			pos := act.Package.Fset.Position(d.Pos)
			for i, s := range spans {
				if pos.Filename == s.path && pos.Line >= s.start && pos.Line <= s.end {
					got[i] = append(got[i], d.Message)
				}
			}
		}
	}
	for i, e := range es {
		var want []string
		if e.report != "" {
			want = []string{e.report}
		}
		slices.Sort(got[i])
		if !slices.Equal(got[i], want) {
			t.Errorf("the README's example\n%s\nreports %q, but the README says %q", e.code, got[i], want)
		}
	}
}

var (
	requirePattern = regexp.MustCompile(`(?m)^\s*(?:require\s+)?go\.laravel\.com (v\S+)`)
	// The README names the framework's version as `go.laravel.com` `v...`,
	// or as the framework's repository at `v...`.
	mentionPattern = regexp.MustCompile("(?:`go\\.laravel\\.com` `|framework's own repository at `)(v[^`]+)`")
)

func TestREADMENamesTheFrameworkVersionTheModulesRequire(t *testing.T) {
	var want string
	for _, path := range []string{"../../go.mod", "../../testdata/go.mod"} {
		mod, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := requirePattern.FindSubmatch(mod)
		if m == nil {
			t.Fatalf("%s doesn't require go.laravel.com", path)
		}
		if want == "" {
			want = string(m[1])
		} else if string(m[1]) != want {
			t.Errorf("%s requires go.laravel.com %s, but go.mod requires %s", path, m[1], want)
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	mentions := mentionPattern.FindAllSubmatch(readme, -1)
	if len(mentions) == 0 {
		t.Fatal("the README doesn't name the framework's version")
	}
	for _, m := range mentions {
		if string(m[1]) != want {
			t.Errorf("the README names go.laravel.com %s, but the modules require %s", m[1], want)
		}
	}
}

var (
	overviewPattern = regexp.MustCompile("(?s)## Overview.*?```go\n(.*?)```\\s*```console\n\\$ laravelgolint \\./\\.\\.\\.\n(.*?)```")
	outputPattern   = regexp.MustCompile(`^app/app\.go:(\d+:\d+): (.*)$`)
)

// TestREADMEOverviewIsTheOutput runs the analyzers on the Overview's
// program, which the README shows as app/app.go, and wants each line of
// the output it shows, at its line and column.
func TestREADMEOverviewIsTheOutput(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	m := overviewPattern.FindSubmatch(readme)
	if m == nil {
		t.Fatal("the README's Overview has no program and output")
	}
	var want []string
	for _, line := range strings.Split(strings.TrimSpace(string(m[2])), "\n") {
		o := outputPattern.FindStringSubmatch(line)
		if o == nil {
			t.Fatalf("the Overview's output has a line that isn't a report on app/app.go: %s", line)
		}
		want = append(want, o[1]+": "+o[2])
	}
	testdata, err := filepath.Abs("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(testdata, "overview")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	if err := os.MkdirAll(filepath.Join(dir, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app", "app.go"), m[1], 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: testdata}, "./"+filepath.Base(dir)+"/app")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("the Overview's program doesn't build")
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{modelrelation.Analyzer, modelcolumn.Analyzer, modeltag.Analyzer}, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for act := range graph.All() {
		if !act.IsRoot {
			continue
		}
		for _, d := range act.Diagnostics {
			pos := act.Package.Fset.Position(d.Pos)
			got = append(got, fmt.Sprintf("%d:%d: %s", pos.Line, pos.Column, d.Message))
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the analyzers report\n%s\non the Overview's program, but the README shows\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
