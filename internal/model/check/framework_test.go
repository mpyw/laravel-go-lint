//go:build leanmodel || factoryoracle

// The framework's words that the check tests hold the Lean model to. The
// package has one subject, check.go, so the helpers join its namespace.
//
//declscope:namespace check

package check

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"testing"
)

// The framework's panics, read from its source, which the message test
// and the runtime oracle hold the Lean model's words to.

// frameworkPanics returns the format and the argument expressions of each
// panic(fmt.Sprintf(...)) in the model package's function fn, in order. A
// method is named by its receiver's type, as in schema.relation.
func frameworkPanics(t *testing.T, files []*ast.File, fn string) [][]string {
	t.Helper()

	return frameworkFormats(t, files, fn, "panics", func(call *ast.CallExpr) *ast.CallExpr {
		if types.ExprString(call.Fun) != "panic" || len(call.Args) != 1 {
			return nil
		}
		inner, ok := call.Args[0].(*ast.CallExpr)
		if !ok || types.ExprString(inner.Fun) != "fmt.Sprintf" {
			return nil
		}

		return inner
	})
}

// frameworkErrors returns the format and the argument expressions of each
// fmt.Errorf in fn, in order, as frameworkPanics does for panics.
func frameworkErrors(t *testing.T, files []*ast.File, fn string) [][]string {
	t.Helper()

	return frameworkFormats(t, files, fn, "returns an error", func(call *ast.CallExpr) *ast.CallExpr {
		if types.ExprString(call.Fun) != "fmt.Errorf" {
			return nil
		}

		return call
	})
}

// frameworkFormats returns, for each call in fn that format picks, the
// format literal and the argument expressions of the call it returns.
func frameworkFormats(t *testing.T, files []*ast.File, fn, what string, format func(*ast.CallExpr) *ast.CallExpr) [][]string {
	t.Helper()
	var out [][]string
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || declName(fd) != fn {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				inner := format(call)
				if inner == nil {
					return true
				}
				lit, ok := inner.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("%s %s with a format that isn't a literal", fn, what)
				}
				format, _ := strconv.Unquote(lit.Value)
				call2 := []string{format}
				for _, arg := range inner.Args[1:] {
					call2 = append(call2, types.ExprString(arg))
				}
				out = append(out, call2)

				return true
			})
		}
	}
	if len(out) == 0 {
		t.Fatalf("the framework has no function %s that %s", fn, what)
	}

	return out
}

// declName is fd's name, after its receiver's type for a method.
func declName(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}
	recv := fd.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}

	return types.ExprString(recv) + "." + fd.Name.Name
}
