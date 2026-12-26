// Package acted reports the Slack actions of go.laravel.com/slack that a button or a
// menu can't carry, or that a click can't read back. The element carries the action as
// JSON (encode, slack/action.go:402), which the check of the message refuses when it
// fails (slack/check.go:136), and the job of a click decodes it into the type that the
// application lists (decode, slack/action.go:202). Line numbers are those of
// go.laravel.com v0.5.0.
package acted

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/event/action"
	"github.com/mpyw/laravel-go-lint/internal/json/job"
	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each action that JSON can't hold.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit := n.(*ast.CompositeLit)
		if !slices.Contains(action.Carriers, jobtype.Spell(pass.TypesInfo.TypeOf(lit))) {
			return
		}
		// The names of the fields of these are given in every such literal that sets an
		// Action, since each has more fields than one.
		for _, element := range lit.Elts {
			if entry, ok := element.(*ast.KeyValueExpr); ok && entry.Key.(*ast.Ident).Name == "Action" {
				stored.Given(pass, entry.Value, stored.Value{
					Act: "message with the action %s", Back: "a click can't read the action %s back", In: "Handle",
					// The element calls the method on the value that it is given (actionName, slack/action.go:417).
					Kept: job.Asks(pass.TypesInfo.TypeOf(entry.Value), []string{"ActionName"}),
				})
			}
		}
	})
}
