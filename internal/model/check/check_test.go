package check

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestEveryRoleIsKnown lists calls.Role's constants. column checks a role
// it has no case for as a Field, so a new role must get its own case there,
// or be one that never reaches column, before it joins this list.
func TestEveryRoleIsKnown(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "../calls/calls.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var roles []string
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.CONST {
			continue
		}
		var typ string
		for _, spec := range d.Specs {
			v := spec.(*ast.ValueSpec)
			if id, ok := v.Type.(*ast.Ident); ok {
				typ = id.Name
			}
			if typ == "Role" {
				roles = append(roles, v.Names[0].Name)
			}
		}
	}
	want := []string{
		"RelationName", "RelationPath",
		"Column", "WhereColumn", "Field", "WriteColumn", "CreateColumn",
		"RelatedColumn", "AggregateColumn", "CountOperator",
	}
	if !slices.Equal(roles, want) {
		t.Errorf("calls.Role is %v, want %v: give a new role its case in check.column", roles, want)
	}
}

// The operators a count may compare with are the keys of the framework's
// counts, which maps each to its negation.
func TestCountOperatorsAreTheFrameworks(t *testing.T) {
	want := slices.Sorted(maps.Keys(framework.StringMap(t, "counts")))
	var got []string
	for op, ok := range countOperators {
		if ok {
			got = append(got, op)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("countOperators holds %q, but the framework's counts holds %q", got, want)
	}
}
