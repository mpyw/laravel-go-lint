// Package prompt reports the options of a go.laravel.com/console prompt that
// make it fail each time, before it asks: a default or a check of another type
// than its answer, and a default of a search. Line numbers are those of
// go.laravel.com v0.5.0.
package prompt

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/printed"
)

// The framework's words, without its package's prefix: those of mistyped,
// checksOf, and Search (console/prompt.go:838, :863, :547).
const (
	mistyped    = "the default %v of the prompt %q is a %v, but its answers are %v"
	misvalidate = "the prompt %q validates its answers as %v, but they're %v"
	defaulted   = "the search prompt %q doesn't accept a default"
)

const console = "go.laravel.com/console."

// A kind is what a prompt does with its options.
type kind struct {
	// choices is whether an argument, such as a menu's items, comes between
	// the question and the options.
	choices bool
	// many is whether the prompt reads the values of Defaults.
	many bool
	// search is whether the prompt refuses a default.
	search bool
}

// kinds are the methods of a *console.Console that take options.
// TestKindsAreTheFrameworks reads the framework's source for them.
var kinds = map[string]kind{
	"Ask":         {},
	"Secret":      {},
	"Choice":      {choices: true},
	"Select":      {choices: true},
	"MultiChoice": {choices: true, many: true},
	"MultiSelect": {choices: true, many: true},
	"Search":      {choices: true, search: true},
}

// Run reports the options that are written in a prompt's call. Each of the
// mistakes fails the prompt by itself, so one call may have several reports.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		k, ok := kinds[fn.Name()]
		if !ok || fn.FullName() != "(*go.laravel.com/console.Console)."+fn.Name() {
			return
		}
		// The type of a method expression has the receiver first. One call
		// may give all the arguments, as in c.Ask(port()).
		signature := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
		first := signature.Params().Len() - 1
		if len(call.Args) < first {
			return
		}
		at := first - 1
		if k.choices {
			at--
		}
		question, ok := printed.Of(pass.TypesInfo, call.Args[at])
		if !ok {
			return
		}
		// A menu that picks several gives a slice of its answers.
		answer := signature.Results().At(0).Type()
		if list, ok := answer.(*types.Slice); ok {
			answer = list.Elem()
		}
		p := prompt{pass, question, answer}
		p.check(k, call.Args[first:])
	})
}

// A prompt is a call that asks a question, and the type of its answer.
type prompt struct {
	*analysis.Pass
	question string
	answer   types.Type
}

// check reports the options that fail the prompt.
func (p prompt) check(k kind, options []ast.Expr) {
	refused := false
	for i, option := range options {
		switch call, name := p.option(option); {
		case name == "Validate":
			p.validate(call)
		case k.search && (name == "Default" || name == "Defaults"):
			// One error says it, however many there are.
			if !refused {
				p.ReportRangef(call, defaulted, p.question)
			}
			refused = true
		case name == "Default" && !p.replaced(options[i+1:]):
			p.typed(call.Args[0])
		case name == "Defaults" && k.many:
			for _, value := range call.Args {
				p.typed(value)
			}
		}
	}
}

// replaced reports whether one of the later options may be a Default, which
// replaces an earlier one (console/prompt.go:31).
func (p prompt) replaced(later []ast.Expr) bool {
	return slices.ContainsFunc(later, func(option ast.Expr) bool {
		_, name := p.option(option)

		return name == "" || name == "Default"
	})
}

// option returns an option's call of a function of console, and the
// function's name, or "" for any other option.
func (p prompt) option(option ast.Expr) (*ast.CallExpr, string) {
	call, ok := ast.Unparen(option).(*ast.CallExpr)
	if !ok {
		return nil, ""
	}
	fn := typeutil.StaticCallee(p.TypesInfo, call)
	if fn == nil || fn.FullName() != console+fn.Name() {
		return nil, ""
	}

	return call, fn.Name()
}

// typed reports a default whose type isn't that of the answer. It leaves out
// one whose words it can't tell, and an answer of an interface type, which a
// value of another type may be.
func (p prompt) typed(value ast.Expr) {
	t := p.TypesInfo.TypeOf(value)
	text, ok := printed.Of(p.TypesInfo, value)
	if !ok || types.IsInterface(p.answer) || types.Identical(t, p.answer) {
		return
	}
	if words := schema.TypeWords(mistyped, text, p.question, t, p.answer); words != "" {
		p.ReportRangef(value, "%s", words)
	}
}

// validate reports a check of another type than the answer's. The framework
// asks for a function of exactly the answer's type, so an interface that the
// answer implements is another type too.
func (p prompt) validate(call *ast.CallExpr) {
	check := p.TypesInfo.TypeOf(call.Fun).(*types.Signature).Params().At(0).Type().(*types.Signature)
	checked := check.Params().At(0).Type()
	if types.Identical(checked, p.answer) {
		return
	}
	if words := schema.TypeWords(misvalidate, p.question, checked, p.answer); words != "" {
		p.ReportRangef(call, "%s", hint.Add(words, p.checking(checked)))
	}
}

// checking is the hint for a check of the type checked, which says what to give
// Validate. One that wants a number of a text has to read it. A type with a name
// may be no number to the user, as time.Duration.
func (p prompt) checking(checked types.Type) string {
	fix := "give Validate a func(%v) error"
	basic, ok := types.Unalias(checked).(*types.Basic)
	if ok && basic.Info()&types.IsNumeric != 0 && types.Identical(p.answer, types.Typ[types.String]) {
		fix += ", and parse the number in it"
	}

	return schema.TypeWords(fix, p.answer)
}
