// Package placement reports an email, a text message, or a notification that is given a
// delay, a queue, a queue connection, or tries of its own, and is then sent at once. Only Queue and the
// methods like it read them. It reports too the waits of an email that is queued with a
// single try. The framework says nothing.
package placement

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/release"
	"github.com/mpyw/laravel-go-lint/internal/queue/unread"
)

// senders are the packages that send a message, with what they send.
var senders = map[string]string{
	"go.laravel.com/mail":         "this email",
	"go.laravel.com/notification": "this notification",
	"go.laravel.com/sms":          "this text message",
}

// setters are the methods that say how the queue sends a message. Package notification has
// functions of these names too, and only package mail has Backoff and Tries.
// TestOnlyTheQueueReadsThePlacement finds them in the framework's source.
var setters = []string{"Backoff", "Delay", "OnConnection", "OnQueue", "Tries"}

// Run reports each call that sends a message at once after a call of a setter in the
// same chain, and each Backoff of an email that is queued with a single try. A test may do
// so on purpose, so it has no report.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := sending(pass.TypesInfo, call)
		if fn == nil || dispatch.InTest(pass, call.Pos()) {
			return
		}
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return
		}
		if !strings.HasPrefix(fn.Name(), "Send") {
			waits(pass, fn, selector.X)

			return
		}
		if names := placed(pass.TypesInfo, selector.X); len(names) > 0 {
			queue := "Queue" + strings.TrimPrefix(fn.Name(), "Send")
			pass.ReportRangef(selector.Sel, "%s sends %s at once, since only %s reads %s: call %[3]s",
				fn.Name(), senders[fn.Pkg().Path()], queue, strings.Join(names, " and "))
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

// waits reports the Backoff of the chain of calls e, when fn queues it and its Tries allow a
// single try. The worker then fails the email on the first error, and reads no Backoff
// (mail/queue.go:145, mailers.go:60, queue/worker.go:221). The last call of each method
// counts. Without Tries, or with Tries(0), the configuration says how many there are, and
// Backoff() leaves its waits to that.
func waits(pass *analysis.Pass, fn *types.Func, e ast.Expr) {
	if !strings.HasPrefix(fn.Name(), "Queue") {
		return
	}
	last := map[string]*ast.CallExpr{}
	for _, s := range set(pass.TypesInfo, e) {
		last[s.name] = s.call
	}
	tries, backoff := last["Tries"], last["Backoff"]
	if tries == nil || backoff == nil || len(backoff.Args) == 0 ||
		backoff.Ellipsis != token.NoPos && unread.IsEmpty(pass.TypesInfo, backoff.Args[0]) {
		return
	}
	method := ast.Unparen(backoff.Fun).(*ast.SelectorExpr)
	// The first argument of a method expression is the mailer.
	if n := pass.TypesInfo.Types[tries.Args[0]].Value; release.Single("Tries", n) && !zero(n) && !pass.TypesInfo.Types[method.X].IsType() {
		pass.ReportRangef(method.Sel, unread.Backoff, "this email has")
	}
}

// placed names the setters that the chain of calls e calls, in their order. One that is
// given a zero, or nothing, sets nothing. A Backoff of zero is a wait of no time.
func placed(info *types.Info, e ast.Expr) (names []string) {
	for _, s := range set(info, e) {
		if len(s.call.Args) > 0 && (s.name == "Backoff" || !zero(info.Types[s.call.Args[0]].Value)) {
			names = append(names, s.name)
		}
	}

	return names
}

// A setting is a call of a setter, by its name.
type setting struct {
	name string
	call *ast.CallExpr
}

// set gives the calls of setters in the chain of calls e, in their order.
func set(info *types.Info, e ast.Expr) (settings []setting) {
	for {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		fn := sending(info, call)
		if fn == nil {
			break
		}
		if slices.Contains(setters, fn.Name()) {
			settings = append(settings, setting{fn.Name(), call})
		}
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			break
		}
		e = selector.X
	}
	slices.Reverse(settings)

	return settings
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
