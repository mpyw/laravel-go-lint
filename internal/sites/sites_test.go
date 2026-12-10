// Package sites holds every panic and fixed error of the framework
// packages the analyzers check to a row of proof/SITES.md. It parses the
// framework's source through internal/framework, and runs none of it.
package sites

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/analyzers"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// A site is a place in the framework that writes the words of a panic, or
// of an error a checked boundary returns.
type site struct {
	at     string // package/file.go:line, such as model/relation.go:323
	kind   string // panic or error
	format string // the message, with %v for each part that isn't a literal
}

// recorders lists, per package, the calls that record a problem that a
// checked boundary returns later, besides fmt.Errorf and errors.New: the
// scheduler's Task.fail keeps the first, which Task.check returns.
var recorders = map[string]string{"schedule": "fail"}

// assigned lists, per package, a variable of one function that holds the
// problem the function returns: Task.check writes its own problems to
// problem.
var assigned = map[string][2]string{"schedule": {"Task.check", "problem"}}

// enumerate lists the sites of a package: every call of panic,
// fmt.Errorf, and errors.New, every call of the package's recorder, and
// every string literal or fmt.Sprintf assigned to its problem variable.
func enumerate(pkg *packages.Package) []site {
	name := strings.TrimPrefix(pkg.PkgPath, "go.laravel.com/")
	var out []site
	add := func(n ast.Node, kind string, msg ast.Expr) {
		pos := pkg.Fset.Position(n.Pos())
		out = append(out, site{fmt.Sprintf("%s/%s:%d", name, filepath.Base(pos.Filename), pos.Line), kind, format(msg)})
	}
	for _, f := range pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if a, ok := assigned[name]; ok && funcName(n) == a[0] {
					ast.Inspect(n, func(m ast.Node) bool {
						as, ok := m.(*ast.AssignStmt)
						if ok && len(as.Lhs) == 1 && types.ExprString(as.Lhs[0]) == a[1] && message(as.Rhs[0]) {
							add(as, "error", as.Rhs[0])
						}

						return true
					})
				}
			case *ast.CallExpr:
				switch fun := types.ExprString(n.Fun); {
				case fun == "panic":
					add(n, "panic", n.Args[0])
				case fun == "fmt.Errorf" || fun == "errors.New":
					add(n, "error", n)
				case recorders[name] != "" && strings.HasSuffix(fun, "."+recorders[name]):
					add(n, "error", n.Args[0])
				}
			}

			return true
		})
	}

	return out
}

func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}

	return strings.TrimPrefix(types.ExprString(fd.Recv.List[0].Type), "*") + "." + fd.Name.Name
}

// message reports whether e writes words of its own: a string literal or
// an fmt.Sprintf.
func message(e ast.Expr) bool {
	if lit, ok := e.(*ast.BasicLit); ok {
		return lit.Kind == token.STRING
	}
	call, ok := e.(*ast.CallExpr)

	return ok && types.ExprString(call.Fun) == "fmt.Sprintf"
}

// format gives the words e writes: a literal, the format of an
// fmt.Sprintf, fmt.Errorf, or errors.New, or the parts of a +, with %v
// for any other part.
func format(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.BasicLit:
		if s, err := strconv.Unquote(e.Value); err == nil {
			return s
		}
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return format(e.X) + format(e.Y)
		}
	case *ast.CallExpr:
		switch types.ExprString(e.Fun) {
		case "fmt.Sprintf", "fmt.Errorf", "errors.New":
			return format(e.Args[0])
		}
	}

	return "%v"
}

// A row is one line of the table in proof/SITES.md.
type row struct {
	line        int
	site        site
	disposition string
	detail      string
}

var dispositions = []string{"Reported", "Missed", "Out of scope", "Internal"}

// cells splits a Markdown table line, keeping a \| inside a cell.
func cells(line string) []string {
	parts := strings.Split(strings.ReplaceAll(strings.Trim(strings.TrimSpace(line), "|"), `\|`, "\x00"), "|")
	for i, p := range parts {
		parts[i] = strings.ReplaceAll(strings.TrimSpace(p), "\x00", "|")
	}

	return parts
}

// tables gives each table of a Markdown file as the heading above it and
// its body lines, numbered from 1, without the header and the rule.
func tables(text string) map[string][][]string {
	out := map[string][][]string{}
	heading, n := "", 0
	for i, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, "## "):
			heading, n = line[3:], 0
		case strings.HasPrefix(line, "|"):
			n++
			if n > 2 {
				out[heading] = append(out[heading], append([]string{strconv.Itoa(i + 1)}, cells(line)...))
			}
		default:
			n = 0
		}
	}

	return out
}

// readRows reads the table of proof/SITES.md under the heading Sites:
// site, kind, format as a quoted Go string in a code span, disposition,
// and detail.
func readRows(text string) ([]row, []string) {
	var rows []row
	var errs []string
	for _, c := range tables(text)["Sites"] {
		line, _ := strconv.Atoi(c[0])
		if len(c) != 6 {
			errs = append(errs, fmt.Sprintf("SITES.md:%d has %d cells, not 5", line, len(c)-1))
			continue
		}
		f, err := strconv.Unquote(strings.TrimSpace(strings.Trim(c[3], "`")))
		if err != nil {
			errs = append(errs, fmt.Sprintf("SITES.md:%d: the format %s isn't a quoted Go string in a code span", line, c[3]))
			continue
		}
		rows = append(rows, row{line, site{strings.Trim(c[1], "`"), c[2], f}, c[4], c[5]})
	}

	return rows, errs
}

// invariants reads the ids of proof/INVARIANTS.md: each invariant row,
// in a table whose header has a status column, and each item of "Missed
// reports still open".
func invariants(text string) (rows, missed map[string]bool) {
	rows, missed = map[string]bool{}, map[string]bool{}
	id := regexp.MustCompile(`^[A-Z]+[0-9]+[a-z]?$`)
	header := regexp.MustCompile(`(?m)^\| id \| [^\n]*\| status \|`)
	for _, block := range strings.Split(text, "\n## ") {
		heading, _, _ := strings.Cut(block, "\n")
		for _, c := range tables("## " + block)[heading] {
			switch {
			case heading == "Missed reports still open":
				missed[c[1]] = true
			case header.MatchString(block) && id.MatchString(c[1]):
				rows[c[1]] = true
			}
		}
	}

	return rows, missed
}

// fixtures maps each fixture package of testdata to the analyzer whose
// analysistest runs it, by the package's last path element, as the
// analyzers' tests name them.
var fixtures = map[string]string{
	"column":   "modelcolumn",
	"relation": "modelrelation",
	"tag":      "modeltag",
	"models":   "modeltag",
	"cron":     "schedule",
}

var wantRE = regexp.MustCompile("// want (`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\")")

// readWants gives each analyzer's wants in testdata, as literal text: a
// want is a regexp of the framework's message, and its escapes are
// dropped.
func readWants(root string) (map[string][]string, error) {
	out := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.Contains(path, string(filepath.Separator)+"oracle"+string(filepath.Separator)) {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range wantRE.FindAllStringSubmatch(string(src), -1) {
			analyzer, ok := fixtures[filepath.Base(filepath.Dir(path))]
			if !ok {
				return fmt.Errorf("%s holds a want, but its package isn't in fixtures", path)
			}
			want := m[1][1 : len(m[1])-1]
			if m[1][0] == '"' {
				want, _ = strconv.Unquote(m[1])
			}
			out[analyzer] = append(out[analyzer], regexp.MustCompile(`\\(.)`).ReplaceAllString(want, "$1"))
		}

		return nil
	})

	return out, err
}

var verbRE = regexp.MustCompile(`%(\[[0-9]+\])?[-+# 0]*[0-9]*(\.[0-9]+)?[a-zA-Z]`)

// instance gives a regexp that matches the words of format with any
// values, without the package's prefix, which the reports leave out.
func instance(format string) *regexp.Regexp {
	for _, prefix := range []string{"model: ", "factory: ", "schedule: "} {
		format = strings.TrimPrefix(format, prefix)
	}
	var b strings.Builder
	for i, part := range verbRE.Split(format, -1) {
		if i > 0 {
			b.WriteString(".*")
		}
		b.WriteString(regexp.QuoteMeta(strings.ReplaceAll(part, "%%", "%")))
	}

	return regexp.MustCompile(b.String())
}

// compare gives every way the rows fail to account for the sites.
func compare(sites []site, rows []row, ids, missed map[string]bool, wants map[string][]string) []string {
	var errs []string
	have := map[site]bool{}
	for _, r := range rows {
		have[r.site] = true
	}
	found := map[site]bool{}
	for _, s := range sites {
		found[s] = true
		if !have[s] {
			code := "`" + strings.ReplaceAll(strconv.Quote(s.format), "|", `\|`) + "`"
			if strings.Count(code, "`") > 2 {
				code = "`" + code + "`"
			}
			errs = append(errs, fmt.Sprintf("the site %s has no row in SITES.md: | `%s` | %s | %s | | |", s.at, s.at, s.kind, code))
		}
	}
	seen := map[string]int{}
	for _, r := range rows {
		where := fmt.Sprintf("SITES.md:%d (%s)", r.line, r.site.at)
		if !found[r.site] {
			errs = append(errs, where+" names no site of the framework: its line, kind, or format has moved")
		}
		if l, ok := seen[r.site.at]; ok {
			errs = append(errs, fmt.Sprintf("%s repeats the site of line %d", where, l))
		}
		seen[r.site.at] = r.line
		if r.detail == "" {
			errs = append(errs, where+" has no detail")
		}
		switch r.disposition {
		case "Reported":
			errs = append(errs, reported(where, r, ids, wants)...)
		case "Missed":
			if !missed[r.detail] && !regexp.MustCompile(`^#[0-9]+$`).MatchString(r.detail) {
				errs = append(errs, fmt.Sprintf("%s is Missed, but %q is neither an item of Missed reports still open nor an issue", where, r.detail))
			}
		case "Out of scope", "Internal":
		default:
			errs = append(errs, fmt.Sprintf("%s has the disposition %q, not one of %s", where, r.disposition, strings.Join(dispositions, ", ")))
		}
	}

	return errs
}

// reported checks a Reported row's detail, "analyzer: id, id": the
// analyzer exists, each id is a row of INVARIANTS.md, and one of the
// analyzer's wants is the site's words.
func reported(where string, r row, ids map[string]bool, wants map[string][]string) []string {
	var errs []string
	analyzer, list, ok := strings.Cut(r.detail, ": ")
	if !ok || !slices.ContainsFunc(analyzers.All, func(a *analysis.Analyzer) bool { return a.Name == analyzer }) {
		return []string{fmt.Sprintf("%s is Reported, but its detail %q doesn't start with an analyzer's name and a colon", where, r.detail)}
	}
	for _, id := range strings.Split(list, ", ") {
		if !ids[id] {
			errs = append(errs, fmt.Sprintf("%s is Reported under %s, which isn't a row of INVARIANTS.md", where, id))
		}
	}
	re := instance(r.site.format)
	if !slices.ContainsFunc(wants[analyzer], re.MatchString) {
		errs = append(errs, fmt.Sprintf("%s is Reported by %s, but no want of %s's fixtures is its words", where, analyzer, analyzer))
	}

	return errs
}

// counts checks the Counts table of SITES.md: per package, the rows of
// each disposition and in total, and a last line of the totals.
func counts(text string, rows []row) []string {
	want := map[[2]string]int{}
	for _, r := range rows {
		pkg, _, _ := strings.Cut(r.site.at, "/")
		for _, p := range []string{"`" + pkg + "`", "total"} {
			want[[2]string{p, r.disposition}]++
			want[[2]string{p, "total"}]++
		}
	}
	var errs []string
	table := tables(text)["Counts"]
	if len(table) == 0 {
		return []string{"SITES.md has no Counts table"}
	}
	for _, c := range table {
		for i, col := range append(slices.Clone(dispositions), "total") {
			if got := strings.Join(c[2+i:3+i], ""); got != strconv.Itoa(want[[2]string{c[1], col}]) {
				errs = append(errs, fmt.Sprintf("SITES.md:%s says %s %s rows of %s, but there are %d", c[0], got, col, c[1], want[[2]string{c[1], col}]))
			}
		}
	}

	return errs
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// TestEverySiteHasARow holds proof/SITES.md to the framework: one row for
// each site of model, factory, and schedule, and no row for a site that
// isn't there.
func TestEverySiteHasARow(t *testing.T) {
	var sites []site
	for _, pkg := range []*packages.Package{framework.Model(t), framework.Factory(t), framework.Schedule(t)} {
		sites = append(sites, enumerate(pkg)...)
	}
	text := read(t, "../../proof/SITES.md")
	rows, errs := readRows(text)
	ids, missed := invariants(read(t, "../../proof/INVARIANTS.md"))
	wants, err := readWants("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	errs = append(errs, compare(sites, rows, ids, missed, wants)...)
	for _, e := range append(errs, counts(text, rows)...) {
		t.Error(e)
	}
}

// gaps gives the errors of compare and counts on a table with one gap of
// each kind, without the framework.
func gaps() []string {
	text := "## Counts\n\n| package | Reported | Missed | Out of scope | Internal | total |\n| --- | --- | --- | --- | --- | --- |\n" +
		"| `model` | 4 | 1 | 1 | 1 | 7 |\n| total | 3 | 1 | 1 | 1 | 6 |\n\n## Sites\n\n| site | kind | format | disposition | detail |\n| --- | --- | --- | --- | --- |\n" +
		"| `model/a.go:1` | panic | `\"model: %s has no column %q\"` | Reported | modelcolumn: E16 |\n" +
		"| `model/b.go:2` | panic | `\"model: gone\"` | Internal | inner |\n" +
		"| `model/c.go:3` | panic | `\"model: q\"` | Reported | modelcolumn: E99 |\n" +
		"| `model/c.go:3` | panic | `\"model: q\"` | Missed | MR99 |\n" +
		"| `model/d.go:4` | panic | `\"model: d\"` | Reported | nothing |\n" +
		"| `model/e.go:5` | error | `\"model: e\"` | Out of scope | |\n" +
		"| `model/f.go:6` | panic | `\"model: f\"` | Kept | why |\n" +
		"| `model/g.go:7` | panic | `bare` | Internal | why |\n" +
		"| `model/h.go:8` | panic |\n"
	rows, errs := readRows(text)
	sites := []site{{"model/a.go:1", "panic", "model: %s has no column %q"}, {"model/c.go:3", "panic", "model: q"}, {"model/d.go:4", "panic", "model: d"}, {"model/e.go:5", "error", "model: e"}, {"model/f.go:6", "panic", "model: f"}, {"model/z.go:9", "panic", "model: z"}}
	ids, missed := invariants("## A. Columns\n\n| id | statement | status | evidence |\n| --- | --- | --- | --- |\n| E16 | x | Oracle | y |\n\n## Missed reports still open\n\n| id | missed report |\n| --- | --- |\n| MR1 | x |\n")
	wants := map[string][]string{"modelcolumn": {`User has no column "idd": its columns are id`}}
	errs = append(errs, compare(sites, rows, ids, missed, wants)...)

	return append(errs, counts(text, rows)...)
}

func TestCompareFindsEachGap(t *testing.T) {
	want := []string{
		"SITES.md:19: the format `bare` isn't a quoted Go string in a code span",
		"SITES.md:20 has 2 cells, not 5",
		"the site model/z.go:9 has no row in SITES.md: | `model/z.go:9` | panic | `\"model: z\"` | | |",
		"SITES.md:13 (model/b.go:2) names no site of the framework: its line, kind, or format has moved",
		"SITES.md:14 (model/c.go:3) is Reported under E99, which isn't a row of INVARIANTS.md",
		"SITES.md:14 (model/c.go:3) is Reported by modelcolumn, but no want of modelcolumn's fixtures is its words",
		"SITES.md:15 (model/c.go:3) repeats the site of line 14",
		"SITES.md:15 (model/c.go:3) is Missed, but \"MR99\" is neither an item of Missed reports still open nor an issue",
		"SITES.md:16 (model/d.go:4) is Reported, but its detail \"nothing\" doesn't start with an analyzer's name and a colon",
		"SITES.md:17 (model/e.go:5) has no detail",
		"SITES.md:18 (model/f.go:6) has the disposition \"Kept\", not one of Reported, Missed, Out of scope, Internal",
		"SITES.md:5 says 4 Reported rows of `model`, but there are 3",
		"SITES.md:6 says 6 total rows of total, but there are 7",
	}
	got := gaps()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the errors are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
