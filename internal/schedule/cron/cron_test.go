package cron

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// errorfs returns the format and the argument expressions of each
// fmt.Errorf in the schedule package's function fn, in order. A method is
// named by its receiver's type, as in field.parse.
func errorfs(t *testing.T, files []*ast.File, fn string) [][]string {
	t.Helper()
	var out [][]string
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || funcName(fd) != fn {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || types.ExprString(call.Fun) != "fmt.Errorf" {
					return true
				}
				lit, ok := call.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("%s calls fmt.Errorf with a format that isn't a literal", fn)
				}
				format, _ := strconv.Unquote(lit.Value)
				got := []string{format}
				for _, arg := range call.Args[1:] {
					got = append(got, types.ExprString(arg))
				}
				out = append(out, got)

				return true
			})
		}
	}

	return out
}

func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}

	return types.ExprString(fd.Recv.List[0].Type) + "." + fd.Name.Name
}

// TestScheduleMessagesAreTheFrameworks holds Problem.Message's formats to
// the framework's, each with the expressions it passes, so a change of
// the framework's words, or of what it fills them with, fails it. It
// parses and type-checks the framework's source, and runs none of it.
func TestScheduleMessagesAreTheFrameworks(t *testing.T) {
	files := framework.Schedule(t).Syntax
	for _, c := range []struct {
		fn   string
		want [][]string
	}{
		{"splitFields", [][]string{{fieldsFormat, "text"}}},
		{"parseExpression", [][]string{{cronFormat, "text", "err"}}},
		{"field.parse", [][]string{{stepFormat, "f.name", "stepText"}, {backwardFormat, "f.name", "span"}}},
		{"field.value", [][]string{{valueFormat, "f.name", "text", "f.min", "f.max"}}},
		{"parseTime", [][]string{{timeFormat, "text"}}},
	} {
		got := errorfs(t, files, c.fn)
		if !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("the framework's %s returns %q, not %q", c.fn, got, c.want)
		}
	}
}

// TestFieldsAreTheFrameworks holds the five fields to the framework's
// fields (schedule/cron.go:28-34): their names, ranges, and names of
// values, in order.
func TestFieldsAreTheFrameworks(t *testing.T) {
	pkg := framework.Schedule(t)
	var lit *ast.CompositeLit
	for _, f := range pkg.Syntax {
		for _, decl := range f.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
				for _, spec := range gen.Specs {
					vs := spec.(*ast.ValueSpec)
					if vs.Names[0].Name == "fields" {
						lit = vs.Values[0].(*ast.CompositeLit)
					}
				}
			}
		}
	}
	if lit == nil || len(lit.Elts) != len(fields) {
		t.Fatalf("the framework's fields isn't a literal of %d fields", len(fields))
	}
	str := func(e ast.Expr) string {
		s, err := strconv.Unquote(e.(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for i, e := range lit.Elts {
		var got field
		for _, kv := range e.(*ast.CompositeLit).Elts {
			kv := kv.(*ast.KeyValueExpr)
			switch v := kv.Value; types.ExprString(kv.Key) {
			case "name":
				got.name = str(v)
			case "min":
				got.min, _ = strconv.Atoi(v.(*ast.BasicLit).Value)
			case "max":
				got.max, _ = strconv.Atoi(v.(*ast.BasicLit).Value)
			case "names":
				for _, n := range v.(*ast.CompositeLit).Elts {
					got.names = append(got.names, str(n))
				}
			default:
				t.Fatalf("the framework's field %d sets %s", i, types.ExprString(kv.Key))
			}
		}
		want := fields[i]
		if got.name != want.name || got.min != want.min || got.max != want.max || !slices.Equal(got.names, want.names) {
			t.Errorf("the framework's field %d is %+v, not %+v", i, got, want)
		}
	}
}
