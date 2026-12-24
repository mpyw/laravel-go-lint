// Package entry reports the calls of go.laravel.com's functions that are given a
// context without the application that they need.
package entry

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/appcontext/receiver"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/root"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/table"
)

// Run reports each context that has no application and is given to a function
// that panics on one.
func Run(pass *analysis.Pass) {
	roots := root.New(pass)
	receivers := receiver.New(pass, roots)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		var name string
		ok := false
		if fn := typeutil.StaticCallee(pass.TypesInfo, call); fn != nil {
			name, ok = table.Needs[fn.FullName()]
		}
		if !ok {
			if name, ok = receivers.Needs(call); !ok {
				return
			}
		}
		// The type of a method expression has the receiver as a parameter, as
		// the call has it as an argument. One call may give all the arguments.
		params := pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature).Params()
		for i, arg := range call.Args {
			if i < params.Len() && types.TypeString(params.At(i).Type(), nil) == "context.Context" && roots.Bare(arg) {
				pass.ReportRangef(arg, "%s%s", name, table.Words)
			}
		}
	})
}
