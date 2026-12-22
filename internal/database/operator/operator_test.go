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

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// counted are the methods whose operator compares a number of related
// models, which another function checks, in words of its own. modelrelation
// reports it.
var counted = []string{call.Builder + ".HasCount", call.Builder + ".HasCountWhere"}

// TestPlacesAreTheFrameworks holds places to the framework's source: it has
// each exported function and method that hands a parameter to checkOperator,
// with that parameter's place, and no other. Each exported one with a
// parameter named operator is in places, or in counted.
func TestPlacesAreTheFrameworks(t *testing.T) {
	pkgs := framework.Builders(t)
	reached := framework.Handed(pkgs, "go.laravel.com/db.checkOperator", 0)
	got, want := map[string]int{}, map[string]int{}
	for fn := range framework.Declared(pkgs) {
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
	db := framework.Builders(t)[0]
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
	db := framework.Builders(t)[0]
	var callers []string
	for fn, fd := range framework.Declared([]*packages.Package{db}) {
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
