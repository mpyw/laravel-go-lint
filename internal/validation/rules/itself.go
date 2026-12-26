package rules

import (
	"go/ast"
	"go/types"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// itself reports e, the comparison of that name, when other, the field that it
// compares field with, is field itself. It reports false when the rule may still
// depend on the value.
//
//declscope:shared // rules.go calls it for each comparison
func (c *check) itself(name string, e ast.Expr, field, other *form.Field) bool {
	// Inside a rule.Each, the pointer names the list, and field one item of it.
	if field == nil || other == nil || field.Path != other.Path {
		return false
	}
	format := "rule.%s on %s.%s fails for every value"
	switch name {
	case "After", "Before":
		// The words of a date rule say more of a field without a date.
		if value, read := form.DatesIn(field.Type); value != nil && read == 0 {
			return false
		}
	case "GT", "LT":
		if form.MeasureOf(field.Type) == form.MeasureNone {
			return false
		}
	case "Different":
		if !equalsItself(field.Type) {
			return false
		}
	case "Same":
		if !equalsItself(field.Type) {
			return false
		}
		format = "rule.%s on %s.%s never fails"
	case "GTE", "LTE":
		if measure := form.MeasureOf(field.Type); measure == form.MeasureUnknown || measure == form.MeasureNone {
			return false
		}
		format = "rule.%s on %s.%s never fails"
	default:
		// DateEquals, AfterOrEqual, and BeforeOrEqual pass any date, and in text
		// what they read as one, which is a check of its own.
		if _, read := form.DatesIn(field.Type); read != form.DateCalendar && read != form.DateInstant {
			return false
		}
		format = "rule.%s on %s.%s never fails"
	}
	format += ", since it compares the field with itself: give it a pointer to the other field"
	if words := schema.TypeWords(format, name, c.form.Type, field.Path); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}

	return true
}

// equalsItself reports whether each value of type t is known to compare as equal to itself.
// Two readings of one upload may not.
func equalsItself(t types.Type) bool {
	return !form.HoldsUploads(t) && !form.ListsUploads(t) && !form.IsUpload(t)
}
