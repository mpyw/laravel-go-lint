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
	"github.com/mpyw/laravel-go-lint/internal/want"
)

// A site is a place in the framework that writes the words of a panic, or
// of an error.
type site struct {
	at     string // package/file.go:line, such as model/relation.go:323
	kind   string // panic or error
	format string // the message, with %v for each part that isn't a literal
}

// enumerate lists the sites of a package, whose recorders and error types
// w holds:
//
//   - every call of panic, fmt.Errorf, and errors.New,
//   - every call of regexp.MustCompile given anything but a literal, whose
//     panic is in mustCompile's words,
//   - every call of reflect.Value.Elem on the value of a parameter of type
//     any, in a function that reads neither its kind nor its type, whose
//     panic is in bareElem's words,
//   - every call of a recorder: a function of any go.laravel.com package
//     that writes the words of its own string parameter, as the scheduler's
//     Task.fail writes them to Task.invalid, and console.Usagef to the
//     UsageError it returns,
//   - every message assigned to a holder: a variable that a function
//     starts from a field that a recorder writes, as Task.check's problem,
//     or from "" when an error or a panic ends with a verb that takes it, as
//     checkTicks's problem,
//   - every return of a message from an Error method, every message given
//     or appended to a variable that such a method returns whole, as
//     httpclient's StatusError builds its own, and every message written
//     to a field that an Error method returns whole, by an assignment or a
//     composite literal, given without a key to a composite literal of a
//     type that has an Error method, or converted to one.
//
// A message is an expression that holds a string literal, such as "x",
// fmt.Sprintf("x %s", v), or "x " + v.
//
// enumerate gives an error where the list would miss words: for a write to
// a recorder's field outside the recorder, for a holder given anything but
// a message, the field it starts from, or an error's Error(), for fmt or
// errors imported under another name, and for fmt.Errorf or errors.New used
// as a value. It has no types: it matches fields, methods, and variables by
// name, so a name that two of them share adds a site. SITES.md lists the
// shapes it doesn't follow.
//
// It also gives the sites that wrap other words: those whose last verb is
// %w, or takes a holder, an error's Error(), or a variable named err.
func enumerate(pkg *packages.Package, w words) (sites []site, wraps map[site]bool, errs []string) {
	name := packageName(pkg.PkgPath)
	wraps = map[site]bool{}
	// add lists msg as a site. args are the values of its verbs, when msg
	// is the format that a recorder is given.
	add := func(n ast.Node, kind string, msg ast.Expr, args []ast.Expr, holders []string) {
		s := site{position(pkg, n, name), kind, format(msg)}
		sites = append(sites, s)
		if wrapping(msg, args, holders) {
			wraps[s] = true
		}
	}
	fail := func(n ast.Node, format string, args ...any) {
		errs = append(errs, position(pkg, n, name)+" "+fmt.Sprintf(format, args...)+", so SITES.md would miss the words it writes")
	}
	for _, f := range pkg.Syntax {
		in := fileOf(pkg, f)
		for _, i := range f.Imports {
			if i.Name != nil && (i.Path.Value == `"fmt"` || i.Path.Value == `"errors"`) {
				fail(i, "imports %s as %s", i.Path.Value, i.Name.Name)
			}
		}
		for _, d := range f.Decls {
			inRecorder, errorMethod := false, false
			// returned are the variables that an Error method returns whole.
			returned := map[string]bool{}
			if fd, ok := d.(*ast.FuncDecl); ok {
				inRecorder = len(w.recorders[in.declared(fd)]) > 0
				errorMethod = isErrorMethod(fd)
				if errorMethod {
					for _, e := range returnedWhole(fd) {
						if id, ok := e.(*ast.Ident); ok {
							returned[id.Name] = true
						}
					}
				}
			}
			holders, carried, called, bare := []string{}, w.carried(in, d), map[ast.Expr]bool{}, bareValues(d)
			// assign handles lhs = rhs, and lhs += rhs, with a nil rhs
			// when one call gives several values.
			assign := func(n ast.Node, lhs, rhs ast.Expr) {
				_, isField := rhs.(*ast.SelectorExpr)
				if isField && w.fields[in.key(rhs)] || carried[types.ExprString(lhs)] && empty(rhs) {
					holders = append(holders, types.ExprString(lhs))
					return
				}
				holder := slices.Contains(holders, types.ExprString(lhs))
				if holder || returned[types.ExprString(lhs)] {
					switch {
					case errorText(rhs):
					case rhs != nil && message(rhs):
						add(n, "error", rhs, nil, holders)
					case holder:
						fail(n, "gives the holder %s a value that isn't a message", types.ExprString(lhs))
					}
				}
				sel, ok := lhs.(*ast.SelectorExpr)
				switch {
				case ok && w.fields[in.key(lhs)] && !inRecorder:
					fail(n, "writes %s outside a recorder", sel.Sel.Name)
				case ok && w.messageFields[in.key(lhs)] && rhs != nil && message(rhs):
					add(n, "error", rhs, nil, holders)
				}
			}
			ast.Inspect(d, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ValueSpec:
					for i, id := range n.Names {
						switch {
						case i >= len(n.Values):
							if carried[id.Name] && types.ExprString(n.Type) == "string" {
								holders = append(holders, id.Name)
							}
						case w.errorTypes[in.key(n.Type)] && message(n.Values[i]):
							add(n, "error", n.Values[i], nil, holders)
						default:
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
					errorType := w.errorTypes[in.key(n.Type)]
					for _, elt := range n.Elts {
						value, key := element(in, elt)
						switch {
						case w.fields[key] && !inRecorder:
							fail(elt, "sets %s in a composite literal outside a recorder", types.ExprString(elt.(*ast.KeyValueExpr).Key))
						case errorType && (key == "" || w.messageFields[key]) && message(value):
							add(elt, "error", value, nil, holders)
						}
					}
				case *ast.ReturnStmt:
					for _, r := range n.Results {
						if errorMethod && message(r) {
							add(n, "error", r, nil, holders)
						}
					}
				case *ast.CallExpr:
					called[n.Fun] = true
					callee := types.ExprString(n.Fun)
					switch {
					case callee == "panic":
						add(n, "panic", n.Args[0], nil, holders)
					case callee == "regexp.MustCompile" && !literal(n.Args[0]):
						sites = append(sites, site{position(pkg, n, name), "panic", mustCompile})
					case bare[strings.TrimSuffix(callee, ".Elem")] && strings.HasSuffix(callee, ".Elem"):
						sites = append(sites, site{position(pkg, n, name), "panic", bareElem})
					case callee == "fmt.Errorf" || callee == "errors.New":
						add(n, "error", n, nil, holders)
					case w.errorTypes[in.key(n.Fun)] && len(n.Args) == 1 && message(n.Args[0]):
						add(n, "error", n.Args[0], nil, holders)
					}
					for _, i := range w.recorders[in.key(n.Fun)] {
						if i < len(n.Args) {
							add(n, "error", n.Args[i], n.Args[i+1:], holders)
						}
					}
				case *ast.SelectorExpr:
					if fun := types.ExprString(n); !called[n] && (fun == "fmt.Errorf" || fun == "errors.New") {
						fail(n, "uses %s as a value", fun)
					}
				}

				return true
			})
		}
	}

	return sites, wraps, errs
}

// mustCompile is the format of regexp.MustCompile's panic. The standard
// library writes its words, so no call of panic in the framework does.
const mustCompile = "regexp: Compile(%v): %v"

// matches is the format of routing.Matches's panic. Its last verb takes the
// error of regexp.Compile, whose words are the standard library's, so no row
// has them.
const matches = "routing.Matches: %v"

// refusedPath is the format of a disk's error for a path that it refuses. clean
// gives it the reason through a function of its own, which enumerate doesn't
// follow, so no row has the reasons.
const refusedPath = "%w: %s"

// bareElem is the format of the panic of reflect.Value.Elem on a value that
// isn't a pointer or an interface, which reflect writes.
const bareElem = "reflect: call of reflect.Value.Elem on %v Value"

// bareValues gives the text of each reflect.ValueOf(p) in d, where p is a
// parameter of type any, and of each variable that starts from one, unless d
// reads the value's Kind or its Type, or reflect.TypeOf(p).
func bareValues(d ast.Decl) map[string]bool {
	out := map[string]bool{}
	fd, ok := d.(*ast.FuncDecl)
	if !ok {
		return out
	}
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			if types.ExprString(field.Type) == "any" {
				out["reflect.ValueOf("+id.Name+")"] = true
			}
		}
	}
	checked := []string{}
	ast.Inspect(d, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if len(n.Lhs) == 1 && out[types.ExprString(n.Rhs[0])] {
				out[types.ExprString(n.Lhs[0])] = true
			}
		case *ast.SelectorExpr:
			if n.Sel.Name == "Kind" || n.Sel.Name == "Type" {
				checked = append(checked, types.ExprString(n.X))
			}
		case *ast.CallExpr:
			if types.ExprString(n.Fun) == "reflect.TypeOf" {
				checked = append(checked, "reflect.ValueOf("+types.ExprString(n.Args[0])+")")
			}
		}

		return true
	})
	for _, value := range checked {
		delete(out, value)
	}

	return out
}

func literal(e ast.Expr) bool {
	_, ok := e.(*ast.BasicLit)

	return ok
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

// formatters are the calls that make a recorder of a function that passes
// them its own parameter in their first argument, for an error or a panic.
var formatters = []string{"fmt.Sprintf", "fmt.Errorf", "errors.New"}

// words are the names through which the framework's packages write words:
// the recorders, each with the indexes of the parameters that hold its
// words, the fields they write, the types that have an Error method, and
// the fields such a method returns whole. Each name is a file's key.
type words struct {
	recorders                         map[string][]int
	fields, errorTypes, messageFields map[string]bool
}

// wordsOf reads the words of pkgs, which hold every go.laravel.com package
// that the enumerated ones reach, so that a recorder counts wherever it is
// declared, as console.Usagef does for the root package's commands.
func wordsOf(pkgs []*packages.Package) words {
	w := words{map[string][]int{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
	for _, read := range []func(file, *ast.FuncDecl){w.readErrorMethod, w.readRecorder} {
		for _, pkg := range pkgs {
			for _, f := range pkg.Syntax {
				for _, d := range f.Decls {
					if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
						read(fileOf(pkg, f), fd)
					}
				}
			}
		}
	}

	return w
}

// A file names what its expressions refer to.
type file struct {
	pkgPath string
	imports map[string]string // the name of each go.laravel.com package it imports, and its path
}

func fileOf(pkg *packages.Package, f *ast.File) file {
	in := file{pkg.PkgPath, map[string]string{}}
	for _, i := range f.Imports {
		p, _ := strconv.Unquote(i.Path.Value)
		if dep := pkg.Imports[p]; dep != nil && strings.HasPrefix(p, "go.laravel.com/") {
			in.imports[dep.Name] = p
			if i.Name != nil {
				in.imports[i.Name.Name] = p
			}
		}
	}

	return in
}

// key names a function, type, method, or field that e refers to, without a
// pointer or type arguments. A function or a type is its package's path and
// its name. The type of a method's or field's value isn't known, so an
// exported one is only its name, such as .Message, and matches that of any
// package, while one that isn't exported matches only its own package's.
func (in file) key(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return in.pkgPath + "." + e.Name
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok && in.imports[x.Name] != "" {
			return in.imports[x.Name] + "." + e.Sel.Name
		}

		return in.member(e.Sel.Name)
	case *ast.StarExpr:
		return in.key(e.X)
	case *ast.ParenExpr:
		return in.key(e.X)
	case *ast.IndexExpr:
		return in.key(e.X)
	case *ast.IndexListExpr:
		return in.key(e.X)
	}

	return ""
}

func (in file) member(name string) string {
	if ast.IsExported(name) {
		return "." + name
	}

	return in.pkgPath + "." + name
}

// declared is the key of the function or method fd.
func (in file) declared(fd *ast.FuncDecl) string {
	if fd.Recv != nil {
		return in.member(fd.Name.Name)
	}

	return in.key(fd.Name)
}

// element gives an element of a composite literal: its value, and the key
// of its field, or "" when it has none.
func element(in file, elt ast.Expr) (value ast.Expr, key string) {
	kv, ok := elt.(*ast.KeyValueExpr)
	if !ok {
		return elt, ""
	}
	if id, ok := kv.Key.(*ast.Ident); ok {
		return kv.Value, in.member(id.Name)
	}

	return kv.Value, ""
}

// readRecorder adds fd when it is a recorder, and the field it writes. A
// recorder writes words its caller gives: it passes a string parameter to
// fmt.Sprintf and writes the result to a field, as Task.fail does, or in the
// first argument of a formatter whose result is an error or a panic: the
// call of fmt.Errorf or errors.New itself, the argument of panic, or a
// value in a composite literal of an error type, as console.Usagef gives
// &UsageError{fmt.Sprintf(format, args...)}. Or it gives such a literal its
// parameter as a message field, as validation's Field.Fail gives
// &Failure{Message: message}.
func (w words) readRecorder(in file, fd *ast.FuncDecl) {
	// params are the names of the string parameters, and "" for any other.
	var params []string
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			name := ""
			if types.ExprString(field.Type) == "string" {
				name = id.Name
			}
			params = append(params, name)
		}
	}
	// record adds fd for each parameter that e holds.
	record := func(e ast.Expr) (found bool) {
		ast.Inspect(e, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && slices.Contains(params, id.Name) {
				found = true
				if i, fun := slices.Index(params, id.Name), in.declared(fd); !slices.Contains(w.recorders[fun], i) {
					w.recorders[fun] = append(w.recorders[fun], i)
				}
			}

			return true
		})

		return found
	}
	// recordFormat adds fd when e formats words that hold a parameter.
	recordFormat := func(e ast.Expr) {
		if call, ok := e.(*ast.CallExpr); ok && len(call.Args) > 0 && slices.Contains(formatters, types.ExprString(call.Fun)) {
			record(call.Args[0])
		}
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			switch types.ExprString(n.Fun) {
			case "fmt.Errorf", "errors.New":
				recordFormat(n)
			case "panic":
				recordFormat(n.Args[0])
			}
		case *ast.CompositeLit:
			if !w.errorTypes[in.key(n.Type)] {
				break
			}
			for _, elt := range n.Elts {
				value, key := element(in, elt)
				recordFormat(value)
				if _, ok := value.(*ast.Ident); ok && w.messageFields[key] {
					record(value)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if _, ok := lhs.(*ast.SelectorExpr); !ok || len(n.Lhs) != len(n.Rhs) {
					continue
				}
				call, ok := n.Rhs[i].(*ast.CallExpr)
				if !ok || types.ExprString(call.Fun) != "fmt.Sprintf" {
					continue
				}
				if i := slices.IndexFunc(call.Args, func(arg ast.Expr) bool { return slices.Contains(params, types.ExprString(arg)) }); i >= 0 {
					w.fields[in.key(lhs)] = record(call.Args[i])
				}
			}
		}

		return true
	})
}

// carried gives the variables of d that the last verb of an error or a
// panic takes, by name. When the words go on after that verb, as in "%q is
// given, but %q before it isn't", the verb takes a value, not words.
func (w words) carried(in file, d ast.Decl) map[string]bool {
	out := map[string]bool{}
	ast.Inspect(d, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && len(call.Args) > 0 {
			if len(w.recorders[in.key(call.Fun)]) > 0 || slices.Contains(formatters, types.ExprString(call.Fun)) {
				args, last := call.Args[:len(call.Args)-1], call.Args[len(call.Args)-1]
				goesOn := slices.ContainsFunc(args, func(e ast.Expr) bool { return message(e) && !lastVerbRE.MatchString(format(e)) })
				if id, ok := last.(*ast.Ident); ok && !goesOn {
					out[id.Name] = true
				}
			}
		}

		return true
	})

	return out
}

// empty reports whether e is the literal "".
func empty(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)

	return ok && lit.Kind == token.STRING && len(lit.Value) == 2
}

// isErrorMethod reports whether fd is a method Error() string.
func isErrorMethod(fd *ast.FuncDecl) bool {
	if fd.Recv == nil || fd.Name.Name != "Error" || fd.Type.Params.NumFields() != 0 || fd.Type.Results.NumFields() != 1 {
		return false
	}
	id, ok := fd.Type.Results.List[0].Type.(*ast.Ident)

	return ok && id.Name == "string"
}

// readErrorMethod adds the type whose Error method fd is, and the fields
// that fd returns whole: as a result, as an argument of a call in a result,
// such as cmp.Or(f.Message, "x"), or as a variable it starts from, such as
// text := e.message.
func (w words) readErrorMethod(in file, fd *ast.FuncDecl) {
	if !isErrorMethod(fd) {
		return
	}
	w.errorTypes[in.key(fd.Recv.List[0].Type)] = true
	whole := func(e ast.Expr) {
		if _, ok := e.(*ast.SelectorExpr); ok {
			w.messageFields[in.key(e)] = true
		}
	}
	for _, e := range returnedWhole(fd) {
		whole(e)
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if n, ok := n.(*ast.AssignStmt); ok && n.Tok == token.DEFINE {
			for _, r := range n.Rhs {
				whole(r)
			}
		}

		return true
	})
}

// returnedWhole gives the expressions that the Error method fd returns
// whole: each result, and each argument of a call in a result, unless the
// call is fmt's.
func returnedWhole(fd *ast.FuncDecl) (out []ast.Expr) {
	ast.Inspect(fd, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok {
			for _, r := range ret.Results {
				out = append(out, r)
				if call, ok := r.(*ast.CallExpr); ok && !strings.HasPrefix(types.ExprString(call.Fun), "fmt.") {
					out = append(out, call.Args...)
				}
			}
		}

		return true
	})

	return out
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

// wrapping reports whether the message e, whose verbs take args, wraps
// other words: whether its last verb is %w, or its last part is a holder,
// an error's Error(), or an error, which is a variable named err.
func wrapping(e ast.Expr, args []ast.Expr, holders []string) bool {
	carries := func(e ast.Expr) bool {
		return errorText(e) || slices.Contains(append(holders, "err"), types.ExprString(e))
	}
	switch e := e.(type) {
	case *ast.BinaryExpr:
		if len(args) == 0 {
			return e.Op == token.ADD && carries(e.Y)
		}
	case *ast.CallExpr:
		switch types.ExprString(e.Fun) {
		case "fmt.Sprintf", "fmt.Errorf":
			return wrapping(e.Args[0], e.Args[1:], holders)
		}
	}
	verb := lastVerbRE.FindString(format(e))

	return verb != "" && len(args) > 0 && (strings.HasSuffix(verb, "w") || carries(args[len(args)-1]))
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
	"aliasedwork":      "backgroundctx",
	"aliasedinput":     "rawinput",
	"aliasedresponse":  "webresponse",
	"aliasedroutes":    "routetable",
	"aliasedurls":      "routeurl",
	"aliasedchannels":  "broadcastchannel",
	"aliasedquery":     "modelcolumn",
	"linked":           "routetable",
	"linkedpackage":    "routetable",
	"packaged":         "authconfig",
	"added":            "authconfig",
	"enlisted":         "authconfig",
	"ciphers":          "cryptconfig",
	"rounds":           "cryptconfig",
	"cors":             "corsorigin",
	"outside":          "routetable",
	"signedlinks":      "routeurl",
	"linker":           "routeurl",
	"signer":           "routeurl",
	"uploadname":       "storagepath",
	"uploadform":       "storagepath",
	"profileform":      "storagepath",
	"pointedform":      "storagepath",
	"column":           "modelcolumn",
	"relation":         "modelrelation",
	"tag":              "modeltag",
	"models":           "modeltag",
	"held":             "modelwrite",
	"absent":           "modelwrite",
	"iterated":         "dbquery",
	"paged":            "dbquery",
	"encrypted":        "modelcolumn",
	"qualified":        "modelcolumn",
	"unwritten":        "modelwrite",
	"debounced":        "queuejob",
	"userless":         "queuejob",
	"dates":            "dateformat",
	"requested":        "modelwrite",
	"server":           "modelwrite",
	"cron":             "schedule",
	"tick":             "schedule",
	"task":             "schedule",
	"regex":            "validationrule",
	"sometimes":        "validationform",
	"naming":           "validationform",
	"signature":        "validationform",
	"embed":            "validationform",
	"faker":            "faker",
	"given":            "validationform",
	"nested":           "validationform",
	"order":            "validationform",
	"own":              "validationform",
	"request":          "validationform",
	"operator":         "dbquery",
	"command":          "validationform",
	"each":             "validationrule",
	"pointer":          "validationrule",
	"bounds":           "validationrule",
	"custom":           "validationrule",
	"selfsame":         "validationrule",
	"untext":           "validationrule",
	"list":             "dbquery",
	"embedding":        "dbquery",
	"destination":      "dbquery",
	"write":            "dbquery",
	"upserted":         "dbquery",
	"aliasedlock":      "dbquery",
	"rows":             "dbquery",
	"bound":            "dbquery",
	"cursor":           "dbquery",
	"defaults":         "dbmigrate",
	"blueprint":        "dbmigrate",
	"placed":           "dbmigrate",
	"online":           "dbmigrate",
	"seeded":           "dbmigrate",
	"refused":          "dbmigrate",
	"migrations":       "dbmigrate",
	"transaction":      "dbtransaction",
	"background":       "backgroundctx",
	"registered":       "servicetype",
	"valuedapp":        "servicetype",
	"pointedapp":       "servicetype",
	"handledapp":       "servicetype",
	"plainly/inline":   "servicetype",
	"prompted":         "consoleprompt",
	"never":            "schedule",
	"due":              "schedule",
	"commandline":      "schedule",
	"memo":             "droppedresult",
	"writing":          "sharedwrite",
	"keyed":            "sharedwrite",
	"marked":           "consolemarkup",
	"abandoned":        "workflow",
	"ignored":          "consolecommand",
	"misdeclared":      "consolecommand",
	"copied":           "consolecommand",
	"paired":           "logattr",
	"outlived":         "backgroundctx",
	"streamed":         "backgroundctx",
	"settings":         "aiagent",
	"threaded":         "aiagent",
	"lacking":          "aiagent",
	"delegated":        "aiagent",
	"typed":            "aischema",
	"leaving":          "aischema",
	"path":             "routetable",
	"table":            "routetable",
	"conflict":         "routetable",
	"constraint":       "routetable",
	"builder":          "droppedresult",
	"database":         "validationrule",
	"dated":            "validationrule",
	"distinct":         "validationrule",
	"upload":           "validationrule",
	"size":             "validationrule",
	"moment":           "validationrule",
	"layout":           "validationrule",
	"delimiter":        "validationrule",
	"params":           "routeurl",
	"handled":          "routetable",
	"mounts":           "routetable",
	"named":            "routeurl",
	"bootstrap":        "routeurl",
	"feature":          "routeurl",
	"twice":            "routeurl",
	"routes":           "routeurl",
	"shop":             "routeurl",
	"open":             "routeurl",
	"start":            "routeurl",
	"authorize":        "webform",
	"binding":          "webform",
	"target":           "webform",
	"literal":          "middlewareexclusion",
	"serving":          "middlewareexclusion",
	"failnil":          "webresponse",
	"missing":          "dbnotfound",
	"status":           "webresponse",
	"holes":            "rawinput",
	"hashed":           "slackaction",
	"configured":       "slackaction",
	"unanswered":       "routetable",
	"arguments":        "consolecommand",
	"headprop":         "inertiapage",
	"propfunc":         "inertiapage",
	"shape":            "inertiapage",
	"unfilled":         "inertiapage",
	"title":            "inertiapage",
	"remembered":       "sessionvalue",
	"handle":           "queuejob",
	"optional":         "queuejob",
	"boot":             "queuejob",
	"released":         "queuejob",
	"unknown":          "queuejob",
	"listing":          "queuejob",
	"listed":           "workflow",
	"started":          "workflow",
	"uncalled":         "workflow",
	"repeated":         "workflow",
	"unstarted":        "workflow",
	"concurrent":       "workflow",
	"worker":           "workflow",
	"flowsignature":    "workflow",
	"jobsignature":     "queuejob",
	"callback":         "queuejob",
	"uncaught":         "queuejob",
	"pointed":          "queuejob",
	"onlypointer":      "queuejob",
	"onlypointerflow":  "workflow",
	"disallowed":       "event",
	"unread":           "queuejob",
	"enclosed":         "queuejob",
	"instep":           "workflow",
	"wholemodel":       "workflow",
	"roster":           "workflow",
	"user":             "authuser",
	"unenforced":       "authresult",
	"scopeless":        "authresult",
	"revoked":          "authresult",
	"enrolling":        "authconfig",
	"unasked":          "webform",
	"unrun":            "webform",
	"publisher":        "webform",
	"untagged":         "webform",
	"committed":        "webresponse",
	"unshown":          "webresponse",
	"bare":             "appcontext",
	"startup":          "appcontext",
	"disk":             "storagepath",
	"decimal":          "numeric",
	"rate":             "numeric",
	"locked":           "cachelock",
	"closed":           "redisclient",
	"daemon":           "redisclient",
	"unitless":         "durationunit",
	"delayed":          "queuemessage",
	"stacks":           "authconfig",
	"stacksapp":        "authconfig",
	"single":           "authconfig",
	"singleapp":        "authconfig",
	"providers":        "authconfig",
	"verifyapp":        "authconfig",
	"misspelledapp":    "modelcolumn",
	"unmailedapp":      "modelcolumn",
	"unkeyedapp":       "modelcolumn",
	"providedapp":      "modelcolumn",
	"namedapp":         "modelcolumn",
	"ownapp":           "modelcolumn",
	"uncolumnedapp":    "modelcolumn",
	"unfieldedapp":     "modelcolumn",
	"wrappedupdateapp": "modelcolumn",
	"promotedapp":      "modelcolumn",
	"mistaken":         "authconfig",
	"unguardedapp":     "authconfig",
	"bearerapp":        "authconfig",
	"kiosk":            "authconfig",
	"mixed":            "authconfig",
	"mailbody":         "mailbody",
	"outbox":           "mailbody",
	"clicked":          "slackaction",
	"routed":           "slackaction",
	"empty":            "slackaction",
	"above":            "slackaction",
	"unbound":          "appcontext",
	"library":          "appcontext",
	"program":          "appcontext",
	"channel":          "notification",
	"ondemand":         "notification",
	"ownchannel":       "notification",
	"encode":           "jsontype",
	"restored":         "jsontype",
	"stepped":          "jsontype",
	"hidden":           "jsontype",
	"fetched":          "jsontype",
	"cached":           "jsontype",
	"posted":           "jsontype",
	"answered":         "jsontype",
	"sessioned":        "jsontype",
	"jsoncolumn":       "jsontype",
	"flagged":          "jsontype",
	"broadcasted":      "jsontype",
	"acted":            "jsontype",
	"carried":          "jsontype",
	"mailed":           "jsontype",
	"method":           "event",
	"listener":         "event",
	"pattern":          "broadcastchannel",
	"subscribed":       "broadcastchannel",
	"authorized":       "broadcastchannel",
	"shadowed":         "broadcastchannel",
	"signedin":         "event",
	"tags":             "searchmodel",
	"searchable":       "searchmodel",
	"hooks":            "searchmodel",
	"reindex":          "searchmodel",
	"columns":          "searchquery",
	"ranked":           "searchquery",
	"limited":          "searchquery",
	"filtered":         "searchmodel",
	"stored":           "userpassword",
	"exposed":          "userpassword",
	"claimed":          "userpassword",
	"whole":            "userpassword",
	"loosens":          "middlewarestack",
	"untrustedapp":     "middlewarestack",
	"untrustedcommand": "middlewarestack",
	"untrustedstart":   "middlewarestack",
	"untrustedworker":  "middlewarestack",
	"kit":              "middlewarestack",
	"inline":           "middlewarestack",
	"stripped":         "middlewarestack",
	"statefulapp":      "middlewarestack",
	"statelessapp":     "middlewarestack",
	"assigned":         "middlewarestack",
	"dropped":          "httpresult",
	"chosen":           "httpresult",
	"unheard":          "httpresult",
	"notifier":         "httpresult",
	"limits":           "aiagent",
	"pages":            "translation",
	"replayed":         "workflow",
	"expired":          "workflow",
	"scoped":           "middlewareexclusion",
	"replaced":         "searchquery",

	// By the last two elements, since other areas have a package of this name.
	"doubled/bootstrap": "authconfig",
	"guards/aliased":    "authconfig",
}

// silent are the fixture packages whose wants are in our words, since the
// framework says nothing, or not what is wrong, so SITES.md has no row with
// their words. The oracle shows instead what the framework does for each. The
// wants of conflict are in the words of net/http, which routing/table.go:234
// forwards, and its row has only "%v". Those of migrations are in the words of
// a warning that migrate:status prints, which is no error, so it has no row. The
// oracle compares both. Those of transaction are in the words of txbypass. Those
// of routes have a call's place after the framework's words, whose rows the wants
// of named account for. Those of aliasedroutes and aliasedurls are short forms of
// wants of table, unanswered, handled, and named, for types with other names. Those of
// literal and serving are middlewareexclusion's own. Those of mistaken and
// doubled/bootstrap are the words of several analyzers, each of which has its rows from its
// own fixtures.
var silent = []string{
	"aliasedwork",
	"aliasedinput",
	"aliasedresponse",
	"aliasedchannels",
	"aliasedroutes",
	"aliasedurls",
	"iterated",
	"paged",
	"encrypted",
	"qualified",
	"unwritten",
	"cors",
	"outside",
	"linker",
	"signer",
	"uploadname",
	"uploadform",
	"builder",
	"propfunc",
	"unfilled",
	"debounced",
	"userless",
	"dates",
	"handle",
	"optional",
	"started",
	"uncalled",
	"user",
	"database",
	"dated",
	"distinct",
	"upload",
	"size",
	"layout",
	"delimiter",
	"routes",
	"background",
	"encode",
	"restored",
	"stepped",
	"method",
	"listener",
	"reindex",
	"subscribed",
	"authorized",
	"released",
	"ignored",
	"copied",
	"bound",
	"paired",
	"jobsignature",
	"flowsignature",
	"pointed",
	"onlypointer",
	"onlypointerflow",
	"shadowed",
	"signedin",
	"locked",
	"closed",
	"daemon",
	"unitless",
	"delayed",
	"clicked",
	"routed",
	"empty",
	"above",
	"handled",
	"mounts",
	"placed",
	"aliasedlock",
	"online",
	"seeded",
	"unenforced",
	"scopeless",
	"enrolling",
	"stored",
	"exposed",
	"claimed",
	"whole",
	"loosens",
	"kit",
	"inline",
	"stripped",
	"statefulapp",
	"statelessapp",
	"assigned",
	"dropped",
	"chosen",
	"unheard",
	"notifier",
	"unasked",
	"limited",
	"filtered",
	"held",
	"requested",
	"server",
	"unread",
	"remembered",
	"wholemodel",
	"hidden",
	"conflict",
	"migrations",
	"transaction",
	"lookup",
	"enrolled",
	"mailbody",
	"outbox",
	"literal",
	"serving",
	"writing",
	"bounds",
	"custom",
	"selfsame",
	"untext",
	"never",
	"commandline",
	"memo",
	"marked",
	"abandoned",
	"streamed",
	"settings",
	"delegated",
	"threaded",
	"typed",
	"leaving",
	"missing",
	"status",
	"holes",
	"hashed",
	"configured",
	"unanswered",
	"arguments",
	"limits",
	"pages",
	"absent",
	"unrun",
	"publisher",
	"untagged",
	"committed",
	"unshown",
	"due",
	"replaced",
	"keyed",
	"fetched",
	"replayed",
	"expired",
	"scoped",
	"cached",
	"posted",
	"answered",
	"sessioned",
	"jsoncolumn",
	"flagged",
	"broadcasted",
	"acted",
	"carried",
	"mailed",
	"stacks",
	"stacksapp",
	"added",
	"rounds",
	"mistaken",
	"doubled/bootstrap",
}

// patternRE matches one pattern of a want, and wantRE a want: its
// patterns, each a Go string, such as // want `a` "b".
var (
	patternRE = regexp.MustCompile("`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\"")
	wantRE    = regexp.MustCompile(`// want ((?:(?:` + patternRE.String() + `)[ \t]*)+)`)
	// temporaryRE matches the name of a folder that a test makes in testdata.
	temporaryRE = regexp.MustCompile(`^_(readme|overview)[0-9]+$`)
)

// readWants gives each pattern of each analyzer's wants in testdata, but for
// those of the silent packages, as literal text: a pattern is a regexp of the
// framework's message, and its escapes are dropped, and its hint, and the mark of the
// message's end.
func readWants(root string) (map[string][]string, error) {
	out := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		// The tests of internal/readme, which may run at the same time, make and
		// remove folders of these names.
		if d != nil && d.IsDir() && temporaryRE.MatchString(d.Name()) {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.Contains(path, string(filepath.Separator)+"oracle"+string(filepath.Separator)) {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range wantRE.FindAllStringSubmatch(string(src), -1) {
			// Several areas have a package bootstrap, so the folder around one may tell which.
			dir := filepath.Dir(path)
			pkg := filepath.Base(filepath.Dir(dir)) + "/" + filepath.Base(dir)
			if fixtures[pkg] == "" {
				pkg = filepath.Base(dir)
			}
			analyzer, ok := fixtures[pkg]
			if !ok {
				return fmt.Errorf("%s holds a want, but its package isn't in fixtures", path)
			}
			if slices.Contains(silent, pkg) {
				continue
			}
			for _, p := range patternRE.FindAllString(m[1], -1) {
				pattern := p[1 : len(p)-1]
				if p[0] == '"' {
					pattern, _ = strconv.Unquote(p)
				}
				pattern, err := want.Hintless(pattern)
				if err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
				out[analyzer] = append(out[analyzer], regexp.MustCompile(`\\(.)`).ReplaceAllString(strings.TrimSuffix(pattern, "$"), "$1"))
			}
		}

		return nil
	})

	return out, err
}

var verbRE = regexp.MustCompile(`%(\[[0-9]+\])?[-+# 0]*[0-9]*(\.[0-9]+)?[a-zA-Z]`)

// prefixRE matches the start of a format that the reports leave out: a
// package's prefix, such as "db: ", or the place and the route that start a
// line of routing's error.
var prefixRE = regexp.MustCompile(`^(?:[a-z]+|%s: %s): `)

// instance gives a regexp that matches the words of format with any
// values, without what prefixRE matches. The reports keep the start of
// mustCompile, which names no package of the framework.
func instance(format string) *regexp.Regexp {
	if format != mustCompile {
		format = prefixRE.ReplaceAllString(format, "")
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
			if !reportedBy(r, analyzer) || r.site.format != refusedPath && !letterRE.MatchString(verbRE.ReplaceAllString(prefixRE.ReplaceAllString(r.site.format, ""), "")) {
				continue
			}
			if wraps[r.site] && r.site.format != matches {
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
	for _, p := range checked {
		deps = append(deps, imported(p, seen)...)
	}
	slices.SortFunc(deps, func(a, b *packages.Package) int { return strings.Compare(a.PkgPath, b.PkgPath) })

	return append(slices.Clone(checked), deps...)
}

// imported gives every go.laravel.com package that p imports, directly or
// not, except those seen, and adds them to seen.
func imported(p *packages.Package, seen map[string]bool) (deps []*packages.Package) {
	for importPath, dep := range p.Imports {
		if strings.HasPrefix(importPath, "go.laravel.com/") && !seen[importPath] {
			seen[importPath] = true
			deps = append(append(deps, dep), imported(dep, seen)...)
		}
	}

	return deps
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
// each site of model, factory, schedule, task, auth, validation/rule, routing,
// middleware, queue, workflow, search, notification, sms, slack, console, ai, the root package, and the
// go.laravel.com packages the others import, and no row for a site that isn't there. Each want of the fixtures is the
// words of a Reported row, but for those of the silent packages.
func TestEverySiteHasARow(t *testing.T) {
	var sites []site
	var errs []string
	wraps := map[site]bool{}
	// One load, so that what the packages import is in memory once.
	framed := map[string]*packages.Package{}
	for _, pkg := range framework.All(t) {
		framed[pkg.PkgPath] = pkg
	}
	root := framed["go.laravel.com"]
	var checked []*packages.Package
	for _, name := range []string{"model", "factory", "schedule", "task", "auth", "validation/rule", "routing", "middleware", "queue", "workflow", "notification", "sms", "slack", "console", "search", "ai"} {
		checked = append(checked, framed["go.laravel.com/"+name])
	}
	pkgs := listed(checked, root)
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		seen[pkg.PkgPath] = true
	}
	words := wordsOf(append(slices.Clone(pkgs), imported(root, seen)...))
	for _, pkg := range pkgs {
		s, w, e := enumerate(pkg, words)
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

// recorderSource has a recorder that writes a field, fail, and ones that
// format their parameter, failErr, reject, and errorf, holders, writes to
// the recorder's field outside it, and error types.
const recorderSource = `package schedule

import (
	"cmp"
	"errors"
	"fmt"

	term "go.laravel.com/console"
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

func usageErrors() []error {
	return []error{term.Usagef("r %d", 1), term.Fail[int]("s"), &term.UsageError{Message: "t"}, term.Field{}.Refuse("u")}
}

func ticks(t *Task, err error) error {
	problem, name := "", ""
	if name == "" {
		problem = "v"
	}
	t.fail("w %d: %v", 1, err)
	return fmt.Errorf("x %q %s", name, problem)
}

type text string

func (t text) Error() string { return string(t) }

const typed text = "y"

var converted = text("z")

var value = errors.New

func missing(name string) error {
	first := ""
	first = cmp.Or(first, name)
	return fmt.Errorf("q %q before it", first)
}

type answer struct{ status int }

func (a answer) Error() string {
	built := fmt.Sprintf("aa %d", a.status)
	body := "not returned"
	if a.status > 0 {
		built += ": " + body
	}
	return built
}

func compiled(pattern string) *regexp.Regexp {
	_ = regexp.MustCompile("bb")
	return regexp.MustCompile(pattern)
}

func scan(dst, checked, typed, described any, kept *int) {
	value := reflect.ValueOf(dst)
	_ = value.Elem()
	_ = reflect.ValueOf(dst).Elem()
	target := reflect.ValueOf(checked)
	if target.Kind() == reflect.Pointer {
		_ = target.Elem()
	}
	_ = reflect.ValueOf(kept).Elem()
	if reflect.TypeOf(typed) == reflect.TypeFor[*int]() {
		_ = reflect.ValueOf(typed).Elem()
	}
	v := reflect.ValueOf(described)
	if v.Type() == reflect.TypeFor[*int]() {
		_ = v.Elem()
	}
}
`

// consoleSource is a package that recorderSource imports, with recorders
// and an error type of its own. Its method fail isn't the Task's.
const consoleSource = `package console

import wrapped "fmt"

type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

func Usagef(format string, args ...any) error { return &UsageError{fmt.Sprintf(format, args...)} }

func Fail[T any](text string) error { return errors.New(text) }

type Field struct{}

func (Field) Refuse(message string) error { return &UsageError{Message: message} }

func (Field) fail(at int, text string) error { return errors.New(text) }
`

func TestEnumerateFindsRecorders(t *testing.T) {
	fset := token.NewFileSet()
	parse := func(name, source string) []*ast.File {
		f, err := parser.ParseFile(fset, name, source, 0)
		if err != nil {
			t.Fatal(err)
		}

		return []*ast.File{f}
	}
	console := &packages.Package{Name: "console", PkgPath: "go.laravel.com/console", Fset: fset, Syntax: parse("console.go", consoleSource)}
	schedule := &packages.Package{
		PkgPath: "go.laravel.com/schedule", Fset: fset, Syntax: parse("task.go", recorderSource),
		Imports: map[string]*packages.Package{console.PkgPath: console},
	}
	words := wordsOf([]*packages.Package{console, schedule})
	sites, wraps, errs := enumerate(schedule, words)
	if _, _, consoleErrs := enumerate(console, words); !slices.Equal(consoleErrs, []string{`console/console.go:3 imports "fmt" as wrapped, so SITES.md would miss the words it writes`}) {
		t.Errorf("the errors of console are %q", consoleErrs)
	}
	at := func(line int, kind, format string) site {
		return site{fmt.Sprintf("schedule/task.go:%d", line), kind, format}
	}
	want := []site{
		at(22, "error", "%v"), at(29, "error", "a"), at(31, "error", "b %d"), at(32, "error", "c: %s"), at(38, "error", "x"), at(39, "error", "d: %s"),
		at(43, "error", "e %s"), at(44, "error", "f"), at(48, "panic", "j %d"), at(48, "error", "j %d"),
		at(53, "error", "the %v rule failed"), at(60, "error", "%v\n\nUsage: %v"),
		at(66, "error", "k %s"), at(67, "error", "l"), at(67, "error", "m %d"), at(67, "error", "line"), at(67, "error", "n: %w"),
		at(71, "error", "line"), at(75, "error", "schedule: %v"), at(79, "error", "o %s"), at(79, "error", "p %d"),
		at(83, "error", "r %d"), at(83, "error", "s"), at(83, "error", "t"), at(83, "error", "u"),
		at(89, "error", "v"), at(91, "error", "w %d: %v"), at(92, "error", "x %q %s"), at(99, "error", "y"), at(101, "error", "z"),
		at(108, "error", "q %q before it"), at(114, "error", "aa %d"), at(117, "error", ": %v"), at(124, "panic", "regexp: Compile(%v): %v"),
		at(129, "panic", "reflect: call of reflect.Value.Elem on %v Value"), at(130, "panic", "reflect: call of reflect.Value.Elem on %v Value"),
	}
	if !slices.Equal(sites, want) {
		t.Errorf("the sites are %v, want %v", sites, want)
	}
	if wantWraps := []site{at(32, "error", "c: %s"), at(39, "error", "d: %s"), at(67, "error", "n: %w"), at(91, "error", "w %d: %v"), at(92, "error", "x %q %s")}; !maps.Equal(wraps, maps.Collect(func(yield func(site, bool) bool) {
		for _, s := range wantWraps {
			yield(s, true)
		}
	})) {
		t.Errorf("the sites that wrap are %v, want %v", wraps, wantWraps)
	}
	wantErrs := []string{
		"schedule/task.go:37 gives the holder problem a value that isn't a message, so SITES.md would miss the words it writes",
		"schedule/task.go:45 writes invalid outside a recorder, so SITES.md would miss the words it writes",
		"schedule/task.go:46 writes invalid outside a recorder, so SITES.md would miss the words it writes",
		"schedule/task.go:47 sets invalid in a composite literal outside a recorder, so SITES.md would miss the words it writes",
		"schedule/task.go:103 uses errors.New as a value, so SITES.md would miss the words it writes",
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
	cron := site{"schedule/cron.go:55", "error", "the cron expression %q: %w"}
	rows := []row{
		{1, task, "Reported", "schedule: T1"},
		{2, cron, "Reported", "schedule: T1"},
		{3, site{"schedule/cron.go:145", "error", "the %s %q isn't from %d to %d"}, "Reported", "schedule: T4"},
		{4, site{"schedule/task.go:279", "error", "the application has no command named %s"}, "Missed", "#11"},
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
