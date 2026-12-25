// Package redis reports a Close of a Redis client that the application shares,
// which fails each later command on it, such as
//
//	views := redis.Connection(ctx, "views")
//	defer views.Close()
//
// go.laravel.com/redis keeps one client for each connection and gives it to each
// caller (redis/redis.go:127), among them the cache and session stores, and the
// application closes them all when it closes.
//
// Connections.Add takes a client that it replaces out of the registry, and leaves
// it open until the application closes (redis/redis.go:153-175), and Remove
// closes it (:181-193). Code that calls either, itself or in another package, may
// be closing such a client. So a package that does has no report, and neither has
// one that imports such a package, which a fact tells. A package that closes the
// client that another one replaces, and doesn't import it, still has a wrong
// report: the two would have to agree on the order through main, or through a
// function or an interface that one is given. Line numbers are those of go.laravel.com v0.5.0.
package redis

import (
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

	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
)

const (
	framework = "go.laravel.com"

	redis = "go.laravel.com/redis."
	// manager is the function that gives the application's registry of clients.
	manager = redis + "Manager"
	// methods start the full name of each method of a registry, and lookup is
	// the one that gives a client.
	methods = "(*go.laravel.com/redis.Connections)."
	lookup  = methods + "Client"
)

// clients are the functions that give a client of the application's registry, and
// changes the methods that take a client out of it.
var (
	clients = []string{redis + "From", redis + "Connection"}
	changes = []string{methods + "Add", methods + "Remove"}
)

const words = "every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close"

// Changes is the fact of a package that takes a client out of a registry, or that imports
// such a package.
type Changes struct{}

// AFact marks Changes as an analysis fact.
func (*Changes) AFact() {}

// Analyzer tells whether a package, or one that it imports, takes a client out of a
// registry.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelredischanges",
	Doc:        "find the packages that replace or remove a Redis connection",
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Changes)},
	ResultType: reflect.TypeFor[bool](),
}

func check(pass *analysis.Pass) bool {
	if strings.HasPrefix(pass.Pkg.Path()+"/", framework+"/") {
		return false
	}
	// A driver gives a package only the facts of its direct imports, so each package has
	// one for those below it too.
	changes := len(program.Facts(pass)) > 0 || pathvalue.Reaches(pass.Pkg) && changesRegistry(pass.TypesInfo)
	if changes {
		pass.ExportPackageFact(new(Changes))
	}

	return changes
}

// A value is what a statement gives a variable: the expression, and which of its
// results, when it gives two.
type value struct {
	expr ast.Expr
	at   int
}

// A checker holds what each local variable of a package is given.
type checker struct {
	info *types.Info
	// given has the values of each variable that a statement declares. A
	// variable without an entry, such as a parameter, may hold anything.
	given map[*types.Var][]value
	// unknown has the variables that other code may set.
	unknown map[*types.Var]bool
}

// Run reports each Close of a client that the application shares. A test may
// close one to make its commands fail, and the end of main closes them anyway,
// so neither has a report.
func Run(pass *analysis.Pass) {
	if pass.ResultOf[Analyzer].(bool) {
		return
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	c := collect(pass, in)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		call := n.(*ast.CallExpr)
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if ok && selector.Sel.Name == "Close" && len(call.Args) == 0 && c.isShared(selector.X) &&
			!inMain(pass, stack) && !dispatch.InTest(pass, call.Pos()) {
			pass.ReportRangef(call, "%s", words)
		}

		return true
	})
}

// changesRegistry reports whether the package uses Add or Remove of a registry,
// also as a value.
func changesRegistry(info *types.Info) bool {
	for _, used := range info.Uses {
		if fn, ok := used.(*types.Func); ok && slices.Contains(changes, fn.FullName()) {
			return true
		}
	}

	return false
}

// inMain reports whether stack is in the main function of a program.
func inMain(pass *analysis.Pass, stack []ast.Node) bool {
	return pass.Pkg.Name() == "main" && slices.ContainsFunc(stack, func(n ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)

		return ok && decl.Recv == nil && decl.Name.Name == "main"
	})
}

// collect reads what the statements of the package give each variable.
func collect(pass *analysis.Pass, in *inspector.Inspector) checker {
	c := checker{pass.TypesInfo, map[*types.Var][]value{}, map[*types.Var]bool{}}
	filter := []ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.RangeStmt)(nil), (*ast.UnaryExpr)(nil)}
	in.Preorder(filter, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			c.assign(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(n.Names))
			for i, name := range n.Names {
				names[i] = name
			}
			c.assign(names, n.Values)
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{n.Key, n.Value} {
				if v := c.variable(e); v != nil {
					c.unknown[v] = true
				}
			}
		case *ast.UnaryExpr:
			if v := c.variable(n.X); n.Op == token.AND && v != nil {
				c.unknown[v] = true
			}
		}
	})

	return c
}

// assign notes what names get from values. A declaration without values gives
// nil, which no command runs on.
func (c checker) assign(names, values []ast.Expr) {
	for i, name := range names {
		v := c.variable(name)
		if v == nil {
			continue
		}
		if id, ok := ast.Unparen(name).(*ast.Ident); ok && c.info.Defs[id] != nil && c.given[v] == nil {
			c.given[v] = []value{}
		}
		switch {
		case len(values) == len(names):
			c.given[v] = c.add(v, value{values[i], 0})
		case len(values) == 1:
			c.given[v] = c.add(v, value{values[0], i})
		}
	}
}

// add adds a value to those of v. A variable that no statement declares, such
// as a parameter, keeps no entry, since what it starts with isn't known.
func (c checker) add(v *types.Var, added value) []value {
	if c.given[v] == nil {
		return nil
	}

	return append(c.given[v], added)
}

// variable is the variable that e names, or nil.
func (c checker) variable(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := c.info.ObjectOf(id).(*types.Var)

	return v
}

// isShared reports whether e is certain to be a client that the application
// shares, or nil.
func (c checker) isShared(e ast.Expr) bool {
	return c.holds(e, 0, map[*types.Var]bool{}, func(call *ast.CallExpr, at int, seen map[*types.Var]bool) bool {
		name := c.callee(call)
		if at != 0 {
			return false
		}
		if slices.Contains(clients, name) {
			return true
		}
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

		return ok && name == lookup && c.isRegistry(selector.X, seen)
	})
}

// isRegistry reports whether e is certain to be the application's registry of
// clients, or nil.
func (c checker) isRegistry(e ast.Expr, seen map[*types.Var]bool) bool {
	return c.holds(e, 0, seen, func(call *ast.CallExpr, at int, _ map[*types.Var]bool) bool {
		return at == 0 && c.callee(call) == manager
	})
}

// callee is the full name of the function that call calls, or "".
func (c checker) callee(call *ast.CallExpr) string {
	if fn := typeutil.StaticCallee(c.info, call); fn != nil {
		return fn.FullName()
	}

	return ""
}

// holds reports whether the result at of e always comes from a call that wanted
// takes, through conversions, type assertions, and the local variables that hold
// nothing else. A variable that is given itself adds nothing.
func (c checker) holds(e ast.Expr, at int, seen map[*types.Var]bool, wanted func(*ast.CallExpr, int, map[*types.Var]bool) bool) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.TypeAssertExpr:
		return at == 0 && c.holds(e.X, 0, seen, wanted)
	case *ast.CallExpr:
		if c.info.Types[e.Fun].IsType() {
			return at == 0 && c.holds(e.Args[0], 0, seen, wanted)
		}

		return wanted(e, at, seen)
	case *ast.Ident:
		v := c.variable(e)
		if v == nil || v.Parent() == v.Pkg().Scope() || c.unknown[v] {
			return false
		}
		if seen[v] {
			return true
		}
		seen[v] = true

		return len(c.given[v]) > 0 && !slices.ContainsFunc(c.given[v], func(given value) bool {
			return !c.holds(given.expr, given.at, seen, wanted)
		})
	}

	return false
}
