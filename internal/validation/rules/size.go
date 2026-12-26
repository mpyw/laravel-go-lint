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

// sizedBy say what a field that is measured by each thing does, as one that it is
// compared with has to do too.
var sizedBy = map[form.Measure]string{
	form.MeasureUnknown:   "has a size",
	form.MeasureLength:    "holds text",
	form.MeasureValue:     "holds a number",
	form.MeasureItemCount: "holds a list or a map",
}

// sizeNames name what the rule compares of a field that is measured by each thing, before
// the field.
var sizeNames = map[form.Measure]string{
	form.MeasureLength:    "length of",
	form.MeasureValue:     "number in",
	form.MeasureItemCount: "item count of",
}

// sizelessFix says what to do with a rule that needs the size of a field of type t, which
// has none, or is empty when the rule may stand for a check that only the user knows, as
// on an amount.
func sizelessFix(t types.Type) string {
	value, dates := form.DatesIn(t)
	if dates != 0 {
		return "compare it with a rule such as rule.After"
	}
	// Only a bool is a basic type without a size.
	if _, ok := value.Underlying().(*types.Basic); ok {
		return "remove the rule"
	}

	return ""
}

// comparedSizesFix says what to do with a rule that compares a field of that measure with one
// of type t, which has no size. dated is the rule that compares two dates in the same way,
// and reads text too. It is empty when the user may mean another check, as on an amount.
func comparedSizesFix(measure form.Measure, t types.Type, dated string) string {
	value, dates := form.DatesIn(t)
	if _, ok := value.Underlying().(*types.Basic); ok {
		return "give it a field that " + sizedBy[measure]
	}
	if dates != 0 && measure == form.MeasureLength {
		return "use rule." + dated + " to compare dates"
	}

	return ""
}

// size reports e, the rule of that name, when it fails for every value of
// field: field, or the other field that the rule compares it with, has no
// size, or the two are measured by different things
// (validation/rule/size.go:241, :674). other is nil when the rule takes none,
// or it isn't known. The rule isn't checked for a value that is missing or null.
//
//declscope:shared // rules.go calls it for each rule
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
	case measure == form.MeasureNone:
		fix := ""
		if dated == "" {
			fix = sizelessFix(field.Type)
		}
		if other != nil && form.AreDates(field.Type, other.Type) {
			fix = "use rule." + dated + " to compare dates"
		}
		format += because("%s has no size", fix)
		args = append(args, article(field.Type))
	case against == form.MeasureNone:
		format += because("%s is %s, which has no size", comparedSizesFix(measure, other.Type, dated))
		args = append(args, other.Path, article(other.Type))
	case measure == against || measure == form.MeasureUnknown || against == form.MeasureUnknown:
		return
	case !schema.TypeSpellable(field.Type) || !schema.TypeSpellable(other.Type):
		// The other cases name the type, so they give no report on such a one either.
		return
	default:
		fix := ""
		text := field
		if against == form.MeasureLength {
			text = other
		}
		if measure != form.MeasureItemCount && against != form.MeasureItemCount && c.declares(text) {
			fix = "make " + text.Path + " a number, such as int, if it holds one"
		}
		format += because("it can't compare the %s %s with the %s %s", fix)
		args = append(args, sizeNames[measure], field.Path, sizeNames[against], other.Path)
	}
	if words := schema.TypeWords(format, args...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}
