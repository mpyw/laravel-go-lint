// The check of a size rule reads a form's rules as rules.go does, so it joins
// its namespace.
//
//declscope:namespace rules

package rules

import (
	"go/ast"
	"go/types"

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

// measured say what a field that is measured by each thing does, as one that it is
// compared with has to do too.
var measured = map[form.Measure]string{
	form.Unmeasured: "has a size",
	form.Length:     "holds text",
	form.Value:      "holds a number",
	form.ItemCount:  "holds a list or a map",
}

// sizelessFix says what to do with a rule that needs the size of a field of type t, which
// has none, or is empty when the rule may stand for a check that only the user knows, as
// on an amount.
func sizelessFix(t types.Type) string {
	value, dates := form.DatesIn(t)
	if dates != 0 {
		return "remove the rule, or compare the date with a rule such as rule.After"
	}
	// Only a bool is a basic type without a size.
	if _, ok := value.Underlying().(*types.Basic); ok {
		return "remove the rule, or use rule.Accepted if the value must be true"
	}

	return ""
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
	format := "rule.%s on %s.%s fails for every value"
	args := []any{name, c.form.Type, field.Path}
	measure := form.MeasureOf(field.Type)
	against := measure
	if other != nil {
		against = form.MeasureOf(other.Type)
	}
	switch {
	case measure == form.Sizeless:
		fix := ""
		if dated == "" {
			fix = sizelessFix(field.Type)
		}
		format += because("it needs a size, and %s has none", fix)
		args = append(args, field.Type)
		if other != nil && form.AreDates(field.Type, other.Type) {
			format += "; use rule." + dated + " to compare dates"
		}
	case against == form.Sizeless:
		format += because("it compares two sizes, and %s, the type of %s.%s, has none", "give it a field that "+measured[measure])
		args = append(args, other.Type, c.form.Type, other.Path)
	case measure == against || measure == form.Unmeasured || against == form.Unmeasured:
		return
	default:
		format += ", since it can't compare the %s of %s with the %s of %s, which %s.%s holds"
		args = append(args, measure, field.Type, against, other.Type, c.form.Type, other.Path)
		text := field
		if against == form.Length {
			text = other
		}
		if measure != form.ItemCount && against != form.ItemCount && c.declares(text) {
			format += ": make %s.%s a number, such as int, if it holds one"
			args = append(args, c.form.Type, text.Path)
		}
	}
	if words := schema.TypeWords(format, args...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}
