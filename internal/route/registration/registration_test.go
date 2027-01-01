package registration

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestMethodsAreTheFrameworks holds the table to the framework's source: a
// method of *routing.Router that returns the route it registers takes the
// route's path in the parameter that the framework calls uri, from, or
// pattern, and its handler, when it has one, last. MountDisk isn't in it, since its path is
// a prefix, and since the framework matches its route apart from every other
// (routing/table.go:140-146), so that none conflicts with it.
func TestMethodsAreTheFrameworks(t *testing.T) {
	routing := framework.Routing(t).Types
	want := map[string]method{}
	router := types.NewPointer(routing.Scope().Lookup("Router").Type())
	for m := range types.NewMethodSet(router).Methods() {
		sig := m.Obj().Type().(*types.Signature)
		if !m.Obj().Exported() || m.Obj().Name() == "MountDisk" || sig.Results().Len() != 1 || sig.Results().At(0).Type().String() != "*go.laravel.com/routing.Route" {
			continue
		}
		params := slices.Collect(sig.Params().Variables())
		want[m.Obj().Name()] = method{
			path:    slices.IndexFunc(params, func(p *types.Var) bool { return slices.Contains([]string{"uri", "from", "pattern"}, p.Name()) }),
			handler: params[len(params)-1].Type().String() == "go.laravel.com/web.Handler",
		}
	}
	if !maps.Equal(methods, want) {
		t.Errorf("the methods are %v, but the framework's are %v", methods, want)
	}
}

// TestWhatSetsARoutesPathNameAndDomain holds prefixes, and package table, to
// the framework's source: only Prefix, Name, and Domain write the prefix, the
// names, and the domain of a router's scope, only the Name of a route writes
// its name, and only its Where the parameters that it must have.
func TestWhatSetsARoutesPathNameAndDomain(t *testing.T) {
	var got []string
	for _, f := range framework.Routing(t).Syntax {
		for _, d := range f.Decls {
			ast.Inspect(d, func(n ast.Node) bool {
				if assign, ok := n.(*ast.AssignStmt); ok {
					for _, lhs := range assign.Lhs {
						if sel, ok := lhs.(*ast.SelectorExpr); ok && slices.Contains([]string{"prefix", "names", "domain", "scope", "table", "name", "uri", "methods", "own"}, sel.Sel.Name) {
							got = append(got, d.(*ast.FuncDecl).Name.Name+": "+types.ExprString(lhs)+" = "+types.ExprString(assign.Rhs[0]))
						}
					}
				}

				return true
			})
		}
	}
	want := []string{
		"Domain: scoped.scope.domain = domain",
		"Handler: rt.table.names = names",
		"Name: route.name = route.names + name",
		"Name: scoped.scope.names = rt.scope.names + prefix",
		"Prefix: scoped.scope.prefix = join(rt.scope.prefix, prefix)",
		"Where: route.own = append(route.own, name)",
	}
	if slices.Sort(got); !slices.Equal(got, want) {
		t.Errorf("the framework writes these fields in %q, not %q", got, want)
	}
}
