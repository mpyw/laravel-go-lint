// Package validation defines an analyzer that reports four mistakes in a
// form, each of which panics on every request.
//
// One is a rule of go.laravel.com/validation/rule that panics when it is
// built: Regex or NotRegex given a constant pattern that doesn't compile, such
// as one with a lookahead, which Go's regular expressions don't have. A form's
// Rules method builds its rules on every request.
//
// Another is a validation.Sometimes that isn't the type of a struct's named
// field, such as []validation.Sometimes[string], in the type of a form that
// web.Request binds or that validation.Validate checks.
//
// The third is a field pointer that isn't of a field that input can name, such
// as one to an unexported field or to another variable, among the rules that
// validation.For and the like are given.
//
// The fourth is a rule.Each there on a field that holds no items, such as a
// string.
//
// The framework compiles a pattern with regexp.MustCompile, and so does
// the analyzer. The Go version that built the analyzer decides which
// patterns compile, and the words of the report.
package validation

import (
	"go/ast"
	"go/constant"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/validation/rules"
)

const rulePath = "go.laravel.com/validation/rule"

// Analyzer reports constant patterns of rule.Regex and rule.NotRegex that
// don't compile, forms with a misplaced validation.Sometimes, field pointers
// that validation.For refuses, and each rule.Each on a field that holds no
// items.
var Analyzer = &analysis.Analyzer{
	Name:     "validation",
	Doc:      "report go.laravel.com/validation/rule's Regex and NotRegex given a constant pattern that doesn't compile, which panic when the rule is built, a form's validation.Sometimes that isn't a struct field's type, which binding and validation panic on, a pointer given to rule.Field or a comparison such as rule.Same that isn't of a field of the form that input can name, and rule.Each on a field that isn't a slice, an array, or a map with string keys, both of which validation.For panics on",
	URL:      "https://mpyw.github.io/laravel-go-lint/validation/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
		in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
			call := n.(*ast.CallExpr)
			fn := typeutil.StaticCallee(pass.TypesInfo, call)
			if fn == nil {
				return
			}
			switch fn.FullName() {
			case rulePath + ".Regex", rulePath + ".NotRegex":
				pattern := pass.TypesInfo.Types[call.Args[0]].Value
				if pattern == nil {
					return
				}
				if message := compilePanic(constant.StringVal(pattern)); message != "" {
					pass.ReportRangef(call.Args[0], "%s", message)
				}
			}
		})
		entry.Run(pass)
		rules.Run(pass)

		return nil, nil
	},
}

// compilePanic is what regexp.MustCompile, which Regex and NotRegex call
// before anything else (validation/rule/format.go:238, :244), panics with
// for pattern, or "" when it compiles.
func compilePanic(pattern string) (message string) {
	defer func() { message, _ = recover().(string) }()
	regexp.MustCompile(pattern)

	return ""
}
