// Package locale reports a PreferredLocale method that lang never calls, on the
// type of a recipient of an email or a notification. lang looks for a method
// PreferredLocale() string alone, of a value or of its pointer
// (internal/translations/replace.go:124), for mail.Mailer.To (mail/mail.go:312) and
// for the notifiables of a notification (notification/notification.go:276). With
// another signature, the email is written in the sender's language, and nothing says
// so. Line numbers are those of go.laravel.com v0.5.0.
//
// A program may use a method of this name for a purpose of its own, and set the
// language with Locale or lang.WithLocale: a notification may do so in its Messages, and
// an email in its Build. So there is no report when the package that sends, or one below
// it, calls the method. A package that calls it and that the sender doesn't import, such
// as one with a middleware, isn't seen.
package locale

import (
	"go/ast"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	name      = "PreferredLocale"
	signature = "() string"
)

// anySignature stands, among the methods of a Fact, for a method of an interface whose
// signature isn't known whole, such as one that returns a type parameter.
const anySignature = "?"

// A Fact holds the PreferredLocale methods that a package, or one below it, calls: each by
// its types.Func.FullName, or, when it is a method of an interface, by its signature.
type Fact struct{ Called []string }

// AFact marks Fact as a fact.
func (*Fact) AFact() {}

// Analyzer finds the PreferredLocale methods that a package, or one below it, calls. Its
// result is the set of them, as a Fact names them.
var Analyzer = &analysis.Analyzer{
	Name:       "preferredlocale",
	Doc:        "find the PreferredLocale methods that a package, or one that it imports, calls",
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[map[string]bool](),
	Run:        func(pass *analysis.Pass) (any, error) { return collect(pass), nil },
}

// collect reads the calls of the package, also those of a method value, and gives them to
// the packages above it with those of its imports. A test that calls a method says nothing
// of what it is for.
func collect(pass *analysis.Pass) map[string]bool {
	called := map[string]bool{}
	for id, obj := range pass.TypesInfo.Uses {
		fn, ok := obj.(*types.Func)
		if !ok || fn.Name() != name || fn.Signature().Recv() == nil || strings.HasSuffix(pass.Fset.Position(id.Pos()).Filename, "_test.go") {
			continue
		}
		key := fn.Origin().FullName()
		if recv := fn.Signature().Recv().Type(); types.IsInterface(recv) {
			if key = jobtype.Signature(recv, name); strings.Contains(key, anySignature) {
				key = anySignature
			}
		}
		called[key] = true
	}
	for _, f := range program.Facts(pass) {
		for _, key := range f.Fact.(*Fact).Called {
			called[key] = true
		}
	}
	if len(called) > 0 {
		pass.ExportPackageFact(&Fact{slices.Sorted(maps.Keys(called))})
	}

	return called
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
	called := pass.ResultOf[Analyzer].(map[string]bool)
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
		if !ok || len(call.Args) < first || chosen(pass.TypesInfo, call, stack) {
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
				check(pass, called, t, arg)
			}
		}

		return true
	})
}

// check reports the PreferredLocale of t at at. A pointer to an interface or to a type
// parameter has no method, so neither has a report: an interface may hold a value of any
// type, and a type parameter may stand for any.
func check(pass *analysis.Pass, called map[string]bool, t types.Type, at ast.Expr) {
	addressed := jobtype.Addressed(t)
	method := jobtype.Method(addressed, name)
	if method == nil {
		return
	}
	declared := jobtype.Signature(addressed, name)
	if declared == signature || called[method.Origin().FullName()] || called[declared] || called[anySignature] {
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

// chosen reports whether the chain around call, which is the last of stack, chooses the
// language with Locale, so that no recipient is asked, or may do so where it isn't seen: in
// what a variable or another function gives the chain, or after the chain ends with a
// mailer that isn't sent yet. A method expression isn't read, since its receiver is an
// argument.
func chosen(info *types.Info, call *ast.CallExpr, stack []ast.Node) bool {
	// The receivers of the chain, down to the function that starts it.
	for e := ast.Expr(call); ; {
		c, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			if !unset(info, stack[0], e) {
				return true
			}

			break
		}
		fn := typeutil.StaticCallee(info, c)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "go.laravel.com/mail" && fn.Pkg().Path() != "go.laravel.com/notification" || fn.Name() == "Locale" {
			return true
		}
		if fn.Signature().Recv() == nil {
			break
		}
		// A method is called through a selector.
		e = unindexed(c.Fun).(*ast.SelectorExpr).X
	}
	// The calls that are made on what call gives. The stack starts at a file, so the
	// loop ends before it does.
	last := call
	for i := len(stack) - 2; ; i-- {
		switch n := stack[i].(type) {
		case *ast.SelectorExpr, *ast.ParenExpr:
			continue
		case *ast.CallExpr:
			if n.Fun == stack[i+1] {
				if fn := typeutil.StaticCallee(info, n); fn != nil && fn.Name() == "Locale" {
					return true
				}
				last = n

				continue
			}
		}

		return jobtype.Spell(info.TypeOf(last)) == "*go.laravel.com/mail.Mailer"
	}
}

// unset reports whether e is a variable of a function that is declared without a value, as
// in var m mail.Mailer, and that nothing in file changes. Any other may hold a mailer or a
// notifier with a locale, and so may one that another struct embeds.
func unset(info *types.Info, file ast.Node, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	if !ok || v.Parent() == v.Pkg().Scope() {
		return false
	}
	if of := jobtype.Spell(v.Type()); of != "go.laravel.com/mail.Mailer" && of != "go.laravel.com/notification.Notifier" {
		return false
	}
	declared := false
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Values) == 0 {
			declared = declared || slices.ContainsFunc(spec.Names, func(name *ast.Ident) bool { return info.Defs[name] == v })
		}

		return !declared
	})

	return declared && !variable.Changed(info, file, v)
}

// unindexed is fun without the type arguments that may follow it.
func unindexed(fun ast.Expr) ast.Expr {
	fun = ast.Unparen(fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		return ast.Unparen(index.X)
	}

	return fun
}
