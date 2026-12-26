// Package body reports a body of an email that is never sent. The framework renders a
// View over the HTML of the message, and renders a TextView only when the message has no
// Text. It says nothing.
//
// What a Build method or a function returns is sent as it is only where the framework is
// given it. Another package may wrap the mailable, clear its View, and send its HTML. So
// the report is in the package that gives it to the framework, and a fact on the method or
// the function tells that package of the body.
package body

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	framework        = "go.laravel.com"
	mailPath         = framework + "/mail"
	notificationPath = framework + "/notification"
)

// words are the report of each field that is never sent.
var words = map[string]string{
	"HTML":     "%s is never sent, since View is set, and what the view renders replaces it: remove HTML, or View%s",
	"TextView": "%s is never rendered, since Text is set, and is the plain-text body already: remove TextView, or Text%s",
}

// A Fact is that of a function, such as a Build method, that returns a message with fields
// that are never sent, and whose email its package doesn't give to the framework itself.
type Fact struct {
	// Fields are keys of words.
	Fields []string
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each function, and gives the Reports of each package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelmailbodies",
	Doc:        "find the functions that make an email with a body that is never sent, and those whose email the framework is given",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each body of a mail.Message that the framework gets as it is written, and
// never sends.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	if strings.HasPrefix(pass.Pkg.Path()+"/", framework+"/") || !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	report := func(at ast.Expr, field, subject, where string) {
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), Message: fmt.Sprintf(words[field], subject, where)})
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	rebuilt, rebuiltInTests := builtAgain(pass, in, false), builtAgain(pass, in, true)
	handedOver := senders(pass, in, rebuilt)
	facts := map[*types.Func]Fact{}
	for cur := range in.Root().Preorder((*ast.CompositeLit)(nil)) {
		lit := cur.Node().(*ast.CompositeLit)
		if !isNamed(pass.TypesInfo.TypeOf(lit), mailPath, "Message") {
			continue
		}
		cur = unparenthesized(cur)
		again := rebuilt
		if dispatch.InTest(pass, lit.Pos()) {
			again = rebuiltInTests
		}
		fn := returner(pass, cur)
		certain := fn == nil && handed(pass, cur, again) ||
			fn != nil && slices.ContainsFunc(handedOver, func(s sender) bool { return s.fn == fn })
		if !certain && (fn == nil || again(fn)) {
			continue
		}
		for _, lost := range lostOf(pass, lit) {
			if certain {
				report(lost.value, lost.field, "this "+lost.field, "")

				continue
			}
			if fields := facts[fn].Fields; !slices.Contains(fields, lost.field) {
				facts[fn] = Fact{append(fields, lost.field)}
			}
		}
	}
	for fn, fact := range facts {
		pass.ExportObjectFact(fn, &fact)
	}
	for i, s := range handedOver {
		var fact Fact
		// One report of a function is enough, however often its email is sent.
		if !hint.Ours(pass, s.fn.Pkg()) || !pass.ImportObjectFact(s.fn, &fact) ||
			slices.ContainsFunc(handedOver[:i], func(other sender) bool { return other.fn == s.fn }) {
			continue
		}
		for _, field := range fact.Fields {
			report(s.at, field, "the "+field+" of this email", ", in "+ended.Name(s.fn))
		}
	}

	return reports
}

// A sender is a function whose email the framework is given at a place: the Build method of
// a value, or a function that gives a mail.Mailable.
type sender struct {
	fn *types.Func
	at ast.Expr
}

// senders returns the functions whose email the package gives to the framework outside its
// tests, wherever they are declared, but for those that the package may build itself.
func senders(pass *analysis.Pass, in *inspector.Inspector, rebuilt func(*types.Func) bool) (found []sender) {
	for cur := range in.Root().Preorder((*ast.CallExpr)(nil), (*ast.CompositeLit)(nil), (*ast.Ident)(nil), (*ast.SelectorExpr)(nil), (*ast.UnaryExpr)(nil)) {
		e := cur.Node().(ast.Expr)
		if !handed(pass, unparenthesized(cur), rebuilt) || dispatch.InTest(pass, e.Pos()) {
			continue
		}
		fn := jobtype.Method(pass.TypesInfo.TypeOf(e), "Build")
		if call, ok := e.(*ast.CallExpr); ok && types.IsInterface(pass.TypesInfo.TypeOf(e)) {
			fn = typeutil.StaticCallee(pass.TypesInfo, call)
		}
		if fn != nil && !rebuilt(fn.Origin()) {
			found = append(found, sender{fn.Origin(), e})
		}
	}

	return found
}

// unparenthesized returns the outermost of the parentheses around cur, or cur.
func unparenthesized(cur inspector.Cursor) inspector.Cursor {
	for {
		if _, ok := cur.Parent().Node().(*ast.ParenExpr); !ok {
			return cur
		}
		cur = cur.Parent()
	}
}

// A lost is a field of a literal that is never sent, a key of words, with its value.
type lost struct {
	field string
	value ast.Expr
}

// lostOf returns the fields of a literal of mail.Message that another one replaces.
func lostOf(pass *analysis.Pass, lit *ast.CompositeLit) (found []lost) {
	fields := map[string]ast.Expr{}
	for _, element := range lit.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			fields[pair.Key.(*ast.Ident).Name] = pair.Value
		}
	}
	if html, view := fields["HTML"], fields["View"]; given(pass, html) && view != nil && constantText(pass, view) != "" {
		found = append(found, lost{"HTML", html})
	}
	if textView, text := fields["TextView"], fields["Text"]; given(pass, textView) && text != nil && nonEmpty(pass, text) {
		found = append(found, lost{"TextView", textView})
	}

	return found
}

// given reports whether a field has a value that may hold something: it is written, and
// isn't the constant "".
func given(pass *analysis.Pass, value ast.Expr) bool {
	if value == nil {
		return false
	}
	constantValue := pass.TypesInfo.Types[value].Value

	return constantValue == nil || constant.StringVal(constantValue) != ""
}

// constantText is the constant text of value, or "" when it has none.
func constantText(pass *analysis.Pass, value ast.Expr) string {
	if v := pass.TypesInfo.Types[value].Value; v != nil {
		return constant.StringVal(v)
	}

	return ""
}

// nonEmpty reports whether value is certain to hold some text: a constant that isn't
// empty, a sum with such a part, or a fmt.Sprintf whose format starts with text.
func nonEmpty(pass *analysis.Pass, value ast.Expr) bool {
	if constantText(pass, value) != "" {
		return true
	}
	switch value := ast.Unparen(value).(type) {
	case *ast.BinaryExpr:
		return value.Op == token.ADD && (nonEmpty(pass, value.X) || nonEmpty(pass, value.Y))
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(pass.TypesInfo, value)
		if fn == nil || fn.FullName() != "fmt.Sprintf" {
			return false
		}
		format := constantText(pass, value.Args[0])

		return format != "" && !strings.HasPrefix(format, "%")
	}

	return false
}

// handed reports whether the framework gets the expression at cur, a mail.Mailable, with no
// code in between that can change its message: it is given to a function of the framework as
// one, or is the Mail of a notification.Messages, unless the package opens some
// mail.Mailable.
func handed(pass *analysis.Pass, cur inspector.Cursor, rebuilt func(*types.Func) bool) bool {
	given := cur.Node()
	switch parent := cur.Parent().Node().(type) {
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(pass.TypesInfo, parent)
		if fn == nil || !strings.HasPrefix(fn.Pkg().Path(), framework) {
			return false
		}
		signature := fn.Type().(*types.Signature)
		for i, arg := range parent.Args {
			if arg == given && i < signature.Params().Len() && isNamed(signature.Params().At(i).Type(), mailPath, "Mailable") {
				return true
			}
		}
	case *ast.KeyValueExpr:
		key, ok := parent.Key.(*ast.Ident)
		if !ok || key.Name != "Mail" || parent.Value != given {
			return false
		}

		return !rebuilt(nil) && isNamed(pass.TypesInfo.TypeOf(cur.Parent().Parent().Node().(ast.Expr)), notificationPath, "Messages")
	}

	return false
}

// returner returns the function that returns the literal at cur, or nil. It is nil for a
// function literal too, whose callers aren't known. Only a Build method, or a function that
// gives a mail.Mailable, is ever a sender's, so the fact of any other says nothing.
func returner(pass *analysis.Pass, cur inspector.Cursor) *types.Func {
	if _, ok := cur.Parent().Node().(*ast.ReturnStmt); !ok {
		return nil
	}
	// A return statement is in a function, and the first that encloses it is its own.
	var outer inspector.Cursor
	for outer = range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		break
	}
	decl, ok := outer.Node().(*ast.FuncDecl)
	if !ok {
		return nil
	}

	return pass.TypesInfo.Defs[decl.Name].(*types.Func)
}

// builds reports whether signature is that of the Build method of a mail.Mailable.
func builds(signature *types.Signature) bool {
	params, results := signature.Params(), signature.Results()

	return signature.Recv() != nil && params.Len() == 1 && typename.Is(params.At(0).Type(), "context.Context") &&
		results.Len() == 1 && isNamed(results.At(0).Type(), mailPath, "Message")
}

// builtAgain returns a function that reports whether the package may build what a function
// returns itself, and change the message before the framework gets it: it refers to that
// Build method, or it opens some mail.Mailable, which may be any. For nil, only the second
// counts. It opens one with a Build of an interface, as a mailable that wraps another
// does, or with a type assertion. What the package's tests build counts only with inTests,
// for an email that a test makes: a test of the application's emails only looks at them.
func builtAgain(pass *analysis.Pass, in *inspector.Inspector, inTests bool) func(*types.Func) bool {
	used := map[*types.Func]bool{}
	anyOf := false
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil), (*ast.TypeAssertExpr)(nil)}, func(n ast.Node) {
		if !inTests && dispatch.InTest(pass, n.Pos()) {
			return
		}
		switch n := n.(type) {
		case *ast.SelectorExpr:
			fn, ok := pass.TypesInfo.Uses[n.Sel].(*types.Func)
			if !ok || fn.Name() != "Build" || !builds(fn.Signature()) {
				return
			}
			used[fn.Origin()] = true
			anyOf = anyOf || types.IsInterface(fn.Signature().Recv().Type())
		case *ast.TypeAssertExpr:
			anyOf = anyOf || isNamed(pass.TypesInfo.TypeOf(n.X), mailPath, "Mailable")
		}
	})

	return func(method *types.Func) bool { return anyOf || used[method] }
}

// isNamed reports whether t is the type name of the package at path.
func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path
}
