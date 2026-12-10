// Package sites holds every panic and fixed error of the framework
// packages the analyzers check to a row of proof/SITES.md. It parses the
// framework's source through internal/framework, and runs none of it.
package sites

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"path"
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

// enumerate lists the sites of a package: every call of panic,
// fmt.Errorf, and errors.New, every call of a recorder, and every string
// literal or fmt.Sprintf assigned to a holder. A recorder is a function
// that writes fmt.Sprintf of its own format parameter to a field, as the
// scheduler's Task.fail keeps the first problem in Task.invalid. A holder
// is a variable that a function starts from such a field, as Task.check's
// problem, which it returns. enumerate also gives an error for any other
// write to such a field, whose words the list would miss. It matches
// functions, fields, and variables by name, so a name that two of them
// share adds a site, and never drops one.
func enumerate(pkg *packages.Package) ([]site, []string) {
	name := strings.TrimPrefix(pkg.PkgPath, "go.laravel.com/")
	var out []site
	var errs []string
	add := func(n ast.Node, kind string, msg ast.Expr) {
		out = append(out, site{position(pkg, n, name), kind, format(msg)})
	}
	recorders, fields := recordersOf(pkg.Syntax)
	for _, f := range pkg.Syntax {
		var fun string        // the function that declares n
		holders := []string{} // the holders of fun
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				fun, holders = n.Name.Name, nil
			case *ast.GenDecl:
				fun, holders = "", nil
			case *ast.AssignStmt:
				if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
					break
				}
				if sel, ok := n.Rhs[0].(*ast.SelectorExpr); ok && n.Tok == token.DEFINE && fields[sel.Sel.Name] {
					holders = append(holders, types.ExprString(n.Lhs[0]))
				}
				if slices.Contains(holders, types.ExprString(n.Lhs[0])) && message(n.Rhs[0]) {
					add(n, "error", n.Rhs[0])
				}
				if sel, ok := n.Lhs[0].(*ast.SelectorExpr); ok && fields[sel.Sel.Name] && !recorders[fun] {
					errs = append(errs, fmt.Sprintf("%s writes %s outside a recorder, so SITES.md would miss the words it writes", position(pkg, n, name), sel.Sel.Name))
				}
			case *ast.CallExpr:
				switch callee := types.ExprString(n.Fun); {
				case callee == "panic":
					add(n, "panic", n.Args[0])
				case callee == "fmt.Errorf" || callee == "errors.New":
					add(n, "error", n)
				case recorders[callee[strings.LastIndex(callee, ".")+1:]]:
					add(n, "error", n.Args[0])
				}
			}

			return true
		})
	}

	return out, errs
}

func position(pkg *packages.Package, n ast.Node, name string) string {
	pos := pkg.Fset.Position(n.Pos())

	return fmt.Sprintf("%s/%s:%d", name, filepath.Base(pos.Filename), pos.Line)
}

// recordersOf gives the names of the recorders of a package and of the
// fields they write.
func recordersOf(files []*ast.File) (recorders, fields map[string]bool) {
	recorders, fields = map[string]bool{}, map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			var params []string
			for _, field := range fd.Type.Params.List {
				for _, id := range field.Names {
					params = append(params, id.Name)
				}
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				as, ok := n.(*ast.AssignStmt)
				if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
					return true
				}
				sel, isSel := as.Lhs[0].(*ast.SelectorExpr)
				call, isCall := as.Rhs[0].(*ast.CallExpr)
				if isSel && isCall && types.ExprString(call.Fun) == "fmt.Sprintf" && slices.Contains(params, types.ExprString(call.Args[0])) {
					recorders[fd.Name.Name] = true
					fields[sel.Sel.Name] = true
				}

				return true
			})
		}
	}

	return recorders, fields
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

var prefixRE = regexp.MustCompile(`^[a-z]+: `)

// instance gives a regexp that matches the words of format with any
// values, without the package's prefix, such as "db: ", which the reports
// leave out.
func instance(format string) *regexp.Regexp {
	format = prefixRE.ReplaceAllString(format, "")
	var b strings.Builder
	for i, part := range verbRE.Split(format, -1) {
		if i > 0 {
			b.WriteString(".*")
		}
		b.WriteString(regexp.QuoteMeta(strings.ReplaceAll(part, "%%", "%")))
	}

	return regexp.MustCompile(b.String())
}

var issueRE = regexp.MustCompile(`^#[0-9]+$`)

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
	seen := map[[2]string]int{}
	for _, r := range rows {
		where := fmt.Sprintf("SITES.md:%d (%s)", r.line, r.site.at)
		if !found[r.site] {
			errs = append(errs, where+" names no site of the framework: its line, kind, or format has moved")
		}
		key := [2]string{r.site.at, r.site.kind}
		if l, ok := seen[key]; ok {
			errs = append(errs, fmt.Sprintf("%s repeats the site of line %d", where, l))
		}
		seen[key] = r.line
		if r.detail == "" {
			errs = append(errs, where+" has no detail")
		}
		switch r.disposition {
		case "Reported":
			errs = append(errs, reported(where, r, ids, wants)...)
		case "Missed":
			for _, ref := range strings.Split(r.detail, ", ") {
				if !missed[ref] && !issueRE.MatchString(ref) {
					errs = append(errs, fmt.Sprintf("%s is Missed, but %q is neither an item of Missed reports still open nor an issue", where, ref))
				}
			}
		case "Out of scope", "Internal":
		default:
			errs = append(errs, fmt.Sprintf("%s has the disposition %q, not one of %s", where, r.disposition, strings.Join(dispositions, ", ")))
		}
	}

	return errs
}

// reported checks a Reported row's detail, "analyzer: id, id", with a
// "; " before each further analyzer that reports it: each analyzer
// exists, each id is a row of INVARIANTS.md, and one of each analyzer's
// wants is the site's words.
func reported(where string, r row, ids map[string]bool, wants map[string][]string) []string {
	var errs []string
	for _, group := range strings.Split(r.detail, "; ") {
		analyzer, list, ok := strings.Cut(group, ": ")
		if !ok || !slices.ContainsFunc(analyzers.All, func(a *analysis.Analyzer) bool { return a.Name == analyzer }) {
			errs = append(errs, fmt.Sprintf("%s is Reported, but %q in its detail doesn't start with an analyzer's name and a colon", where, group))
			continue
		}
		for _, id := range strings.Split(list, ", ") {
			if !ids[id] {
				errs = append(errs, fmt.Sprintf("%s is Reported under %s, which isn't a row of INVARIANTS.md", where, id))
			}
		}
		if !slices.ContainsFunc(wants[analyzer], instance(r.site.format).MatchString) {
			errs = append(errs, fmt.Sprintf("%s is Reported by %s, but no want of %s's fixtures is its words", where, analyzer, analyzer))
		}
	}

	return errs
}

// reportedBy reports whether a Reported row names analyzer in its detail.
func reportedBy(r row, analyzer string) bool {
	return r.disposition == "Reported" && slices.ContainsFunc(strings.Split(r.detail, "; "), func(group string) bool { return strings.HasPrefix(group, analyzer+": ") })
}

var letterRE = regexp.MustCompile(`[A-Za-z]`)

// unreported gives each want that no Reported row of its analyzer gives
// the words of, whole. A row whose format has no letter besides its
// prefix and its values, such as "%v", which forwards another site's
// error, accounts for no want.
func unreported(rows []row, wants map[string][]string) []string {
	var errs []string
	for _, analyzer := range slices.Sorted(maps.Keys(wants)) {
		var res []*regexp.Regexp
		for _, r := range rows {
			if reportedBy(r, analyzer) && letterRE.MatchString(verbRE.ReplaceAllString(prefixRE.ReplaceAllString(r.site.format, ""), "")) {
				res = append(res, regexp.MustCompile("^(?:"+instance(r.site.format).String()+")$"))
			}
		}
		for _, w := range slices.Compact(slices.Sorted(slices.Values(wants[analyzer]))) {
			if !slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return re.MatchString(w) }) {
				errs = append(errs, fmt.Sprintf("the want %q of %s's fixtures is the words of no row of SITES.md Reported by %[2]s", w, analyzer))
			}
		}
	}

	return errs
}

// counts checks the Counts table of SITES.md: a line for each package,
// with its rows of each disposition and in total, and a last line of the
// totals.
func counts(text string, rows []row) []string {
	want := map[[2]string]int{}
	var lines []string
	for _, r := range rows {
		file, _, _ := strings.Cut(r.site.at, ":")
		pkg := "`" + path.Dir(file) + "`"
		if !slices.Contains(lines, pkg) {
			lines = append(lines, pkg)
		}
		for _, p := range []string{pkg, "total"} {
			want[[2]string{p, r.disposition}]++
			want[[2]string{p, "total"}]++
		}
	}
	lines = append(lines, "total")
	var errs []string
	have := map[string]bool{}
	for _, c := range tables(text)["Counts"] {
		have[c[1]] = true
		if !slices.Contains(lines, c[1]) {
			errs = append(errs, fmt.Sprintf("SITES.md:%s counts %s, which has no rows", c[0], c[1]))
			continue
		}
		for i, col := range append(slices.Clone(dispositions), "total") {
			if got := strings.Join(c[2+i:3+i], ""); got != strconv.Itoa(want[[2]string{c[1], col}]) {
				errs = append(errs, fmt.Sprintf("SITES.md:%s says %s %s rows of %s, but there are %d", c[0], got, col, c[1], want[[2]string{c[1], col}]))
			}
		}
	}
	for _, l := range lines {
		if !have[l] {
			errs = append(errs, "the Counts table of SITES.md has no line for "+l)
		}
	}

	return errs
}

// listed gives the packages whose sites SITES.md lists: the packages the
// analyzers check, then every go.laravel.com package that they import,
// directly or not, in the order of their paths.
func listed(checked []*packages.Package) []*packages.Package {
	seen := map[string]bool{}
	for _, p := range checked {
		seen[p.PkgPath] = true
	}
	var deps []*packages.Package
	var visit func(p *packages.Package)
	visit = func(p *packages.Package) {
		for importPath, dep := range p.Imports {
			if strings.HasPrefix(importPath, "go.laravel.com/") && !seen[importPath] {
				seen[importPath] = true
				deps = append(deps, dep)
				visit(dep)
			}
		}
	}
	for _, p := range checked {
		visit(p)
	}
	slices.SortFunc(deps, func(a, b *packages.Package) int { return strings.Compare(a.PkgPath, b.PkgPath) })

	return append(slices.Clone(checked), deps...)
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
// each site of model, factory, schedule, and the go.laravel.com packages
// they import, and no row for a site that isn't there. Each want of the
// fixtures is the words of a Reported row.
func TestEverySiteHasARow(t *testing.T) {
	var sites []site
	var errs []string
	for _, pkg := range listed([]*packages.Package{framework.Model(t), framework.Factory(t), framework.Schedule(t)}) {
		s, e := enumerate(pkg)
		sites, errs = append(sites, s...), append(errs, e...)
	}
	text := read(t, "../../proof/SITES.md")
	rows, e := readRows(text)
	errs = append(errs, e...)
	ids, missed := invariants(read(t, "../../proof/INVARIANTS.md"))
	wants, err := readWants("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	errs = append(errs, compare(sites, rows, ids, missed, wants)...)
	errs = append(errs, unreported(rows, wants)...)
	for _, e := range append(errs, counts(text, rows)...) {
		t.Error(e)
	}
}

// gaps gives the errors of compare, unreported, and counts on a table
// with one gap of each kind, without the framework.
func gaps() []string {
	text := "## Counts\n\n| package | Reported | Missed | Out of scope | Internal | total |\n| --- | --- | --- | --- | --- | --- |\n" +
		"| `model` | 4 | 2 | 1 | 1 | 10 |\n| `schedule` | 0 | 0 | 0 | 0 | 0 |\n| total | 6 | 3 | 1 | 1 | 11 |\n\n## Sites\n\n| site | kind | format | disposition | detail |\n| --- | --- | --- | --- | --- |\n" +
		"| `model/a.go:1` | panic | `\"model: %s has no column %q\"` | Reported | modelcolumn: E16 |\n" +
		"| `model/b.go:2` | panic | `\"model: gone\"` | Internal | inner |\n" +
		"| `model/c.go:3` | panic | `\"model: q\"` | Reported | modelcolumn: E99 |\n" +
		"| `model/c.go:3` | panic | `\"model: q\"` | Missed | MR99 |\n" +
		"| `model/d.go:4` | panic | `\"model: d\"` | Reported | nothing |\n" +
		"| `model/e.go:5` | error | `\"model: e\"` | Out of scope | |\n" +
		"| `model/f.go:6` | panic | `\"model: f\"` | Kept | why |\n" +
		"| `model/g.go:7` | panic | `bare` | Internal | why |\n" +
		"| `model/h.go:8` | panic |\n" +
		"| `model/i.go:9` | panic | `\"model: zz %v\"` | Missed | MR1, #2 |\n" +
		"| `model/i.go:9` | error | `\"model: zz %v\"` | Reported | modelcolumn: E16; modelx: E16 |\n" +
		"| `factory/j.go:1` | panic | `\"factory: j\"` | Missed | MR1, MR98 |\n" +
		"| `model/k.go:2` | error | `\"%v\"` | Reported | modelcolumn: E16 |\n"
	rows, errs := readRows(text)
	sites := []site{
		{"model/a.go:1", "panic", "model: %s has no column %q"}, {"model/c.go:3", "panic", "model: q"}, {"model/d.go:4", "panic", "model: d"},
		{"model/e.go:5", "error", "model: e"}, {"model/f.go:6", "panic", "model: f"}, {"model/z.go:9", "panic", "model: z"},
		{"model/i.go:9", "panic", "model: zz %v"}, {"model/i.go:9", "error", "model: zz %v"}, {"factory/j.go:1", "panic", "factory: j"}, {"model/k.go:2", "error", "%v"},
	}
	ids, missed := invariants("## A. Columns\n\n| id | statement | status | evidence |\n| --- | --- | --- | --- |\n| E16 | x | Oracle | y |\n\n## Missed reports still open\n\n| id | missed report |\n| --- | --- |\n| MR1 | x |\n")
	wants := map[string][]string{"modelcolumn": {`User has no column "idd": its columns are id`, "Unexplained words"}}
	errs = append(errs, compare(sites, rows, ids, missed, wants)...)
	errs = append(errs, unreported(rows, wants)...)

	return append(errs, counts(text, rows)...)
}

func TestCompareFindsEachGap(t *testing.T) {
	want := []string{
		"SITES.md:20: the format `bare` isn't a quoted Go string in a code span",
		"SITES.md:21 has 2 cells, not 5",
		"the site model/z.go:9 has no row in SITES.md: | `model/z.go:9` | panic | `\"model: z\"` | | |",
		"SITES.md:14 (model/b.go:2) names no site of the framework: its line, kind, or format has moved",
		"SITES.md:15 (model/c.go:3) is Reported under E99, which isn't a row of INVARIANTS.md",
		"SITES.md:15 (model/c.go:3) is Reported by modelcolumn, but no want of modelcolumn's fixtures is its words",
		"SITES.md:16 (model/c.go:3) repeats the site of line 15",
		"SITES.md:16 (model/c.go:3) is Missed, but \"MR99\" is neither an item of Missed reports still open nor an issue",
		"SITES.md:17 (model/d.go:4) is Reported, but \"nothing\" in its detail doesn't start with an analyzer's name and a colon",
		"SITES.md:18 (model/e.go:5) has no detail",
		"SITES.md:19 (model/f.go:6) has the disposition \"Kept\", not one of Reported, Missed, Out of scope, Internal",
		"SITES.md:23 (model/i.go:9) is Reported by modelcolumn, but no want of modelcolumn's fixtures is its words",
		"SITES.md:23 (model/i.go:9) is Reported, but \"modelx: E16\" in its detail doesn't start with an analyzer's name and a colon",
		"SITES.md:24 (factory/j.go:1) is Missed, but \"MR98\" is neither an item of Missed reports still open nor an issue",
		"the want \"Unexplained words\" of modelcolumn's fixtures is the words of no row of SITES.md Reported by modelcolumn",
		"SITES.md:5 says 4 Reported rows of `model`, but there are 5",
		"SITES.md:6 counts `schedule`, which has no rows",
		"SITES.md:7 says 6 Reported rows of total, but there are 5",
		"the Counts table of SITES.md has no line for `factory`",
	}
	got := gaps()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the errors are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// recorderSource has a recorder, fail, a holder, problem, and a write to
// the recorder's field outside it.
const recorderSource = `package schedule

import "fmt"

type Task struct{ invalid string }

func (t *Task) fail(format string, args ...any) *Task {
	t.invalid = fmt.Sprintf(format, args...)
	return t
}

func (t *Task) check(x bool) error {
	problem := t.invalid
	if x {
		problem = "a"
	}
	problem = fmt.Sprintf("b %d", 1)
	return fmt.Errorf("c: %s", problem)
}

func other(t *Task) {
	t.fail("d %s", "x")
	t.invalid = "e"
	panic(fmt.Errorf("g %d", 1))
}
`

func TestEnumerateFindsRecorders(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "task.go", recorderSource, 0)
	if err != nil {
		t.Fatal(err)
	}
	sites, errs := enumerate(&packages.Package{PkgPath: "go.laravel.com/schedule", Fset: fset, Syntax: []*ast.File{f}})
	want := []site{
		{"schedule/task.go:15", "error", "a"}, {"schedule/task.go:17", "error", "b %d"}, {"schedule/task.go:18", "error", "c: %s"},
		{"schedule/task.go:22", "error", "d %s"}, {"schedule/task.go:24", "panic", "g %d"}, {"schedule/task.go:24", "error", "g %d"},
	}
	if !slices.Equal(sites, want) {
		t.Errorf("the sites are %v, want %v", sites, want)
	}
	if wantErrs := []string{"schedule/task.go:23 writes invalid outside a recorder, so SITES.md would miss the words it writes"}; !slices.Equal(errs, wantErrs) {
		t.Errorf("the errors are %q, want %q", errs, wantErrs)
	}
}
