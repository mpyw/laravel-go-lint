package task

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestMessagesAreTheFrameworks holds the words of each report, the
// condition that gives it, and the place of the limit to the framework's
// source. The condition opens each function, so nothing the function does
// comes before it.
func TestMessagesAreTheFrameworks(t *testing.T) {
	got := map[string]string{}
	for _, f := range framework.Task(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || !slices.Contains([]string{"Map", "Each", "First"}, fd.Name.Name) {
				continue
			}
			var params []string
			for _, field := range fd.Type.Params.List {
				for _, name := range field.Names {
					params = append(params, name.Name)
				}
			}
			first, ok := fd.Body.List[0].(*ast.IfStmt)
			if !ok {
				t.Fatalf("%s doesn't open with a condition", fd.Name.Name)
			}
			got[fd.Name.Name] = fmt.Sprintf("(%s) if %s { %s }", strings.Join(params, ", "),
				types.ExprString(first.Cond), types.ExprString(first.Body.List[0].(*ast.ExprStmt).X))
		}
	}
	limit := func(name string) string {
		format := strings.Replace(limitFormat, "%s", name, 1)

		return fmt.Sprintf("(ctx, items, limit, fn) if limit < 1 { panic(fmt.Sprintf(%s, limit)) }", strconv.Quote(format))
	}
	want := map[string]string{
		"Map":   limit("Map"),
		"Each":  limit("Each"),
		"First": fmt.Sprintf("(ctx, fns) if len(fns) == 0 { panic(%s) }", strconv.Quote(noFunctions)),
	}
	for name := range want {
		if got[name] != want[name] {
			t.Errorf("%s is\n%s\nnot\n%s", name, got[name], want[name])
		}
	}
}
