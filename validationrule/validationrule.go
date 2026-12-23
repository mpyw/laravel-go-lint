// Package validationrule defines an analyzer that reports six mistakes in
// how a form's rules are written. The first three panic on every request.
//
// One is a rule of go.laravel.com/validation/rule that panics when it is
// built: Regex or NotRegex given a constant pattern that doesn't compile, such
// as one with a lookahead, which Go's regular expressions don't have. A form's
// Rules method builds its rules on every request.
//
// Another is a field pointer that isn't of a field that input can name, such
// as one to an unexported field or to another variable, among the rules that
// validation.For and the like are given.
//
// The third is a rule.Each there on a field that holds no items, such as a
// string.
//
// The fourth is a rule that looks for the field's value in a database, such as
// rule.Exists, there on a field that it can't compare with a column, such as a
// list. It fails for every value, without a query.
//
// The fifth is a rule.Distinct there outside rule.Each, which has nothing to
// compare its value with, and never fails.
//
// The last is a rule that checks an upload, such as rule.Image, there on a list,
// a map, or an array, which fails for every value.
//
// The framework compiles a pattern with regexp.MustCompile, and so does
// the analyzer. The Go version that built the analyzer decides which
// patterns compile, and the words of the report.
package validationrule

import (
	"go/ast"
	"go/constant"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/validation/rules"
)

const rulePath = "go.laravel.com/validation/rule"

// Analyzer reports constant patterns of rule.Regex and rule.NotRegex that
// don't compile, field pointers that validation.For refuses, each rule.Each on
// a field that holds no items, each database rule on a field that it can't
// compare with a column, each rule.Distinct outside rule.Each, and each rule of
// an upload on a list.
var Analyzer = &analysis.Analyzer{
	Name:     "validationrule",
	Doc:      "report go.laravel.com/validation/rule's Regex and NotRegex given a constant pattern that doesn't compile, which panic when the rule is built, a pointer given to rule.Field or a comparison such as rule.Same that isn't of a field of the form that input can name, and rule.Each on a field that isn't a slice, an array, or a map with string keys, both of which validation.For panics on, rule.Exists, rule.Unique, model.Exists, and model.Unique on a list, a map, or a struct, which they fail without a query, and rule.Distinct outside rule.Each, which never fails, and rule.File, rule.Image, rule.Mimes, and rule.Extensions on a list, an array, or a map, which they always fail",
	URL:      "https://mpyw.github.io/laravel-go-lint/validation/#validationrule",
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
