// Package unread checks the writes over HTTP whose response is dropped, so that a status
// that refuses them goes unnoticed.
package unread

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	httpPath    = "go.laravel.com/httpclient"
	laravelPath = "go.laravel.com"

	words = "a status such as 500 from %s goes unnoticed, since the response is dropped and the error is nil for any status: %s"
)

// writes are the methods that change something on the server.
var writes = []string{"Post", "Put", "Patch"}

// quiet are the options of a client that fail a refused request, or that may.
var quiet = []string{"EnsureSuccessful", "Retry", "AfterResponse", "Transport", "CheckRedirect"}

// A Fact is what a package, and all those that it imports, say of the client of an
// application. A driver gives a package only the facts of its direct imports, so each has the
// rest too.
type Fact struct {
	// Customized is whether one of them names laravel.Options.HTTP, which may give the
	// client options that fail a refused request.
	Customized bool
	// Application is whether one of them makes one, with a laravel.Options.
	Application bool
	// Writes are those with the client of the application, whose response is dropped.
	Writes []Write
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Write is a call whose response the code drops.
type Write struct {
	// Package is the path of the package that has the call, Place the call's file and line,
	// Method what it calls, and Fix what to call.
	Package, Place, Method, Fix string
	at                          token.Pos
}

// Analyzer records the Fact of each package, and gives its Reports. A client that
// httpclient.New makes has no options of the application, so a write with it is reported
// where it is. Any other is reported in the program, package main, which has all the others
// below it: only there it is known that no package sets the client up.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelunread",
	Doc:        "find the writes over HTTP whose response is dropped, and the packages that set laravel.Options.HTTP",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[program.Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
}

// Run reports each write whose response the code drops.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(program.Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports program.Reports) {
	if program.ReadsOptions(pass.Pkg) {
		return nil
	}
	var fact Fact
	for _, f := range program.Facts(pass) {
		below := f.Fact.(*Fact)
		fact.Customized = fact.Customized || below.Customized
		fact.Application = fact.Application || below.Application
		fact.Writes = append(fact.Writes, below.Writes...)
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	customized, application := options(pass, in)
	fact.Customized = fact.Customized || customized
	fact.Application = fact.Application || application
	report := func(pos token.Pos, w Write, place string) {
		reports = append(reports, analysis.Diagnostic{Pos: pos, Message: fmt.Sprintf(words, place, w.Fix)})
	}
	alone, shared := dropped(pass, in)
	for _, w := range alone {
		report(w.at, w, "this "+w.Method)
	}
	fact.Writes = append(fact.Writes, shared...)
	slices.SortFunc(fact.Writes, func(a, b Write) int { return strings.Compare(a.Place, b.Place) })
	// Two imports may know of one write.
	fact.Writes = slices.CompactFunc(fact.Writes, func(a, b Write) bool { return a.Place == b.Place })
	if fact.Customized {
		fact.Writes = nil
	}
	if fact.Customized || fact.Application || len(fact.Writes) > 0 {
		pass.ExportPackageFact(&fact)
	}
	main := program.Main(pass.Pkg)
	if main == nil || !fact.Application {
		return reports
	}
	for _, w := range fact.Writes {
		if w.Package == pass.Pkg.Path() {
			report(w.at, w, "this "+w.Method)
		} else if hint.Ours(pass, types.NewPackage(w.Package, "")) {
			report(main.Pos(), w, "the "+w.Method+" at "+w.Place)
		}
	}

	return reports
}

// options reports whether the package names the HTTP option of an application, and whether
// it makes the options of one. It reads no test.
func options(pass *analysis.Pass, in *inspector.Inspector) (customized, application bool) {
	if !pathvalue.Reaches(pass.Pkg) {
		return false, false
	}
	tests := testfile.Of(pass)
	for n := range in.PreorderSeq((*ast.Ident)(nil), (*ast.CompositeLit)(nil)) {
		if tests.Has(n.Pos()) {
			continue
		}
		switch n := n.(type) {
		case *ast.Ident:
			customized = customized || program.Option(pass.TypesInfo, n) == "HTTP"
		case *ast.CompositeLit:
			application = application || len(n.Elts) > 0 && typename.Is(pass.TypesInfo.TypeOf(n), laravelPath+".Options")
		}
	}

	return customized, application
}

// dropped gives the writes of the package whose response the code drops: those with a client
// of httpclient.New, and those with the client of the application.
func dropped(pass *analysis.Pass, in *inspector.Inspector) (alone, shared []Write) {
	if !pathvalue.Reaches(pass.Pkg) {
		return nil, nil
	}
	tests := testfile.Of(pass)
	for c := range in.Root().Preorder((*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil)) {
		var lhs []ast.Expr
		var rhs []ast.Expr
		switch n := c.Node().(type) {
		case *ast.AssignStmt:
			lhs, rhs = n.Lhs, n.Rhs
		case *ast.ValueSpec:
			rhs = n.Values
			for _, name := range n.Names {
				lhs = append(lhs, name)
			}
		}
		if len(lhs) != 2 || len(rhs) != 1 || !blank(lhs[0]) || blank(lhs[1]) {
			continue
		}
		call, ok := ast.Unparen(rhs[0]).(*ast.CallExpr)
		if !ok || tests.Has(call.Pos()) {
			continue
		}
		method := callee(pass, call)
		if method == nil || !slices.Contains(writes, method.Name()) {
			continue
		}
		app, ok := whole(pass, call)
		if !ok {
			continue
		}
		var body ast.Node
		var result *ast.FieldList
		for outer := range c.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
			switch fn := outer.Node().(type) {
			case *ast.FuncDecl:
				body, result = fn, fn.Type.Results
			case *ast.FuncLit:
				body, result = fn, fn.Type.Results
			}

			break
		}
		if body == nil || !read(pass, body, result, lhs[1]) {
			continue
		}
		name := method.Name()
		w := Write{Package: pass.Pkg.Path(), Place: program.Place(pass, call.Pos()), Method: name, Fix: "call EnsureSuccessful() before " + name, at: call.Pos()}
		if method.Signature().Recv() == nil {
			w.Fix = "call httpclient.EnsureSuccessful()." + name + " instead"
		}
		if app {
			shared = append(shared, w)
		} else {
			alone = append(alone, w)
		}
	}

	return alone, shared
}

func blank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)

	return ok && id.Name == "_"
}

// callee gives the function or method of httpclient that call calls.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != httpPath {
		return nil
	}

	return fn
}

// whole reports whether call's client is written whole from the package, with no option
// that may fail a refused request. It gives app when a function other than New starts the
// client, so that it has the options of the application's.
func whole(pass *analysis.Pass, call *ast.CallExpr) (app, ok bool) {
	for {
		fn := callee(pass, call)
		if fn == nil || slices.Contains(quiet, fn.Name()) {
			return false, false
		}
		if fn.Signature().Recv() == nil {
			return fn.Name() != "New", true
		}
		sel, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !isSelector || pass.TypesInfo.Selections[sel].Kind() != types.MethodVal {
			return false, false
		}
		if call, ok = ast.Unparen(sel.X).(*ast.CallExpr); !ok {
			return false, false
		}
	}
}

// read reports whether the function reads the error that e takes: it names it anywhere
// but in assignments to it or of it to _, or returns it by name.
func read(pass *analysis.Pass, fn ast.Node, results *ast.FieldList, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	if !ok {
		return true
	}
	v := pass.TypesInfo.ObjectOf(id)
	if results != nil {
		for _, field := range results.List {
			for _, name := range field.Names {
				if pass.TypesInfo.Defs[name] == v {
					return true
				}
			}
		}
	}
	// ignored are the places that name v and read nothing.
	ignored := map[*ast.Ident]bool{}
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if target, ok := lhs.(*ast.Ident); ok {
					ignored[target] = true
				}
				if n.Tok == token.ASSIGN && blank(lhs) && len(n.Lhs) == len(n.Rhs) {
					if source, ok := ast.Unparen(n.Rhs[i]).(*ast.Ident); ok {
						ignored[source] = true
					}
				}
			}
		case *ast.Ident:
			found = found || pass.TypesInfo.Uses[n] == v && !ignored[n]
		}

		return !found
	})

	return found
}
