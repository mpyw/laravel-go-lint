package rules

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"time"

	"github.com/mpyw/laravel-go-lint/internal/datelayout"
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
	dateOfEither = dateRule{reads: form.DateCalendar | form.DateInstant | form.DateText, words: "a date.Date, a time.Time, or text"}

	// dateRules are the functions and variables of package rule that read a
	// date in the field (validation/rule/date.go). TestDateRulesAreTheFrameworks
	// reads the framework's source for them.
	//
	//declscope:shared(test) // text_test.go leaves these rules out
	dateRules = map[string]dateRule{
		"After":         dateOfEither,
		"AfterOrEqual":  dateOfEither,
		"AfterToday":    dateOfEither,
		"Before":        dateOfEither,
		"BeforeOrEqual": dateOfEither,
		"BeforeToday":   dateOfEither,
		"Date":          {reads: form.DateCalendar, words: "a date.Date or text", fix: "use rule.DateTime"},
		"DateEquals":    dateOfEither,
		"DateFormat":    {reads: form.DateText, words: "text"},
		"DateTime":      {reads: form.DateInstant, words: "a time.Time or text", fix: "use rule.Date"},
		"TodayOrAfter":  dateOfEither,
		"TodayOrBefore": dateOfEither,
	}
)

// date reports e, the rule of that name, when it reads no date in any value of
// field, or never one of the kind that limit holds. limit is what the rule
// compares the field with, and nil when it compares with nothing or that isn't
// known. The rule isn't checked for a value that is missing, null, or blank, and
// fails for any other. beside is what dateText gives for the same list.
//
//declscope:shared // rules.go calls it for each rule
func (c *check) date(name string, e ast.Expr, field, limit *form.Field, beside dateTexts) {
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
		// A field of text that the rule compares with may have the same layouts, and one that
		// isn't known any date.
		unsure := beside.rule == "DateFormat" && (rule.reads != dateOfEither.reads || comparisons[name] && (limited == nil || held&form.DateText != 0))
		if read&form.DateText != 0 && beside.rule != "" && beside.reads&want == 0 && !unsure {
			c.dateBeside(name, e, field, limit, held, beside)
		}
		return
	}
	format, args := "rule.%s on %s.%s fails for every value", []any{name, c.form.Type, field.Path}
	switch {
	case read&rule.reads != 0 && limit.Path != "":
		format += because("it can't compare %s, %s, with %s, %s", c.dateFieldsFix(held, field, limit))
		args = append(args, field.Path, article(value), limit.Path, article(limited))
	case read&rule.reads != 0:
		_, call := c.built(e)
		format += because("it can't compare %s, %s, with %s", dateLimitFix(name, held, call.Args[0]))
		args = append(args, field.Path, article(value), article(limited))
	case name == "DateFormat" && read != 0:
		format += because("the field is %s, not text", "remove the rule")
		args = append(args, article(value))
	default:
		fix := ""
		item, _ := form.Item(field.Type)
		if _, held := form.DatesIn(item); held&want != 0 {
			fix = eachFix
		} else if read != 0 {
			fix = rule.fix
		}
		format += because("it checks "+rule.words+", not %s", fix)
		args = append(args, value)
	}
	if words := schema.TypeWords(format, args...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// dateTexts are the texts that a rule of a list passes.
type dateTexts struct {
	// rule is the name of the rule, or "" when no rule of the list settles what they are.
	rule string
	// reads is the kind of date that the other rules read them as. It has DateText for a kind of
	// its own, which only today's date is compared with.
	reads form.Dates
	// what names them in a report.
	what string
	// mixed is whether they are of several kinds, so that no one fix is right for all.
	mixed bool
}

// dateText returns the texts that the first rule.Date, rule.DateTime, or rule.DateFormat of list
// passes. The other rules read a text by the layouts of a rule.DateFormat
// (validation/rule/date.go:137), wherever it is in the list.
//
//declscope:shared // rules.go calls it for each list of rules
func (c *check) dateText(list []ast.Expr) dateTexts {
	var texts dateTexts
	for _, e := range list {
		switch name, call := c.built(e); name {
		case "DateFormat":
			return dateLayoutTexts(c.pass.TypesInfo, call)
		case "Date", "DateTime":
			if texts.rule == "" {
				texts = dateTexts{rule: name, reads: dateRules[name].reads, what: map[string]string{"Date": "a day", "DateTime": "a moment"}[name]}
			}
		}
	}

	return texts
}

// dateBeside reports e, the rule of that name on a text, which takes no text that beside, a rule
// of the same list, passes: one is of a day, and the other of a moment. limit is what e
// compares the field with, as date has it, and held the kind that it holds.
func (c *check) dateBeside(name string, e ast.Expr, field, limit *form.Field, held form.Dates, beside dateTexts) {
	format, args := "rule.%s on %s.%s fails for every value that rule.%s passes", []any{name, c.form.Type, field.Path, beside.rule}
	switch {
	case name == "Date":
		format += ", since it refuses a time, which rule.DateTime needs"
	case name == "DateTime":
		format += ", since it needs a time, which rule.Date refuses"
	case limit == nil:
		format += ", since it can't compare %s with a day"
		args = append(args, beside.what)
	case limit.Path != "":
		format += ", since it can't compare %s with %s, %s"
		args = append(args, beside.what, limit.Path, article(limit.Type))
	default:
		fix := ""
		// The other half of a day or of a moment is what the fixes add or drop.
		if _, call := c.built(e); !beside.mixed && beside.reads&(form.DateCalendar|form.DateInstant) != 0 {
			fix = dateLimitFix(name, held, call.Args[0])
		}
		format += because("it can't compare %s with %s", fix)
		args = append(args, beside.what, article(limit.Type))
	}
	if words := schema.TypeWords(format, args...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// dateMidnights say how each rule compares a time.Time with a day, by the midnight that starts
// it or the one that ends it. A rule that takes only the midnight that starts the day, or
// refuses the rest of it, is another check. For rule.DateEquals, no one rule does it.
var dateMidnights = map[string]string{
	"After":         "use rule.AfterOrEqual with %s.AddDays(1).In(loc), the midnight that ends the day",
	"AfterOrEqual":  "write %s.In(loc), the midnight that starts the day",
	"Before":        "write %s.In(loc), the midnight that starts the day",
	"BeforeOrEqual": "use rule.Before with %s.AddDays(1).In(loc), the midnight that ends the day",
}

// dateFieldsFix says how a rule can compare field with limit, a field that holds another kind of
// date. It returns "" when limit holds no date, as held says, and when the user can't change
// both fields.
func (c *check) dateFieldsFix(held form.Dates, field, limit *form.Field) string {
	if held == 0 || !c.declares(field) || !c.declares(limit) {
		return ""
	}

	return "make both a date.Date, or both a time.Time"
}

// dateLimitFix says how the rule of that name can compare its field with limit, the value of a
// date.Date or a time.Time, as held says, when the field holds the other. It returns "" when
// no rule does.
func dateLimitFix(name string, held form.Dates, limit ast.Expr) string {
	code := types.ExprString(ast.Unparen(limit))
	if held == form.DateInstant {
		if strings.Contains(code, "…") {
			code = "at"
		}

		return "write date.Of(" + code + "), the day in its time zone"
	}
	if _, pointed := ast.Unparen(limit).(*ast.StarExpr); pointed || strings.Contains(code, "…") {
		code = "day"
	}
	if dateMidnights[name] == "" {
		return ""
	}

	return fmt.Sprintf(dateMidnights[name], code)
}

// dateLimit returns what a rule such as rule.After, given e, compares the
// field with: other, the field that e is known to point to, or the value of e,
// a field without a path. It returns nil when that isn't known, and when the
// rule refuses the value, as it does one of any type but the two
// (validation/rule/date.go:204).
//
//declscope:shared // rules.go calls it for the argument of a rule
func (c *check) dateLimit(e ast.Expr, other *form.Field) *form.Field {
	t := c.pass.TypesInfo.TypeOf(e)
	if value, held := form.DatesIn(t); held != 0 && types.Identical(value, t) {
		return &form.Field{Type: t}
	}

	return other
}

// dateLayoutSamples are written in a layout to see what its texts hold. The first is the
// framework's (validation/rule/date.go:178). The second has two digits for each number.
var dateLayoutSamples = []time.Time{
	time.Date(2006, time.February, 3, 16, 5, 6, 0, time.FixedZone("UTC", 60*60)),
	time.Date(2012, time.December, 23, 23, 45, 56, 0, time.FixedZone("UTC", 60*60)),
}

// dateLayoutTexts returns the texts that call, a rule.DateFormat, passes, or none when what the
// other rules read in them isn't known.
func dateLayoutTexts(info *types.Info, call *ast.CallExpr) dateTexts {
	texts := dateTexts{rule: "DateFormat"}
	var kinds []string
	for _, arg := range call.Args {
		value := info.Types[arg].Value
		if value == nil {
			return dateTexts{}
		}
		reads, what := dateLayoutKind(constant.StringVal(value))
		if what == "" {
			return dateTexts{}
		}
		texts.reads |= reads
		if !slices.Contains(kinds, what) {
			kinds = append(kinds, what)
		}
	}
	if len(kinds) == 0 {
		return dateTexts{}
	}
	texts.what, texts.mixed = strings.Join(kinds, " or "), len(kinds) > 1

	return texts
}

// dateLayoutKind mirrors layoutMoment (validation/rule/date.go:182): what kind of date the rules
// read in each text of a layout. It returns "" when that depends on the text, and for a layout
// without a date or a time, which argument.Layouts reports.
func dateLayoutKind(layout string) (reads form.Dates, what string) {
	if datelayout.Plain(layout) {
		return 0, ""
	}
	sample := dateLayoutSamples[0]
	t, err := time.Parse(layout, sample.Format(layout))
	if err != nil {
		return 0, ""
	}
	date := t.Format(time.DateOnly) == sample.Format(time.DateOnly)
	clock := t.Hour() == sample.Hour()
	_, offset := t.Zone()
	switch {
	case offset != 0 && date:
		return form.DateInstant, "a moment"
	case offset == 0 && !strings.Contains(layout, "MST") && date && !clock:
		return form.DateCalendar, "a day"
	}
	// The rules also read the text without the layout, as when that has a literal Z.
	for _, sample := range dateLayoutSamples {
		text := sample.Format(layout)
		_, day := time.Parse(time.DateOnly, text)
		_, moment := time.Parse(time.RFC3339, strings.ToUpper(text))
		if day == nil || moment == nil {
			return 0, ""
		}
	}
	switch {
	case offset != 0:
		return 0, "an offset without a whole date"
	case strings.Contains(layout, "MST"):
		return 0, "the name of a time zone"
	case date:
		return form.DateText, "a date and time without an offset"
	case clock && t.Year() == 0 && t.YearDay() == 1:
		return 0, "a time of day"
	}

	return 0, "text without a whole date"
}
