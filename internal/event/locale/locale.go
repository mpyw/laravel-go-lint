// Package locale reports a PreferredLocale method that lang never calls, on the
// type of a recipient of an email or a notification. lang looks for a method
// PreferredLocale() string alone, of a value or of its pointer
// (internal/translations/replace.go:124), for mail.Mailer.To (mail/mail.go:312) and
// for the notifiables of a notification (notification/notification.go:276). With
// another signature, the email is written in the sender's language, and nothing says
// so. Line numbers are those of go.laravel.com v0.5.0.
//
// A program may use a method of this name for a purpose of its own, and set the
// language with Locale. So there is no report when the package that sends, or the
// package that declares the method, calls it.
package locale

import (
	"go/ast"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	name      = "PreferredLocale"
	signature = "() string"
)

// A Fact says that the package that declares a PreferredLocale method calls it.
type Fact struct{}

// AFact marks Fact as a fact.
func (*Fact) AFact() {}

// Analyzer finds the PreferredLocale methods that their own package calls. Its result
// is the set of them.
var Analyzer = &analysis.Analyzer{
	Name:       "preferredlocale",
	Doc:        "find the PreferredLocale methods that the package that declares them calls",
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[map[*types.Func]bool](),
	Run: func(pass *analysis.Pass) (any, error) {
		for _, obj := range pass.TypesInfo.Defs {
			fn, ok := obj.(*types.Func)
			if ok && fn.Name() == name && fn.Signature().Recv() != nil && jobtype.Called(pass, fn) {
				pass.ExportObjectFact(fn, &Fact{})
			}
		}

		called := map[*types.Func]bool{}
		for _, f := range pass.AllObjectFacts() {
			called[f.Object.(*types.Func)] = true
		}

		return called, nil
	},
}

// senders are the functions of mail and notification that are given recipients, by
// types.Func.FullName, with the place of the first one.
var senders = map[string]int{
	"go.laravel.com/mail.To":                           0,
	"(*go.laravel.com/mail.Mailer).To":                 0,
	"go.laravel.com/notification.Send":                 2,
	"go.laravel.com/notification.Queue":                2,
	"go.laravel.com/notification.SendAll":              2,
	"go.laravel.com/notification.QueueAll":             2,
	"(*go.laravel.com/notification.Notifier).Send":     2,
	"(*go.laravel.com/notification.Notifier).Queue":    2,
	"(*go.laravel.com/notification.Notifier).SendAll":  2,
	"(*go.laravel.com/notification.Notifier).QueueAll": 2,
}

// Run reports each PreferredLocale that the framework never calls, at the first
// recipient of its type that the package sends to.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	elsewhere := pass.ResultOf[Analyzer].(map[*types.Func]bool)
	var read typeutil.Map
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return true
		}
		first, ok := senders[fn.Origin().FullName()]
		// A call whose arguments are the results of another has fewer of them.
		if !ok || len(call.Args) < first || isExpression(pass.TypesInfo, call) || chosen(pass.TypesInfo, call, stack) {
			return true
		}
		all := fn.Name() == "SendAll" || fn.Name() == "QueueAll"
		for _, arg := range call.Args[first:] {
			t := pass.TypesInfo.TypeOf(arg)
			if all || call.Ellipsis.IsValid() {
				slice, ok := t.Underlying().(*types.Slice)
				if !ok {
					continue
				}
				t = slice.Elem()
			}
			if read.At(t) == nil {
				read.Set(t, true)
				check(pass, elsewhere, t, arg)
			}
		}

		return true
	})
}

// check reports the PreferredLocale of t at at. A pointer to an interface or to a type
// parameter has no method, so neither has a report: an interface may hold a value of any
// type, and a type parameter may stand for any.
func check(pass *analysis.Pass, elsewhere map[*types.Func]bool, t types.Type, at ast.Expr) {
	addressed := jobtype.Addressed(t)
	method := jobtype.Method(addressed, name)
	if method == nil || jobtype.Signature(addressed, name) == signature {
		return
	}
	method = method.Origin()
	if jobtype.Called(pass, method) || elsewhere[method] {
		return
	}
	of := t
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		of = pointer.Elem()
	}
	pass.ReportRangef(at, "%s", jobtype.Because(
		"the framework never calls the "+name+" method of "+jobtype.Text(of)+", since it has another signature, so an email or a notification to it is in the sender's language",
		jobtype.Fix(pass, t, name, name+signature, "it", "declare %s as "+name+signature),
	))
}

// isExpression reports whether call is one of a method expression, whose first
// argument is the receiver.
func isExpression(info *types.Info, call *ast.CallExpr) bool {
	// A call of a dot import has no selector, and so no selection.
	sel, _ := unindexed(call.Fun).(*ast.SelectorExpr)
	s := info.Selections[sel]

	return s != nil && s.Kind() == types.MethodExpr
}

// chosen reports whether the chain around call, which is the last of stack, chooses
// the language with Locale, so that no recipient is asked.
func chosen(info *types.Info, call *ast.CallExpr, stack []ast.Node) bool {
	locale := func(c *ast.CallExpr) bool {
		fn := typeutil.StaticCallee(info, c)

		return fn != nil && fn.Name() == "Locale" && fn.Pkg() != nil && (fn.Pkg().Path() == "go.laravel.com/mail" || fn.Pkg().Path() == "go.laravel.com/notification")
	}
	// The receivers of the chain, down to the call that starts it.
	for e := ast.Expr(call); ; {
		c, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		if locale(c) {
			return true
		}
		sel, ok := unindexed(c.Fun).(*ast.SelectorExpr)
		if !ok {
			break
		}
		e = sel.X
	}
	// The calls that are made on what call gives. The stack starts at a file, so the
	// loop ends before it does.
	for i := len(stack) - 2; ; i-- {
		switch n := stack[i].(type) {
		case *ast.SelectorExpr, *ast.ParenExpr, *ast.IndexExpr:
		case *ast.CallExpr:
			if locale(n) {
				return true
			}
		default:
			return false
		}
	}
}

// unindexed is fun without the type arguments that may follow it.
func unindexed(fun ast.Expr) ast.Expr {
	fun = ast.Unparen(fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		return ast.Unparen(index.X)
	}

	return fun
}
