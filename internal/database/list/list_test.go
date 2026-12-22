package list

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/types"
	"maps"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestPlacesAreTheFrameworks holds places to the framework's source: it has
// each exported function and method that hands a parameter of an interface
// type to elements, with that parameter's place, and no other. A parameter
// of another type, such as the keys ...K of model.Destroy, is a slice.
func TestPlacesAreTheFrameworks(t *testing.T) {
	pkgs := framework.Builders(t)
	got, want := map[string]int{}, map[string]int{}
	for fn, handed := range framework.Handed(pkgs, "go.laravel.com/db.elements", 0) {
		for i := range handed {
			if fn.Exported() && types.IsInterface(fn.Signature().Params().At(i).Type()) {
				got[fn.FullName()] = i
			}
		}
	}
	for owner, names := range places {
		for name, place := range names {
			want[owner+"."+name] = place
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework reads as a list\n%v\nbut places holds\n%v", got, want)
	}
}

// TestCheckIsTheFrameworks holds what is a list, that whereIn takes a
// *db.Query first and checks its value before anything else, and the words
// of the reports to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[0]
	got := map[string]string{}
	for fn, fd := range framework.Declared(framework.Builders(t)[:1]) {
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, &ast.FuncDecl{Name: fd.Name, Type: fd.Type, Body: fd.Body}); err != nil {
			t.Fatal(err)
		}
		if fn.Signature().Recv() == nil || fn.Name() == "whereIn" {
			got[fn.Name()] = b.String()
		}
	}
	for name, parts := range map[string][]string{
		"elements": {`
	list := reflect.ValueOf(values)
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return nil, false
	}
`},
		"In": {`{
	args, ok := elements(values)
	switch {
	case !ok:
		return Expr{err: fmt.Errorf("db: ` + strings.ReplaceAll(inFormat, "%s", "%T") + `", values)}
`},
		"whereIn": {`{
	if sub, ok := values.(*Query); ok {
		return q.add("and", `, `
	}

	args, ok := elements(values)
	switch {
	case !ok:
		return q.fail(fmt.Errorf("db: ` + strings.ReplaceAll(whereInFormat, "%s", "%T") + `", values))
`},
	} {
		for _, part := range parts {
			if !strings.Contains(got[name], part) {
				t.Errorf("%s is\n%s\nwithout\n%s", name, got[name], part)
			}
		}
	}
	if n := strings.Count(got["elements"], "false\n"); n != 1 {
		t.Errorf("elements refuses a value in %d places, not 1", n)
	}
}
