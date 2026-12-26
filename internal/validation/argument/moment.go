// Package argument reads the arguments that a rule of
// go.laravel.com/validation/rule is built with, and finds those that can't
// work: a value that rule.After and the like panic on, a layout of
// rule.DateFormat without a date or a time, a pattern of rule.Regex or
// rule.NotRegex that no text matches, constants that no value passes, and a
// rule of the application's own whose method validation never calls. Line numbers are those of go.laravel.com
// v0.5.0.
package argument

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"time"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const momentRules = "go.laravel.com/validation/rule."

// moments are the functions that give their argument to dated, with the name
// that each gives it (validation/rule/date.go:80). TestMomentsAreTheFrameworks
// reads the framework's source for them.
var moments = map[string]string{
	momentRules + "After":         "after",
	momentRules + "AfterOrEqual":  "after_or_equal",
	momentRules + "Before":        "before",
	momentRules + "BeforeOrEqual": "before_or_equal",
	momentRules + "DateEquals":    "date_equals",
}

// Moment returns what the function of that full name, called with args, panics
// with, without its "validation: ", or "" when it isn't known to panic. It
// mirrors dated (validation/rule/date.go:126), which tells arguments apart by
// their type first.
func Moment(info *types.Info, function string, args []ast.Expr) string {
	name, ok := moments[function]
	if !ok {
		return ""
	}
	e := ast.Unparen(args[0])
	t := info.TypeOf(e)
	switch typename.Of(t) {
	case "go.laravel.com/date.Date":
		if lit, ok := e.(*ast.CompositeLit); ok && momentIsNoDay(info, lit) {
			return fmt.Sprintf("rule.%s requires a valid date.Date (pass &f.Field to compare against another field)", name)
		}

		return ""
	case "time.Time":
		// Another package can't name a field of time.Time, so a literal is zero.
		if _, ok := e.(*ast.CompositeLit); ok {
			return fmt.Sprintf("rule.%s requires a non-zero time.Time (pass &f.Field to compare against another field)", name)
		}

		return ""
	}
	switch t.Underlying().(type) {
	case *types.Interface:
		// The argument has the type of the value inside. A type parameter has the
		// type it is called with, and an interface under it.
		return ""
	case *types.Pointer:
		if !momentIsNilPointer(info, e) {
			return ""
		}
	}

	return schema.TypeWords("rule.%s takes a field pointer, date.Date, or time.Time, not %s", name, t)
}

// momentIsNoDay reports whether lit, a date.Date, is known to be no day of the
// calendar, with a year from 1 to 9999, as datetime.Date reads its text
// (internal/datetime/parse.go:10).
func momentIsNoDay(info *types.Info, lit *ast.CompositeLit) bool {
	fields := map[string]int64{}
	for i, elt := range lit.Elts {
		name := []string{"Year", "Month", "Day"}[i]
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			name, elt = kv.Key.(*ast.Ident).Name, kv.Value
		}
		value := info.Types[elt].Value
		if value == nil {
			return false
		}
		fields[name], _ = constant.Int64Val(constant.ToInt(value))
	}
	text := fmt.Sprintf("%04d-%02d-%02d", fields["Year"], fields["Month"], fields["Day"])
	_, err := time.Parse(time.DateOnly, text)

	return err != nil || fields["Year"] == 0
}

// momentIsNilPointer reports whether e is nil converted to a pointer type, such
// as (*date.Date)(nil).
func momentIsNilPointer(info *types.Info, e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)

	return ok && info.Types[call.Fun].IsType() && info.Types[call.Args[0]].IsNil()
}
