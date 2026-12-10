//go:build leanmodel || factoryoracle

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
	var out [][]string
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || declName(fd) != fn {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				outer, ok := n.(*ast.CallExpr)
				if !ok || types.ExprString(outer.Fun) != "panic" || len(outer.Args) != 1 {
					return true
				}
				inner, ok := outer.Args[0].(*ast.CallExpr)
				if !ok || types.ExprString(inner.Fun) != "fmt.Sprintf" {
					return true
				}
				lit, ok := inner.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("%s panics with a format that isn't a literal", fn)
				}
				format, _ := strconv.Unquote(lit.Value)
				call := []string{format}
				for _, arg := range inner.Args[1:] {
					call = append(call, types.ExprString(arg))
				}
				out = append(out, call)

				return true
			})
		}
	}
	if len(out) == 0 {
		t.Fatalf("the model package has no function %s that panics", fn)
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
