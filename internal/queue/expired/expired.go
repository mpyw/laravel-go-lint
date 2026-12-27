// Package expired reports a link to a workflow whose workflow.Expires is a constant of zero
// or less. The link counts from the moment that it is made (urls/signed.go:51), in whole
// seconds (:201), so with a zero it works until the second is over, and then no more. Line numbers are those of go.laravel.com v0.7.0.
package expired

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	path  = "go.laravel.com/workflow."
	words = "this link expires within a second, since %s gives it no time: give it a positive duration"
)

// links are the functions that make a link, and the place of their first option.
var links = map[string]int{path + "ResumeURL": 3, path + "WebhookURL": 2}

// Run reports each such option of a link. A test may make a link that has expired.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	for n := range in.PreorderSeq((*ast.CallExpr)(nil)) {
		call := n.(*ast.CallExpr)
		first, ok := links[called(pass.TypesInfo, call)]
		// A call may give all the arguments as its results.
		if !ok || len(call.Args) < first || call.Ellipsis.IsValid() || tests.Has(call.Pos()) {
			continue
		}
		var last *ast.CallExpr
		for _, option := range call.Args[first:] {
			made, _ := ast.Unparen(option).(*ast.CallExpr)
			switch name := called(pass.TypesInfo, made); name {
			case path + "Expires":
				last = made
			case path + "Through":
			default:
				// It is ExpiresAt, or may be. The last option decides.
				last = nil
			}
		}
		if last == nil {
			continue
		}
		if d := pass.TypesInfo.Types[last.Args[0]].Value; d != nil && constant.Sign(d) <= 0 {
			pass.ReportRangef(last, words, types.ExprString(last))
		}
	}
}

func called(info *types.Info, call *ast.CallExpr) string {
	if call == nil {
		return ""
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return ""
	}

	return typename.Function(fn.Origin())
}
