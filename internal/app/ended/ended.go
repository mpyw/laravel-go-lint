// Package ended finds the functions that fail when the context that they are
// given has ended, or its transaction has, since they run a query or an HTTP
// request with it. Line numbers are those of go.laravel.com v0.5.0.
package ended

import (
	"cmp"
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// The types that hold a context that a function is given.
const (
	Context = "context.Context"
	Request = "*go.laravel.com/web.Request"
)

// Is reports whether t is the type that is written name.
func Is(t types.Type, name string) bool {
	return types.TypeString(types.Unalias(t), nil) == name
}

// A Need is a parameter of a function that must be a live context, or a request
// with one. Call is the framework's function that fails when it isn't, such as
// model.Create. Joins says that a query runs on the connection of the context, so
// that it fails when the transaction of the context has ended (db/tx.go:273).
type Need struct {
	Param int
	Call  string
	Joins bool
}

// A Fact holds the needs of a function of the application, so that a package
// knows those of the functions that it imports.
type Fact struct {
	Needs []Need
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Functions are the functions that a package can call, with their needs.
type Functions struct {
	info  *types.Info
	needs map[*types.Func][]Need
	decls map[*types.Func]*ast.FuncDecl
	// Sent are the calls of http.NewRequestWithContext whose request is sent.
	sent map[*ast.CallExpr]bool
}

// Analyzer records the Fact of each function, and gives the Functions of a
// package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelcontexts",
	Doc:        "find the functions that run a query or an HTTP request with the context that they are given",
	Run:        func(pass *analysis.Pass) (any, error) { return read(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[*Functions](),
}

func read(pass *analysis.Pass) *Functions {
	f := &Functions{pass.TypesInfo, map[*types.Func][]Need{}, map[*types.Func]*ast.FuncDecl{}, map[*ast.CallExpr]bool{}}
	for _, fact := range pass.AllObjectFacts() {
		f.needs[fact.Object.(*types.Func)] = fact.Fact.(*Fact).Needs
	}
	// Most packages reach no query, such as those of the standard library.
	reaches := len(f.needs) > 0 || slices.ContainsFunc(pass.Pkg.Imports(), ofFramework)
	if !reaches || ofFramework(pass.Pkg) {
		return f
	}
	var declared []*types.Func
	for _, file := range pass.Files {
		f.send(file)
		for _, decl := range file.Decls {
			if decl, ok := decl.(*ast.FuncDecl); ok && decl.Body != nil {
				fn := pass.TypesInfo.Defs[decl.Name].(*types.Func)
				f.decls[fn] = decl
				declared = append(declared, fn)
			}
		}
	}
	for _, fn := range declared {
		if needs := f.Needs(fn); len(needs) > 0 {
			pass.ExportObjectFact(fn, &Fact{needs})
		}
	}

	return f
}

// send adds to f.sent the calls in file whose request goes, as it is, to a client of
// net/http, which refuses one whose context has ended:
//
//	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
//	...
//	res, err := http.DefaultClient.Do(req)
func (f *Functions) send(file *ast.File) {
	made := map[types.Object]*ast.CallExpr{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			call, ok := n.Rhs[0].(*ast.CallExpr)
			id, _ := n.Lhs[0].(*ast.Ident)
			if v := f.info.Defs[id]; v != nil && ok && f.calls(call, "net/http.NewRequestWithContext") {
				made[v] = call
			}
		case *ast.CallExpr:
			args := entry.Args(f.info, n)
			// One call may give the client and the request.
			if len(args) == 0 || !f.calls(n, "(*net/http.Client).Do") {
				break
			}
			id, _ := args[0].(*ast.Ident)
			v := f.info.Uses[id]
			if call := made[v]; call != nil && !variable.Changed(f.info, file, v.(*types.Var)) {
				f.sent[call] = true
			}
		}

		return true
	})
}

// calls reports whether call is one of the function that is written name.
func (f *Functions) calls(call *ast.CallExpr, name string) bool {
	fn := typeutil.StaticCallee(f.info, call)

	return fn != nil && fn.FullName() == name
}

func ofFramework(pkg *types.Package) bool {
	return pkg.Path() == "go.laravel.com" || strings.HasPrefix(pkg.Path(), "go.laravel.com/")
}

// Needs returns the needs of fn. One of the application has those of the
// functions that its body calls with a parameter as it is, outside any function
// literal.
func (f *Functions) Needs(fn *types.Func) []Need {
	fn = fn.Origin()
	if needs, ok := f.needs[fn]; ok {
		return needs
	}
	if runs(fn) {
		// It isn't kept: analyzers that share f call Needs at once, when read has kept
		// those of every function here.
		return []Need{{Call: Name(fn)}}
	}
	decl := f.decls[fn]
	if decl == nil {
		return nil
	}
	// A function that calls itself needs what its other calls do.
	f.needs[fn] = nil
	params := slices.Collect(fn.Signature().Params().Variables())
	// One need for each parameter is enough: the first call is the one that fails. One for each call would double, or
	// more, with each function on the way to the query.
	calls, joins := make([]string, len(params)), make([]bool, len(params))
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			_, literal := n.(*ast.FuncLit)

			return !literal
		}
		for _, given := range f.Given(call) {
			i := slices.Index(params, f.Source(decl.Body, given.Arg))
			if i < 0 {
				continue
			}
			calls[i] = cmp.Or(calls[i], given.Call)
			joins[i] = joins[i] || given.Joins
		}

		return true
	})
	for i, call := range calls {
		if call != "" {
			f.needs[fn] = append(f.needs[fn], Need{i, call, joins[i]})
		}
	}

	return f.needs[fn]
}

// A Given is an argument of a call that must be a live context, or a request
// with one, by a need of the function called.
type Given struct {
	Need
	Arg ast.Expr
	To  *types.Func
}

// Given returns the arguments of call that must be live.
func (f *Functions) Given(call *ast.CallExpr) (given []Given) {
	fn := typeutil.StaticCallee(f.info, call)
	if fn == nil {
		return nil
	}
	args := entry.Args(f.info, call)
	if f.sent[call] {
		return []Given{{Need{Call: "http.Client.Do"}, args[0], fn}}
	}
	for _, need := range f.Needs(fn) {
		need.Joins = need.Joins || runs(fn) && f.joins(fn, call)
		// One call may give all the arguments, as in save(next()).
		if need.Param < len(args) {
			given = append(given, Given{need, args[need.Param], fn})
		}
	}

	return given
}

// joins reports whether call, of a function for which runs is true, runs its query
// on the connection of its context. One that has a receiver may have a connection
// of its own: a *db.DB, a query that On gives one (db/query.go:187), and one whose
// start isn't in the call.
func (f *Functions) joins(fn *types.Func, call *ast.CallExpr) bool {
	switch {
	case fn.Pkg().Path() == "go.laravel.com/httpclient" || fn.Name() == "CreateDatabase":
		return false
	case fn.Signature().Recv() == nil:
		return true
	}

	return f.Unbound(receiver(call))
}

// starts are the functions that start a query without a connection.
var starts = []string{"go.laravel.com/db.Table", "go.laravel.com/db.TableSub", "go.laravel.com/model.Query", "go.laravel.com/model.Related"}

// Unbound reports whether e is a query that runs on the connection of its context:
// calls of its methods, from one of starts, without On.
func (f *Functions) Unbound(e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(f.info, call)
	switch {
	case fn == nil || fn.Name() == "On":
		return false
	case fn.Signature().Recv() == nil:
		return slices.Contains(starts, fn.FullName())
	}

	return f.Unbound(receiver(call))
}

// receiver returns what a call of a method is on: the first selector's operand,
// as in q.Get(ctx) and q.Get[Order](ctx).
func receiver(call *ast.CallExpr) (on ast.Expr) {
	ast.Inspect(call.Fun, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && on == nil {
			on = sel.X
		}

		return on == nil
	})

	return on
}

// unsure are the functions of the packages below that run nothing on some
// contexts or models, or finish a transaction, which holds a context of its own.
var unsure = []string{"AfterCommit", "Commit", "LoadManyMissing", "LoadMissing", "ResolvePassword", "Rollback", "ToSQL", "Validate", "Wait"}

// runs reports whether fn is a function of the framework that runs a query or an
// HTTP request with the context that comes first, and returns its error.
// database/sql and net/http both refuse a context that has ended. A cache, a
// queue, and a mailer may each be one that doesn't, by the configuration, such as
// the memory store (cache/memory.go:41) and the log mailer (mail/transport.go:24).
func runs(fn *types.Func) bool {
	switch fn.Pkg().Path() {
	case "go.laravel.com/db", "go.laravel.com/model", "go.laravel.com/httpclient":
	default:
		return false
	}
	params, results := fn.Signature().Params(), fn.Signature().Results()

	return params.Len() > 0 && Is(params.At(0).Type(), Context) &&
		results.Len() > 0 && Is(results.At(results.Len()-1).Type(), "error") &&
		!slices.Contains(unsure, fn.Name())
}

// Name writes fn as its callers do, with the type of a method's receiver, such
// as model.Create and db.Query.Get.
func Name(fn *types.Func) string {
	name := fn.Pkg().Name() + "."
	if recv := fn.Signature().Recv(); recv != nil {
		t := types.Unalias(recv.Type())
		if pointer, ok := t.(*types.Pointer); ok {
			t = types.Unalias(pointer.Elem())
		}
		name += t.(*types.Named).Obj().Name() + "."
	}

	return name + fn.Name()
}

// An Origin is where a context comes from: a parameter, as it is, or a call of its
// Context method. Each call gives a value of its own, as txbypass sees it.
type Origin struct {
	Param *types.Var
	Call  *ast.CallExpr
}

// Source returns the parameter that e comes from, or nil.
func (f *Functions) Source(body *ast.BlockStmt, e ast.Expr) *types.Var {
	return f.Origin(body, e).Param
}

// Origin returns the origin of e: a context or a request, as it is, r.Context(), or
// a variable that starts as one of these. It is empty for any other, and for a
// variable that body may change.
func (f *Functions) Origin(body *ast.BlockStmt, e ast.Expr) Origin {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, ok := f.info.Uses[e].(*types.Var)
		if !ok || variable.Changed(f.info, body, v) {
			return Origin{}
		}
		if v.Kind() == types.ParamVar {
			return Origin{Param: v}
		}
		if start := f.start(body, v); start != nil {
			return f.Origin(body, start)
		}
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(f.info, e)
		if fn != nil && fn.FullName() == "(*net/http.Request).Context" {
			return Origin{f.Source(body, ast.Unparen(e.Fun).(*ast.SelectorExpr).X), e}
		}
	}

	return Origin{}
}

// start returns what v := e or var v = e starts v with, or nil.
func (f *Functions) start(body *ast.BlockStmt, v *types.Var) (start ast.Expr) {
	starts := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)

		return ok && f.info.Defs[id] == v
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if i := slices.IndexFunc(n.Lhs, starts); i >= 0 && len(n.Lhs) == len(n.Rhs) {
				start = n.Rhs[i]
			}
		case *ast.ValueSpec:
			i := slices.IndexFunc(n.Names, func(id *ast.Ident) bool { return starts(id) })
			if i >= 0 && len(n.Names) == len(n.Values) {
				start = n.Values[i]
			}
		}

		return start == nil
	})

	return start
}
