// The check of a size rule reads a form's rules as rules.go does, so it joins
// its namespace.
//
//declscope:namespace rules

package rules

import (
	"go/ast"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// sizeRules are the functions of package rule that check a field's size. One
// that compares it with another field's comes with the function that compares
// two dates in the same way. TestSizeRulesAreTheFrameworks reads the
// framework's source for them.
var sizeRules = map[string]string{
	"Between": "",
	"GT":      "After",
	"GTE":     "AfterOrEqual",
	"LT":      "Before",
	"LTE":     "BeforeOrEqual",
	"Max":     "",
	"Min":     "",
	"Size":    "",
}

// size reports e, the rule of that name, when it fails for every value of
// field: field, or the other field that the rule compares it with, has no
// size, or the two are measured by different things
// (validation/rule/size.go:241, :674). other is nil when the rule takes none,
// or it isn't known. The rule isn't checked for a value that is missing or null.
func (c *check) size(name string, e ast.Expr, field, other *form.Field) {
	dated, ok := sizeRules[name]
	if !ok || field == nil {
		return
	}
	const sizeless = "it needs a size, and %s has none"
	format := "rule.%s on %s.%s fails for every value: "
	args := []any{name, c.form.Type, field.Path}
	measure := form.MeasureOf(field.Type)
	against := measure
	if other != nil {
		against = form.MeasureOf(other.Type)
	}
	switch {
	case measure == form.Sizeless:
		format += sizeless
		args = append(args, field.Type)
		if other != nil && form.AreDates(field.Type, other.Type) {
			format += "; use rule." + dated + " to compare dates"
		}
	case against == form.Sizeless:
		format += sizeless + ", which %s.%s holds"
		args = append(args, other.Type, c.form.Type, other.Path)
	case measure == against || measure == form.Unmeasured || against == form.Unmeasured:
		return
	default:
		format += "it can't compare the %s of %s with the %s of %s"
		args = append(args, measure, field.Type, against, other.Type)
	}
	if words := schema.TypeWords(format, args...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}
