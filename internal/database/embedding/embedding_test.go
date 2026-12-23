package embedding

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/types"
	"maps"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestPlacesAreTheFrameworks holds places to the framework's source: it has
// each exported function and method that hands a parameter to
// coerceVectorInput, with that parameter's place, and no other.
func TestPlacesAreTheFrameworks(t *testing.T) {
	got, want := map[string]int{}, map[string]int{}
	for fn, handed := range framework.Handed(framework.Builders(t), "go.laravel.com/db.coerceVectorInput", 1) {
		for i := range handed {
			if fn.Exported() {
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
		t.Errorf("the framework reads as an embedding\n%v\nbut places holds\n%v", got, want)
	}
}

// TestCheckIsTheFrameworks holds the types of an embedding, the words of a
// report, and that a method of db.Query checks its embedding before anything
// else, and gives its own name, to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[0]
	got := map[string]string{}
	for fn, fd := range framework.Declared(framework.Builders(t)[:1]) {
		if fn.Name() != "coerceVectorInput" && places["("+recv(fn)+")"][fn.Name()] == 0 {
			continue
		}
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, &ast.FuncDecl{Name: fd.Name, Type: fd.Type, Body: fd.Body}); err != nil {
			t.Fatal(err)
		}
		_, got[fn.Name()], _ = strings.Cut(b.String(), " {\n")
	}
	want := map[string]string{"coerceVectorInput": `	switch v := embedding.(type) {
	case Vector:
		return v, nil
	case *Vector:
		if v == nil {
			return Vector(nil), nil
		}
		return *v, nil
	case []float32:
		return Vector(v), nil
	case string:
		return pendingVector{text: v, forQuery: true}, nil
	case pendingVector:
		return v, nil
	default:
		return nil, fmt.Errorf("db: ` + strings.TrimSuffix(embeddingFormat, "%s") + `%T", method, embedding)
	}
}`}
	for name := range places["(*go.laravel.com/db.Query)"] {
		want[name] = fmt.Sprintf(`	arg, err := coerceVectorInput(%q, embedding)
	if err != nil {
		return q.fail(err)
	}
`, name)
	}
	for name, start := range want {
		if !strings.HasPrefix(got[name], start) {
			t.Errorf("%s is\n%s\nand doesn't start with\n%s", name, got[name], start)
		}
	}
}

// recv writes the type of fn's receiver, or "" for a function.
func recv(fn *types.Func) string {
	if r := fn.Signature().Recv(); r != nil {
		return r.Type().String()
	}

	return ""
}
