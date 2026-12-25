package chain

import (
	"go/ast"
	"go/types"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestNothingReadsTheTimeoutOfARun holds the report of a Timeout of an agent or a prompt
// to the framework's source. It is a bug of the framework, so a version that reads
// runConfig.timeout fails here, and the report has to go.
func TestNothingReadsTheTimeoutOfARun(t *testing.T) {
	written := 0
	for _, p := range framework.All(t) {
		if p.PkgPath != pkg {
			continue
		}
		config := p.Types.Scope().Lookup("runConfig").Type()
		field, _, _ := types.LookupFieldOrMethod(config, false, p.Types, "timeout")
		if field == nil {
			t.Fatal("runConfig has no timeout")
		}
		for _, f := range p.Syntax {
			writes := map[ast.Expr]bool{}
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.AssignStmt:
					for _, lhs := range n.Lhs {
						writes[lhs] = true
					}
				case *ast.SelectorExpr:
					if p.TypesInfo.Uses[n.Sel] != field {
						break
					}
					if !writes[n] {
						t.Errorf("%s reads runConfig.timeout", p.Fset.Position(n.Pos()))
					}
					written++
				}

				return true
			})
		}
	}
	if written != 2 {
		t.Errorf("runConfig.timeout is used %d times, not by the two methods named Timeout", written)
	}
}
