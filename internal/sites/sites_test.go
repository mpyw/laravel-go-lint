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
// of an error.
type site struct {
	at     string // package/file.go:line, such as model/relation.go:323
	kind   string // panic or error
	format string // the message, with %v for each part that isn't a literal
}

// enumerate lists the sites of a package:
//
//   - every call of panic, fmt.Errorf, and errors.New,
//   - every call of a recorder: a function that writes fmt.Sprintf,
//     fmt.Errorf, fmt.Sprint, fmt.Sprintln, or errors.New of its own
//     parameter to a field, as the scheduler's Task.fail keeps the first
//     problem in Task.invalid,
//   - every message assigned to a holder: a variable that a function
//     starts from such a field, as Task.check's problem, which it returns,
//   - every return of a message from an Error method, and every message
//     written to a field that an Error method returns whole, by an
//     assignment or a composite literal, or given without a key to a
//     composite literal of a type that has an Error method.
//
// A message is an expression that holds a string literal, such as "x",
// fmt.Sprintf("x %s", v), or "x " + v.
//
// enumerate fails closed. It gives an error for a write to a recorder's
// field outside the recorder, and for a holder given anything but a
// message, the field it starts from, or an error's Error(), since the list
// would miss those words. It matches functions, fields, and variables by
// name, so a name that two of them share adds a site, and never drops one.
//
// It also gives the sites that wrap other words: those whose last verb is
// %w, or takes a holder or an error's Error().
func enumerate(pkg *packages.Package) (sites []site, wraps map[site]bool, errs []string) {
	name := packageName(pkg.PkgPath)
	wraps = map[site]bool{}
	add := func(n ast.Node, kind string, msg ast.Expr, holders []string) {
		s := site{position(pkg, n, name), kind, format(msg)}
		sites = append(sites, s)
		if wrapping(msg, holders) {
			wraps[s] = true
		}
	}
	fail := func(n ast.Node, format string, args ...any) {
		errs = append(errs, position(pkg, n, name)+" "+fmt.Sprintf(format, args...)+", so SITES.md would miss the words it writes")
	}
	errorTypes, messageFields := errorTypesOf(pkg.Syntax)
	recorders, fields := recordersOf(pkg.Syntax, errorTypes)
	for _, f := range pkg.Syntax {
		for _, d := range f.Decls {
			fun, errorMethod := "", false
			if fd, ok := d.(*ast.FuncDecl); ok {
				fun, errorMethod = fd.Name.Name, isErrorMethod(fd)
			}
			_, inRecorder := recorders[fun]
			holders := []string{}
			// assign handles lhs = rhs, with a nil rhs when one call
			// gives several values.
			assign := func(n ast.Node, lhs, rhs ast.Expr) {
				if sel, ok := rhs.(*ast.SelectorExpr); ok && fields[sel.Sel.Name] {
					holders = append(holders, types.ExprString(lhs))
					return
				}
				if slices.Contains(holders, types.ExprString(lhs)) {
					switch {
					case errorText(rhs):
					case rhs != nil && message(rhs):
						add(n, "error", rhs, holders)
					default:
						fail(n, "gives the holder %s a value that isn't a message", types.ExprString(lhs))
					}
				}
				sel, ok := lhs.(*ast.SelectorExpr)
				switch {
				case ok && fields[sel.Sel.Name] && !inRecorder:
					fail(n, "writes %s outside a recorder", sel.Sel.Name)
				case ok && messageFields[sel.Sel.Name] && rhs != nil && message(rhs):
					add(n, "error", rhs, holders)
				}
			}
			ast.Inspect(d, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ValueSpec:
					for i, id := range n.Names {
						if i < len(n.Values) {
							assign(n, id, n.Values[i])
						}
					}
				case *ast.AssignStmt:
					for i, lhs := range n.Lhs {
						var rhs ast.Expr
						if len(n.Lhs) == len(n.Rhs) {
							rhs = n.Rhs[i]
						}
						assign(n, lhs, rhs)
					}
				case *ast.CompositeLit:
					errorType := errorTypes[typeName(n.Type)]
					for _, elt := range n.Elts {
						value, key := elt, ""
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							value, key = kv.Value, types.ExprString(kv.Key)
						}
						switch {
						case fields[key] && !inRecorder:
							fail(elt, "sets %s in a composite literal outside a recorder", key)
						case errorType && (key == "" || messageFields[key]) && message(value):
							add(elt, "error", value, holders)
						}
					}
				case *ast.ReturnStmt:
					for _, r := range n.Results {
						if errorMethod && message(r) {
							add(n, "error", r, holders)
						}
					}
				case *ast.CallExpr:
					callee := types.ExprString(n.Fun)
					i, recorder := recorders[callee[strings.LastIndex(callee, ".")+1:]]
					switch {
					case callee == "panic":
						add(n, "panic", n.Args[0], holders)
					case callee == "fmt.Errorf" || callee == "errors.New":
						add(n, "error", n, holders)
					case recorder && i < len(n.Args):
						add(n, "error", n.Args[i], holders)
					}
				}

				return true
			})
		}
	}

	return sites, wraps, errs
}

// packageName names a package in a site: its path without go.laravel.com/,
// and laravel for the root package, go.laravel.com.
func packageName(pkgPath string) string {
	if pkgPath == "go.laravel.com" {
		return "laravel"
	}

	return strings.TrimPrefix(pkgPath, "go.laravel.com/")
}

func position(pkg *packages.Package, n ast.Node, name string) string {
	pos := pkg.Fset.Position(n.Pos())

	return fmt.Sprintf("%s/%s:%d", name, filepath.Base(pos.Filename), pos.Line)
}

// writers are the calls whose result, written to a field, makes a
// recorder of a function that passes them its own parameter, and
// formatters those that make one of a function that passes them its own
// parameter in their first argument, for an error or a panic.
var (
	writers    = []string{"fmt.Sprintf", "fmt.Errorf", "fmt.Sprint", "fmt.Sprintln", "errors.New"}
	formatters = []string{"fmt.Sprintf", "fmt.Errorf", "errors.New"}
)

// recordersOf gives the recorders of a package, each with the index of the
// parameter that holds its words, and the fields they write. A recorder
// writes words its caller gives: it passes its own parameter to a writer
// whose result it writes to a field, as Task.fail does, or in the first
// argument of a formatter whose result is an error or a panic: the call of
// fmt.Errorf or errors.New itself, the argument of panic, or a value in a
// composite literal of an error type, as the root package's
// rejectArguments gives usageError{fmt.Sprintf(format, args...), ...}.
func recordersOf(files []*ast.File, errorTypes map[string]bool) (recorders map[string]int, fields map[string]bool) {
	recorders, fields = map[string]int{}, map[string]bool{}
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
				// formats are the calls whose first argument gives the
				// words of an error or a panic.
				var formats []ast.Expr
				switch n := n.(type) {
				case *ast.CallExpr:
					switch types.ExprString(n.Fun) {
					case "fmt.Errorf", "errors.New":
						formats = append(formats, n)
					case "panic":
						formats = append(formats, n.Args...)
					}
				case *ast.CompositeLit:
					if errorTypes[typeName(n.Type)] {
						for _, elt := range n.Elts {
							if kv, ok := elt.(*ast.KeyValueExpr); ok {
								elt = kv.Value
							}
							formats = append(formats, elt)
						}
					}
				}
				for _, e := range formats {
					call, ok := e.(*ast.CallExpr)
					if !ok || len(call.Args) == 0 || !slices.Contains(formatters, types.ExprString(call.Fun)) {
						continue
					}
					ast.Inspect(call.Args[0], func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok && slices.Contains(params, id.Name) {
							if _, found := recorders[fd.Name.Name]; !found {
								recorders[fd.Name.Name] = slices.Index(params, id.Name)
							}
						}

						return true
					})
				}
				as, ok := n.(*ast.AssignStmt)
				if !ok || len(as.Lhs) != len(as.Rhs) {
					return true
				}
				for i, lhs := range as.Lhs {
					sel, isSel := lhs.(*ast.SelectorExpr)
					call, isCall := as.Rhs[i].(*ast.CallExpr)
					if !isSel || !isCall || !slices.Contains(writers, types.ExprString(call.Fun)) {
						continue
					}
					for _, arg := range call.Args {
						if p := slices.Index(params, types.ExprString(arg)); p >= 0 {
							recorders[fd.Name.Name] = p
							fields[sel.Sel.Name] = true
							break
						}
					}
				}

				return true
			})
		}
	}

	return recorders, fields
}

// isErrorMethod reports whether fd is a method Error() string.
func isErrorMethod(fd *ast.FuncDecl) bool {
	if fd.Recv == nil || fd.Name.Name != "Error" || fd.Type.Params.NumFields() != 0 || fd.Type.Results.NumFields() != 1 {
		return false
	}
	id, ok := fd.Type.Results.List[0].Type.(*ast.Ident)

	return ok && id.Name == "string"
}

// errorTypesOf gives the names of the types of a package that have an
// Error method, and the fields such a method returns whole: as a result,
// as an argument of a call in a result, such as cmp.Or(f.Message, "x"),
// or as a variable it starts from, such as text := e.message.
func errorTypesOf(files []*ast.File) (errorTypes, messageFields map[string]bool) {
	errorTypes, messageFields = map[string]bool{}, map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !isErrorMethod(fd) {
				continue
			}
			errorTypes[typeName(fd.Recv.List[0].Type)] = true
			whole := func(e ast.Expr) {
				if sel, ok := e.(*ast.SelectorExpr); ok {
					messageFields[sel.Sel.Name] = true
				}
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ReturnStmt:
					for _, r := range n.Results {
						whole(r)
						if call, ok := r.(*ast.CallExpr); ok && !strings.HasPrefix(types.ExprString(call.Fun), "fmt.") {
							for _, arg := range call.Args {
								whole(arg)
							}
						}
					}
				case *ast.AssignStmt:
					if n.Tok == token.DEFINE {
						for _, r := range n.Rhs {
							whole(r)
						}
					}
				}

				return true
			})
		}
	}

	return errorTypes, messageFields
}

// typeName gives the name of a type expression without its package, a
// pointer, or type arguments, such as Failure for *validation.Failure.
func typeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.StarExpr:
		return typeName(e.X)
	case *ast.IndexExpr:
		return typeName(e.X)
	case *ast.IndexListExpr:
		return typeName(e.X)
	}

	return ""
}

// message reports whether e writes words of its own: whether it holds a
// string literal.
func message(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			found = true
		}

		return !found
	})

	return found
}

// errorText reports whether e is a call of an Error method, such as
// err.Error(), which gives the words of an error made at another site.
func errorText(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)

	return ok && sel.Sel.Name == "Error"
}

var lastVerbRE = regexp.MustCompile(verbRE.String() + `$`)

// wrapping reports whether the message e wraps other words: whether its
// last verb is %w, or its last part is a holder or an error's Error().
func wrapping(e ast.Expr, holders []string) bool {
	carries := func(e ast.Expr) bool { return errorText(e) || slices.Contains(holders, types.ExprString(e)) }
	switch e := e.(type) {
	case *ast.BinaryExpr:
		return e.Op == token.ADD && carries(e.Y)
	case *ast.CallExpr:
		switch types.ExprString(e.Fun) {
		case "fmt.Sprintf", "fmt.Errorf":
			verb := lastVerbRE.FindString(format(e.Args[0]))
			return strings.HasSuffix(verb, "w") || verb != "" && carries(e.Args[len(e.Args)-1])
		}
	}

	return false
}

// format gives the words e writes: a literal, the format of an
// fmt.Sprintf, fmt.Errorf, or errors.New, the parts of a +, or the last
// argument of a cmp.Or, which is the words it falls back to, with %v for
// any other part.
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
	case *ast.ParenExpr:
		return format(e.X)
	case *ast.CallExpr:
		switch types.ExprString(e.Fun) {
		case "fmt.Sprintf", "fmt.Errorf", "errors.New":
			return format(e.Args[0])
		case "cmp.Or":
			return format(e.Args[len(e.Args)-1])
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

// patternRE matches one pattern of a want, and wantRE a want: its
// patterns, each a Go string, such as // want `a` "b".
var (
	patternRE = regexp.MustCompile("`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\"")
	wantRE    = regexp.MustCompile(`// want ((?:(?:` + patternRE.String() + `)[ \t]*)+)`)
)

// readWants gives each pattern of each analyzer's wants in testdata, as
// literal text: a pattern is a regexp of the framework's message, and its
// escapes are dropped.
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
			for _, p := range patternRE.FindAllString(m[1], -1) {
				want := p[1 : len(p)-1]
				if p[0] == '"' {
					want, _ = strconv.Unquote(p)
				}
				out[analyzer] = append(out[analyzer], regexp.MustCompile(`\\(.)`).ReplaceAllString(want, "$1"))
			}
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
	seen := map[site]int{}
	for _, r := range rows {
		where := fmt.Sprintf("SITES.md:%d (%s)", r.line, r.site.at)
		if !found[r.site] {
			errs = append(errs, where+" names no site of the framework: its line, kind, or format has moved")
		}
		if l, ok := seen[r.site]; ok {
			errs = append(errs, fmt.Sprintf("%s repeats the site of line %d", where, l))
		}
		seen[r.site] = r.line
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
// error, accounts for no want. A row that wraps other words, such as
// "the task %s: %s", accounts for a want only when the words in its last
// verb are themselves the words of such a row, so a wrapper alone never
// accounts for one.
func unreported(rows []row, wraps map[site]bool, wants map[string][]string) []string {
	var errs []string
	for _, analyzer := range slices.Sorted(maps.Keys(wants)) {
		var whole, heads []*regexp.Regexp
		for _, r := range rows {
			if !reportedBy(r, analyzer) || !letterRE.MatchString(verbRE.ReplaceAllString(prefixRE.ReplaceAllString(r.site.format, ""), "")) {
				continue
			}
			if wraps[r.site] {
				head := r.site.format[:lastVerbRE.FindStringIndex(r.site.format)[0]]
				heads = append(heads, regexp.MustCompile("^(?:"+instance(head).String()+")$"))
			} else {
				whole = append(whole, regexp.MustCompile("^(?:"+instance(r.site.format).String()+")$"))
			}
		}
		var accounted func(w string) bool
		accounted = func(w string) bool {
			if slices.ContainsFunc(whole, func(re *regexp.Regexp) bool { return re.MatchString(w) }) {
				return true
			}
			for _, head := range heads {
				for i := 1; i < len(w); i++ {
					if head.MatchString(w[:i]) && accounted(w[i:]) {
						return true
					}
				}
			}

			return false
		}
		for _, w := range slices.Compact(slices.Sorted(slices.Values(wants[analyzer]))) {
			if !accounted(w) {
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
// analyzers check, then the root package, go.laravel.com, and every
// go.laravel.com package that the checked ones import, directly or not,
// in the order of their paths. The root package is listed because it
// implements the interfaces through which the listed packages reach the
// application, such as db.Connection's. Its own imports aren't followed,
// since it imports nearly every package of the framework.
func listed(checked []*packages.Package, root *packages.Package) []*packages.Package {
	seen := map[string]bool{root.PkgPath: true}
	for _, p := range checked {
		seen[p.PkgPath] = true
	}
	deps := []*packages.Package{root}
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
// each site of model, factory, schedule, the root package, and the
// go.laravel.com packages the first three import, and no row for a site
// that isn't there. Each want of the fixtures is the words of a Reported
// row.
func TestEverySiteHasARow(t *testing.T) {
	var sites []site
	var errs []string
	wraps := map[site]bool{}
	for _, pkg := range listed([]*packages.Package{framework.Model(t), framework.Factory(t), framework.Schedule(t)}, framework.Root(t)) {
		s, w, e := enumerate(pkg)
		sites, errs = append(sites, s...), append(errs, e...)
		maps.Copy(wraps, w)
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
	errs = append(errs, unreported(rows, wraps, wants)...)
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
	errs = append(errs, unreported(rows, nil, wants)...)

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

// recorderSource has recorders that write fields, fail, failErr, and
// note, and that format their parameter, reject and errorf, holders, writes to the
// recorders' fields outside them, and error types.
const recorderSource = `package schedule

import (
	"cmp"
	"errors"
	"fmt"
)

type Task struct {
	invalid string
	err     error
}

func (t *Task) fail(format string, args ...any) *Task {
	t.invalid = fmt.Sprintf(format, args...)
	return t
}

func (t *Task) failErr(at int, text string) {
	t.err = errors.New(text)
}

func (t *Task) check(x bool) error {
	problem := t.invalid
	var n int
	if x {
		problem = "a"
	}
	problem = fmt.Sprintf("b %d", n)
	return fmt.Errorf("c: %s", problem)
}

func (t *Task) checkVar(describe func() string) error {
	var problem = t.invalid
	problem = describe()
	problem = errors.New("x").Error()
	return fmt.Errorf("d: %s", problem)
}

func other(t *Task, ok bool) {
	t.fail("e %s", "x")
	t.failErr(1, "f")
	t.invalid = "g"
	t.invalid, ok = "h", true
	_ = Task{invalid: "i"}
	panic(fmt.Errorf("j %d", 1))
}

type Failure struct{ Message, Rule string }

func (f *Failure) Error() string { return cmp.Or(f.Message, "the "+f.Rule+" rule failed") }

type usage struct{ message, line string }

func (e usage) Error() string {
	text := e.message
	if e.line != "" {
		return text + "\n\nUsage: " + e.line
	}
	return text
}

func errs(f *Failure) []error {
	f.Message = fmt.Sprintf("k %s", "v")
	return []error{&Failure{Message: "l", Rule: "r"}, usage{fmt.Sprintf("m %d", 1), "line"}, fmt.Errorf("n: %w", f)}
}

func reject(at int, format string, args ...any) error {
	return usage{fmt.Sprintf(format, args...), "line"}
}

func errorf(format string, args ...any) error {
	return fmt.Errorf("schedule: "+format, args...)
}

func callers() []error {
	return []error{reject(1, "o %s", "x"), errorf("p %d", 1)}
}

func (t *Task) note(text string) {
	t.invalid = fmt.Sprint(text)
}

func noted(t *Task) {
	t.note("q")
}
`

func TestEnumerateFindsRecorders(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "task.go", recorderSource, 0)
	if err != nil {
		t.Fatal(err)
	}
	sites, wraps, errs := enumerate(&packages.Package{PkgPath: "go.laravel.com/schedule", Fset: fset, Syntax: []*ast.File{f}})
	at := func(line int, kind, format string) site {
		return site{fmt.Sprintf("schedule/task.go:%d", line), kind, format}
	}
	want := []site{
		at(20, "error", "%v"), at(27, "error", "a"), at(29, "error", "b %d"), at(30, "error", "c: %s"), at(36, "error", "x"), at(37, "error", "d: %s"),
		at(41, "error", "e %s"), at(42, "error", "f"), at(46, "panic", "j %d"), at(46, "error", "j %d"),
		at(51, "error", "the %v rule failed"), at(58, "error", "%v\n\nUsage: %v"),
		at(64, "error", "k %s"), at(65, "error", "l"), at(65, "error", "m %d"), at(65, "error", "line"), at(65, "error", "n: %w"),
		at(69, "error", "line"), at(73, "error", "schedule: %v"), at(77, "error", "o %s"), at(77, "error", "p %d"), at(85, "error", "q"),
	}
	if !slices.Equal(sites, want) {
		t.Errorf("the sites are %v, want %v", sites, want)
	}
	if wantWraps := []site{at(30, "error", "c: %s"), at(37, "error", "d: %s"), at(65, "error", "n: %w")}; !maps.Equal(wraps, maps.Collect(func(yield func(site, bool) bool) {
		for _, s := range wantWraps {
			yield(s, true)
		}
	})) {
		t.Errorf("the sites that wrap are %v, want %v", wraps, wantWraps)
	}
	wantErrs := []string{
		"schedule/task.go:35 gives the holder problem a value that isn't a message, so SITES.md would miss the words it writes",
		"schedule/task.go:43 writes invalid outside a recorder, so SITES.md would miss the words it writes",
		"schedule/task.go:44 writes invalid outside a recorder, so SITES.md would miss the words it writes",
		"schedule/task.go:45 sets invalid in a composite literal outside a recorder, so SITES.md would miss the words it writes",
	}
	if !slices.Equal(errs, wantErrs) {
		t.Errorf("the errors are %q, want %q", errs, wantErrs)
	}
}

func TestReadWantsReadsEveryPattern(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "column")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package column\n\nfunc f() {} // want `a \\(b\\)` \"c\\\\.d\"\n\n// want \"e\"\n"
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	wants, err := readWants(filepath.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a (b)", "c.d", "e"}; !slices.Equal(wants["modelcolumn"], want) {
		t.Errorf("the wants are %q, want %q", wants["modelcolumn"], want)
	}
}

func TestUnreportedPeelsWrappers(t *testing.T) {
	task := site{"schedule/task.go:287", "error", "schedule: the task %s: %s"}
	cron := site{"schedule/cron.go:57", "error", "the cron expression %q: %w"}
	rows := []row{
		{1, task, "Reported", "schedule: T1"},
		{2, cron, "Reported", "schedule: T1"},
		{3, site{"schedule/cron.go:147", "error", "the %s %q isn't from %d to %d"}, "Reported", "schedule: T4"},
		{4, site{"schedule/task.go:279", "error", "the application has no command named %s"}, "Missed", "MR13"},
	}
	wants := map[string][]string{"schedule": {
		`the task a: the cron expression "x": the minute "61" isn't from 0 to 59`,
		`the cron expression "x": the minute "61" isn't from 0 to 59`,
		"the task a: the application has no command named x",
		"the task a: unlisted words",
	}}
	got := unreported(rows, map[site]bool{task: true, cron: true}, wants)
	want := []string{
		`the want "the task a: the application has no command named x" of schedule's fixtures is the words of no row of SITES.md Reported by schedule`,
		`the want "the task a: unlisted words" of schedule's fixtures is the words of no row of SITES.md Reported by schedule`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the errors are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
