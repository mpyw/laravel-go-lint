// Package validationrule defines an analyzer that reports mistakes in how a
// form's rules are written. The first three panic on every request.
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
// The sixth is a rule that checks an upload, such as rule.Image, there on a list,
// a map, or an array, which fails for every value.
//
// The seventh is a rule that reads a date, such as rule.Date or rule.After, there
// on a field without a date that it can read or compare, such as a rule.Date on a
// time.Time, which fails for every value too.
//
// The eighth is a rule that checks the field's size, such as rule.Max, there on
// a field that has none, such as a bool or a time, or one that compares two
// fields that are measured by different things, such as rule.GT with a number and
// a text. It fails for every value.
//
// The ninth is a rule that reads text, such as rule.Email, or a list, such as
// rule.Contains, there on a field that never holds one, and rule.Password on a
// field that isn't exactly a string. It fails for every value.
//
// The tenth is a comparison there with the field itself, such as rule.Same,
// which fails for every value, or for none.
//
// The eleventh is a rule of the application's own whose Implicit method
// validation never calls, since it has a pointer receiver and the rule is a
// value, or another signature.
//
// The others are of the argument that a rule is built with. rule.After and the
// like panic on one that is no field pointer, date, or time, such as text.
// rule.DateFormat given a layout that Go finds no date or time in, such as
// "Y-m-d", accepts only that text. rule.Regex given a pattern that no text
// matches, such as "/^a$/", fails for every value, and rule.NotRegex passes
// every text. Constants such as rule.Between(10, 1) let no value pass, as
// rule.Password.Max(6) does without Min.
//
// The framework compiles a pattern with regexp.MustCompile, and so does
// the analyzer. The Go version that built the analyzer decides which
// patterns compile, and the words of the report.
package validationrule

import (
	"cmp"
	"go/ast"
	"go/constant"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/argument"
	"github.com/mpyw/laravel-go-lint/internal/validation/rules"
)

const rulePath = "go.laravel.com/validation/rule"

// Analyzer reports constant patterns of rule.Regex and rule.NotRegex that
// don't compile, or that no text matches, layouts of rule.DateFormat without a
// date or a time, values that rule.After and the like refuse, field pointers
// that validation.For refuses, each rule.Each on a field that holds no items,
// each database rule on a field that it can't compare with a column, each
// rule.Distinct outside rule.Each, each rule of an upload on a list, each rule
// of a date on a field without one that it can read or compare, and each rule of
// a size on a field that has none, or on two that can't be compared.
var Analyzer = &analysis.Analyzer{
	Name:     "validationrule",
	Doc:      "report go.laravel.com/validation/rule's Regex and NotRegex given a constant pattern that doesn't compile, which panic when the rule is built, a pointer given to rule.Field or a comparison such as rule.Same that isn't of a field of the form that input can name, and rule.Each on a field that isn't a slice, an array, or a map with string keys, both of which validation.For panics on, rule.Exists, rule.Unique, model.Exists, and model.Unique on a list, a map, or a struct, which they fail without a query, and rule.Distinct outside rule.Each, which never fails, and rule.File, rule.Image, rule.Mimes, and rule.Extensions on a list, an array, or a map, which they always fail, rule.Date on a time.Time, rule.DateTime on a date.Date, rule.DateFormat on a field that isn't text, a comparison such as rule.After between a date.Date and a time.Time, and any of these rules on a field without a date, which always fail too, rule.Min, rule.Max, rule.Between, rule.Size, rule.GT, rule.GTE, rule.LT, and rule.LTE on a field without a size, such as a bool or a time.Time, or on a number and a text, which they always fail too, rule.After, rule.AfterOrEqual, rule.Before, rule.BeforeOrEqual, and rule.DateEquals given anything but a field pointer, a date, or a time, which panic, rule.DateFormat given only layouts that Go finds no date or time in, such as \"Y-m-d\", and Regex and NotRegex given a pattern that no text matches, such as \"/^a$/\", rules of text such as rule.Email and rules of a list such as rule.Contains on a field that holds neither, rule.Password on a field that isn't a string, a comparison such as rule.Same of a field with itself, constants such as rule.Between(10, 1) that no value passes, and an Implicit method of a rule that validation never calls",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/validation/#validationrule",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
		in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
			call := n.(*ast.CallExpr)
			fn := typeutil.StaticCallee(pass.TypesInfo, call)
			if fn == nil {
				return
			}
			switch name := typename.Function(fn); name {
			case rulePath + ".Regex", rulePath + ".NotRegex":
				pattern := pass.TypesInfo.Types[call.Args[0]].Value
				if pattern == nil {
					return
				}
				text := constant.StringVal(pattern)
				if message := cmp.Or(hint.Add(compilePanic(text), argument.PatternHint(text)), argument.Pattern(fn.Name(), text)); message != "" {
					pass.ReportRangef(call.Args[0], "%s", message)
				}
			case rulePath + ".DateFormat":
				if message := argument.Layouts(pass.TypesInfo, call); message != "" {
					pass.ReportRangef(call, "%s", message)
				}
			case rulePath + ".Field", rulePath + ".Each", rulePath + ".When", rulePath + ".Message":
				argument.CustomUnseen(pass, fn.Name(), call)
			default:
				if message := argument.Moment(pass.TypesInfo, name, call.Args); message != "" {
					pass.ReportRangef(call.Args[0], "%s", message)
				}
				if message := argument.Bounds(pass.TypesInfo, name, call); message != "" {
					pass.ReportRangef(call, "%s", message)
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
