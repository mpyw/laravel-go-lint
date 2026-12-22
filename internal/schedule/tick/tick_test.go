package tick

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTickMessagesAreTheFrameworks holds the words of each problem, the
// condition that gives it, and their order to checkTicks's switch, and the
// report's words to its error, read from the framework's source.
func TestTickMessagesAreTheFrameworks(t *testing.T) {
	var got []string
	for _, f := range framework.Root(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name.Name != "checkTicks" {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CaseClause:
					got = append(got, types.ExprString(n.List[0]))
				case *ast.AssignStmt:
					if types.ExprString(n.Lhs[0]) == "problem" && n.Tok == token.ASSIGN {
						got = append(got, types.ExprString(n.Rhs[0]))
					}
				case *ast.CallExpr:
					if types.ExprString(n.Fun) == "fmt.Errorf" {
						got = append(got, types.ExprString(n))
					}
				}
				return true
			})
		}
	}
	want := []string{
		`tick.Name == ""`, strconv.Quote(noName),
		`names[tick.Name]`, strconv.Quote(sameName),
		`tick.Run == nil`, strconv.Quote(noRun),
		`tick.Every <= 0`, strconv.Quote(noEvery),
		`tick.Jitter < 0 || tick.Jitter >= tick.Every`, `fmt.Sprintf(` + strconv.Quote(jitterFormat) + `, tick.Jitter, tick.Every)`,
		`fmt.Errorf(` + strconv.Quote("laravel: "+format) + `, tick.Name, problem)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("checkTicks has the conditions and words\n%q\nnot\n%q", got, want)
	}
}
