// The check of the date rules is a part of the walk over a form's rules, so it
// joins rules.go's namespace.
//
//declscope:namespace rules

package rules

import (
	"go/ast"
	"go/types"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// A dateRule is what a rule of dates checks.
type dateRule struct {
	reads form.Dates
	// words name the types that hold what it reads.
	words string
	// fix ends a report on a date of the other kind.
	fix string
}

var (
	dateOfEither = dateRule{reads: form.Calendar | form.Instant, words: "a date.Date, a time.Time, or text"}

	// dateRules are the functions and variables of package rule that read a
	// date in the field (validation/rule/date.go). TestDateRulesAreTheFrameworks
	// reads the framework's source for them.
	dateRules = map[string]dateRule{
		"After":         dateOfEither,
		"AfterOrEqual":  dateOfEither,
		"AfterToday":    dateOfEither,
		"Before":        dateOfEither,
		"BeforeOrEqual": dateOfEither,
		"BeforeToday":   dateOfEither,
		"Date":          {reads: form.Calendar, words: "a date.Date or text", fix: "; use rule.DateTime"},
		"DateEquals":    dateOfEither,
		"DateFormat":    {reads: form.Text, words: "text"},
		"DateTime":      {reads: form.Instant, words: "a time.Time or text", fix: "; use rule.Date"},
		"TodayOrAfter":  dateOfEither,
		"TodayOrBefore": dateOfEither,
	}
)

// date reports e, the rule of that name, when it reads no date in any value of
// field, or never one of the kind that limit holds. limit is what the rule
// compares the field with, and nil when it compares with nothing or that isn't
// known. The rule isn't checked for a value that is missing, null, or blank, and
// fails for any other.
func (c *check) date(name string, e ast.Expr, field, limit *form.Field) {
	rule, ok := dateRules[name]
	if !ok || field == nil {
		return
	}
	value, read := form.DatesIn(field.Type)
	want := rule.reads
	var limited types.Type
	if limit != nil {
		var held form.Dates
		if limited, held = form.DatesIn(limit.Type); limited != nil {
			want &= held
		}
	}
	if value == nil || read&want != 0 {
		return
	}
	format, args := "rule.%s on %s.%s fails for every value: ", []any{name, c.form.Type, field.Path}
	if read&rule.reads != 0 {
		format += "it can't compare %s with %s"
		args = append(args, value, limited)
		if limit.Path != "" {
			format += ", which %s.%s holds"
			args = append(args, c.form.Type, limit.Path)
		}
	} else {
		format += "it checks " + rule.words + ", not %s"
		args = append(args, value)
		item, _ := form.Item(field.Type)
		if _, held := form.DatesIn(item); held&want != 0 {
			format += eachFix
		}
		if read != 0 {
			format += rule.fix
		}
	}
	if words := schema.TypeWords(format, args...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// dateLimit returns what a rule such as rule.After, given e, compares the
// field with: other, the field that e is known to point to, or the value of e,
// a field without a path. It returns nil when that isn't known, and when the
// rule refuses the value, as it does one of any type but the two
// (validation/rule/date.go:126).
func (c *check) dateLimit(e ast.Expr, other *form.Field) *form.Field {
	t := c.pass.TypesInfo.TypeOf(e)
	if value, held := form.DatesIn(t); held != 0 && types.Identical(value, t) {
		return &form.Field{Type: t}
	}

	return other
}
