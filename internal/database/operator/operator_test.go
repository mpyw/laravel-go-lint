package operator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/types"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// builders gives the packages that declare the two builders: model, and
// the db package that it imports.
func builders(t *testing.T) []*packages.Package {
	t.Helper()
	model := framework.Model(t)

	return []*packages.Package{model.Imports["go.laravel.com/db"], model}
}

// declared gives each function and method that pkgs declare.
func declared(pkgs []*packages.Package) map[*types.Func]*ast.FuncDecl {
	out := map[*types.Func]*ast.FuncDecl{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Syntax {
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok {
					out[pkg.TypesInfo.Defs[fd.Name].(*types.Func)] = fd
				}
			}
		}
	}

	return out
}

// checked follows checkOperator's argument back through the calls of pkgs.
// It gives the place of each parameter that a function hands on, as it is,
// to checkOperator or to a function that does.
func checked(pkgs []*packages.Package) map[*types.Func]map[int]bool {
	decls := declared(pkgs)
	places := map[*types.Func]map[int]bool{}
	for fn := range decls {
		if fn.FullName() == "go.laravel.com/db.checkOperator" {
			places[fn] = map[int]bool{0: true}
		}
	}
	for grew := true; grew; {
		grew = false
		for _, pkg := range pkgs {
			for fn, fd := range decls {
				if fn.Pkg() != pkg.Types || fd.Body == nil {
					continue
				}
				params := fn.Signature().Params()
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					callee := typeutil.StaticCallee(pkg.TypesInfo, call)
					if callee == nil {
						return true
					}
					for place := range places[callee.Origin()] {
						id, ok := ast.Unparen(call.Args[place]).(*ast.Ident)
						if !ok {
							continue
						}
						for i := range params.Len() {
							if pkg.TypesInfo.Uses[id] == params.At(i) && !places[fn][i] {
								if places[fn] == nil {
									places[fn] = map[int]bool{}
								}
								places[fn][i], grew = true, true
							}
						}
					}

					return true
				})
			}
		}
	}

	return places
}

// counted are the methods whose operator compares a number of related
// models, which another function checks, in words of its own. modelrelation
// reports it.
var counted = []string{builder + ".HasCount", builder + ".HasCountWhere"}

// TestPlacesAreTheFrameworks holds places to the framework's source: it has
// each exported function and method that hands a parameter to checkOperator,
// with that parameter's place, and no other. Each exported one with a
// parameter named operator is in places, or in counted.
func TestPlacesAreTheFrameworks(t *testing.T) {
	pkgs := builders(t)
	reached := checked(pkgs)
	got, want := map[string]int{}, map[string]int{}
	for fn := range declared(pkgs) {
		if !fn.Exported() {
			continue
		}
		for i := range reached[fn] {
			if _, ok := got[fn.FullName()]; ok {
				t.Errorf("%s takes two operators", fn.FullName())
			}
			got[fn.FullName()] = i
		}
		params := fn.Signature().Params()
		for i := range params.Len() {
			if params.At(i).Name() == "operator" && !reached[fn][i] && !slices.Contains(counted, fn.FullName()) {
				t.Errorf("%s has an operator that checkOperator doesn't get", fn.FullName())
			}
		}
	}
	for receiver, methods := range places {
		for name, place := range methods {
			want[receiver+"."+name] = place
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework checks the operators\n%v\nbut places holds\n%v", got, want)
	}
}

// TestCheckIsTheFrameworks holds the operators, the way one is compared
// with them, and the words of the report to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	list := "[]string{"
	for i, o := range operators {
		if i > 0 {
			list += ", "
		}
		list += strconv.Quote(o)
	}
	want := map[string]string{
		"operators": list + "}",
		"checkOperator": fmt.Sprintf(`{
	if slices.Contains(operators, operator) {
		return operator, nil
	}
	op := strings.ToLower(strings.TrimSpace(operator))
	if !slices.Contains(operators, op) {
		return "", fmt.Errorf(%q, operator, strings.Join(operators, ", "))
	}

	return op, nil
}`, "db: "+refusedFormat),
	}
	db := builders(t)[0]
	source := func(n ast.Node) string {
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, n); err != nil {
			t.Fatal(err)
		}

		return b.String()
	}
	got := map[string]string{}
	for _, f := range db.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Name.Name == "checkOperator" {
					got["checkOperator"] = source(n.Body)
				}

				return false
			case *ast.ValueSpec:
				if n.Names[0].Name == "operators" {
					got["operators"] = source(n.Values[0])
				}
			}

			return true
		})
	}
	for name := range want {
		if got[name] != want[name] {
			t.Errorf("%s is\n%s\nnot\n%s", name, got[name], want[name])
		}
	}
}

// TestTheOperatorComesFirst holds that each function of db that calls
// checkOperator opens with it, and keeps its error, so that no other mistake
// of the call is found before it.
func TestTheOperatorComesFirst(t *testing.T) {
	db := builders(t)[0]
	var callers []string
	for fn, fd := range declared([]*packages.Package{db}) {
		calls := false
		ast.Inspect(fd, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			calls = calls || ok && types.ExprString(call.Fun) == "checkOperator"

			return true
		})
		if !calls {
			continue
		}
		callers = append(callers, fn.Name())
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, fd.Body.List[:2]); err != nil {
			t.Fatal(err)
		}
		if got, want := b.String(), "op, err := checkOperator(operator)\nif err != nil {\n\treturn q.fail(err)\n}"; strings.TrimSpace(got) != want {
			t.Errorf("%s opens with\n%s\nnot\n%s", fn.FullName(), got, want)
		}
	}
	if len(callers) == 0 {
		t.Error("no function of db calls checkOperator")
	}
}
