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
	var held form.Dates
	if limit != nil {
		if limited, held = form.DatesIn(limit.Type); limited != nil {
			want &= held
		}
	}
	if value == nil || read&want != 0 {
		return
	}
	format, args := "rule.%s on %s.%s fails for every value", []any{name, c.form.Type, field.Path}
	switch {
	case read&rule.reads != 0:
		reason := "it can't compare %s with %s"
		args = append(args, value, limited)
		if limit.Path != "" {
			reason += ", which %s.%s holds"
			args = append(args, c.form.Type, limit.Path)
		}
		format += because(reason, c.dateFix(name, held, field, limit))
	case name == "DateFormat" && read != 0:
		format += because("it checks text, and the field holds a %s, which input writes "+writtenDates[read], "remove the rule")
		args = append(args, value)
	default:
		format += ": it checks " + rule.words + ", not %s"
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

// writtenDates say how input writes a date of each kind (web/bind.go:479, :486).
var writtenDates = map[form.Dates]string{
	form.Calendar: "as 2006-01-02",
	form.Instant:  "in RFC 3339",
}

// midnights say how each rule compares a time.Time with a day, by the midnight that starts
// it or the one that ends it. A rule that takes only the midnight that starts the day, or
// refuses the rest of it, is another check. For rule.DateEquals, no one rule does it.
var midnights = map[string]string{
	"After":         "use rule.AfterOrEqual with the midnight that ends the day, which AddDays(1) and In give",
	"AfterOrEqual":  "convert the date.Date with its In method, which gives the midnight that starts the day",
	"Before":        "convert the date.Date with its In method, which gives the midnight that starts the day",
	"BeforeOrEqual": "use rule.Before with the midnight that ends the day, which AddDays(1) and In give",
}

// dateFix says how the rule of that name can compare field with limit, which holds the
// other kind of date, a date.Date or a time.Time. It returns "" when limit holds neither,
// as held says, when the user can't change both fields, and when no rule does.
func (c *check) dateFix(name string, held form.Dates, field, limit *form.Field) string {
	switch {
	case limit.Path != "" && (held == 0 || !c.declares(field) || !c.declares(limit)):
		return ""
	case limit.Path != "":
		return "make both a date.Date, or both a time.Time"
	case held == form.Instant:
		return "convert the time.Time with date.Of, which gives the day in its time zone"
	}

	return midnights[name]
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
