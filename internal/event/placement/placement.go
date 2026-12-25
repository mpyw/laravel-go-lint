// Package placement reports an email, a text message, or a notification that is given a
// delay, a queue, or a queue connection, and is then sent at once. Only Queue and the
// methods like it read them. The framework says nothing.
package placement

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
)

// senders are the packages that send a message, with what they send.
var senders = map[string]string{
	"go.laravel.com/mail":         "the email",
	"go.laravel.com/notification": "the notification",
	"go.laravel.com/sms":          "the text message",
}

// setters are the methods that place a message on the queue. Package notification has
// functions of these names too.
// TestOnlyTheQueueReadsThePlacement finds them in the framework's source.
var setters = []string{"Delay", "OnConnection", "OnQueue"}

// Run reports each call that sends a message at once after a call of a setter in the
// same chain. A test may do so on purpose, so it has no report.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := sending(pass.TypesInfo, call)
		if fn == nil || !strings.HasPrefix(fn.Name(), "Send") || dispatch.InTest(pass, call.Pos()) {
			return
		}
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return
		}
		if names := placed(pass.TypesInfo, selector.X); len(names) > 0 {
			queue := "Queue" + strings.TrimPrefix(fn.Name(), "Send")
			set := strings.Join(names, " and ") + " set"
			if len(names) == 1 {
				set += "s"
			}
			pass.ReportRangef(selector.Sel, "%s sends %s at once, since only %s reads what %s: call %s in place of %s",
				fn.Name(), senders[fn.Pkg().Path()], queue, set, queue, fn.Name())
		}
	})
}

// sending returns the function of a sender's package that call calls, or nil.
func sending(info *types.Info, call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || senders[fn.Pkg().Path()] == "" {
		return nil
	}

	return fn
}

// placed names the setters that the chain of calls e calls, in their order. One that is
// given a zero sets nothing.
func placed(info *types.Info, e ast.Expr) (names []string) {
	for {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		fn := sending(info, call)
		if fn == nil {
			break
		}
		if slices.Contains(setters, fn.Name()) && !zero(info.Types[call.Args[0]].Value) {
			names = append(names, fn.Name())
		}
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			break
		}
		e = selector.X
	}
	slices.Reverse(names)

	return names
}

func zero(value constant.Value) bool {
	switch {
	case value == nil:
		return false
	case value.Kind() == constant.String:
		return constant.StringVal(value) == ""
	}

	return constant.Sign(value) == 0
}
