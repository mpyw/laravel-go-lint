// Package cron tells whether go.laravel.com/schedule accepts a task's five
// cron fields and its times of day, and why not, in the framework's words.
// It mirrors the validator of proof/LaravelGoLint/Schedule/Analyze.lean,
// which checks each field without building its set, as the framework's
// parseExpression (schedule/cron.go:38-151) would parse it.
package cron

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// A Kind is what a Problem gets wrong.
type Kind int

const (
	// Fields is an expression without five fields.
	Fields Kind = iota
	// Step is a field's step that isn't a whole number above zero.
	Step
	// Value is a field's value outside its range, or not a number.
	Value
	// Backward is a field's range whose low end is above its high end.
	Backward
	// Time is a time of day that time.Parse("15:04") refuses.
	Time
)

// A Problem is why the scheduler rejects a task's schedule.
type Problem struct {
	Kind Kind
	// Expr is the expression, for every Kind but Time.
	Expr string
	// Field is the field the problem is in, from 0 for the minute to 4 for
	// the day of the week, for Step, Value, and Backward.
	Field int
	// Text is the step, the value, the range, or the time.
	Text string
	// Hint is what hint.Add adds to the message, or "".
	Hint string
}

// The framework's words, which TestScheduleMessagesAreTheFrameworks reads
// from its source.
const (
	fieldsFormat   = "the cron expression %q needs five fields, such as */5 8-17 * * MON-FRI"
	cronFormat     = "the cron expression %q: %w"
	stepFormat     = "the %s step %q isn't a whole number above zero"
	valueFormat    = "the %s %q isn't from %d to %d"
	backwardFormat = "the %s range %q runs backward"
	timeFormat     = "the time %q isn't a time of day such as 13:00"
)

// Message is the problem in the framework's words.
func (p Problem) Message() string {
	f := fields[p.Field]
	var err error
	switch p.Kind {
	case Fields:
		return fmt.Sprintf(fieldsFormat, p.Expr)
	case Time:
		return fmt.Sprintf(timeFormat, p.Text)
	case Step:
		err = fmt.Errorf(stepFormat, f.name, p.Text)
	case Value:
		err = fmt.Errorf(valueFormat, f.name, p.Text, f.min, f.max)
	default:
		err = fmt.Errorf(backwardFormat, f.name, p.Text)
	}

	return fmt.Errorf(cronFormat, p.Expr, err).Error()
}

// field is a field of a cron expression (schedule/cron.go:22-34).
type field struct {
	name     string
	min, max int
	names    []string
}

var fields = [5]field{
	{name: "minute", min: 0, max: 59},
	{name: "hour", min: 0, max: 23},
	{name: "day of the month", min: 1, max: 31},
	{name: "month", min: 1, max: 12, names: []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}},
	{name: "day of the week", min: 0, max: 7, names: []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}},
}

// errPanics is a field whose parse panics: an item's low end plus its
// step passes math.MaxInt, so the framework's loop variable wraps negative
// and the next shift panics, before any later field's problem.
var errPanics = errors.New("the parse panics")

// value is the analyzer's value: a name, or a number from min to max.
func (f field) value(text string) (int, bool) {
	for i, name := range f.names {
		if strings.EqualFold(text, name) {
			return i + f.min, true
		}
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < f.min || n > f.max {
		return 0, false
	}

	return n, true
}

// low is the low end of an item's span, once its values are checked.
func (f field) low(span string) (int, *Problem) {
	if span == "*" {
		return f.min, nil
	}
	from, to, ranged := strings.Cut(span, "-")
	if !ranged {
		l, ok := f.value(span)
		if !ok {
			return 0, &Problem{Kind: Value, Text: span}
		}

		return l, nil
	}
	if from == "" {
		return 0, &Problem{Kind: Value, Hint: fmt.Sprintf("%q is read as a range without a start", span)}
	}
	l, ok := f.value(from)
	if !ok {
		return 0, &Problem{Kind: Value, Text: from}
	}
	h, ok := f.value(to)
	if !ok {
		return 0, &Problem{Kind: Value, Text: to}
	}
	if l > h {
		return 0, &Problem{Kind: Backward, Text: span, Hint: f.wrapped(from, to, l, h)}
	}

	return l, nil
}

// wrapped is the hint for the range from-to, of the values l and h, that runs backward: the
// two ranges that go on from the field's end to its start. The user may have swapped the
// ends instead, so it says what the two are for.
func (f field) wrapped(from, to string, l, h int) string {
	first, last, end := strconv.Itoa(f.min), strconv.Itoa(f.max), f.max
	if f.names != nil {
		// The day of the week goes to 7, which is Sunday again.
		end = f.min + len(f.names) - 1
		last = strconv.Itoa(end)
		if _, err := strconv.Atoi(from); err != nil {
			last = f.names[len(f.names)-1]
		}
		if _, err := strconv.Atoi(to); err != nil {
			first = f.names[0]
		}
	}
	if l < end {
		from += "-" + last
	}
	if h > f.min {
		to = first + "-" + to
	}

	return fmt.Sprintf("to go past %s, write %s,%s", last, from, to)
}

// item checks one item of a field's list: its step, then its span.
func (f field) item(item string) (*Problem, error) {
	span, stepText, stepped := strings.Cut(item, "/")
	step := 1
	if stepped {
		n, err := strconv.Atoi(stepText)
		if err != nil || n < 1 {
			return &Problem{Kind: Step, Text: stepText}, nil
		}
		step = n
	}
	l, p := f.low(span)
	if p != nil {
		if stepped && p.Kind == Backward {
			// The second range would start its steps again.
			p.Hint = ""
		}

		return p, nil
	}
	if step > math.MaxInt-l {
		return nil, errPanics
	}

	return nil, nil
}

// check checks the field at i: its items in order, up to the first that
// isn't ok. The day of the month leaves out its L items, as withoutLast
// does (schedule/cron.go:80-92).
func check(i int, part string) (*Problem, error) {
	if i == 2 {
		var kept []string
		for item := range strings.SplitSeq(part, ",") {
			if !strings.EqualFold(item, "L") {
				kept = append(kept, item)
			}
		}
		part = strings.Join(kept, ",")
		if part == "" {
			return nil, nil
		}
	}
	for item := range strings.SplitSeq(part, ",") {
		if p, err := fields[i].item(item); p != nil || err != nil {
			if p != nil {
				p.Field = i
			}

			return p, err
		}
	}

	return nil, nil
}

// Expression checks the five fields that the scheduler joins with spaces
// and parses (schedule/task.go:293-295), none of which holds a space. It
// returns the field that the problem is in, with the problem, or nil when
// the framework parses the fields. ok is false when the parse panics
// before any problem: the framework's message is then a runtime error,
// and not its words.
func Expression(texts [5]string) (at int, p *Problem, ok bool) {
	expr := strings.Join(texts[:], " ")
	for i, text := range texts {
		if text == "" {
			return i, &Problem{Kind: Fields, Expr: expr}, true
		}
	}
	for i, text := range texts {
		p, err := check(i, text)
		if err != nil {
			return 0, nil, false
		}
		if p != nil {
			p.Expr = expr
			if p.Kind == Backward && i < 3 && strings.Trim(strings.Join(texts[i+1:], ""), "*") != "" {
				// The end of 17-8 on MON is on Tuesday, which two ranges don't say.
				p.Hint = ""
			}

			return i, p, true
		}
	}

	return 0, nil, true
}

// monthDays are the days of each month, February's in a leap year.
var monthDays = [13]int{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// Never reports whether fields that the framework parses name no day that exists, such as
// February 30, and gives the first day of the month that they name. The day of the month
// and the month must both match (schedule/cron.go:163-170), unless the day of the week is
// restricted too: then either day will do, and every month has each day of the week. Every
// day of every month, February 29 included, falls on each day of the week in some year.
func Never(texts [5]string) (int, bool) {
	if texts[4] != "*" {
		return 0, false
	}
	first := 0
	for item := range strings.SplitSeq(texts[2], ",") {
		if strings.EqualFold(item, "L") {
			return 0, false
		}
		span, _, _ := strings.Cut(item, "/")
		// The framework parses the fields, so low finds no problem.
		if l, _ := fields[2].low(span); first == 0 || l < first {
			first = l
		}
	}
	for item := range strings.SplitSeq(texts[3], ",") {
		low, high, step := fields[3].span(item)
		for m := low; m <= high; m += step {
			if first <= monthDays[m] {
				return 0, false
			}
		}
	}

	return first, true
}

// span is the values that an item that the framework parses goes over
// (schedule/cron.go:111-146). The parse finds no step that passes the largest int from the
// low value.
func (f field) span(item string) (low, high, step int) {
	span, stepText, stepped := strings.Cut(item, "/")
	step = 1
	if stepped {
		step, _ = strconv.Atoi(stepText)
	}
	low, high = f.min, f.max
	switch from, to, ranged := strings.Cut(span, "-"); {
	case span == "*":
	case ranged:
		low, _ = f.value(from)
		high, _ = f.value(to)
	default:
		low, _ = f.value(span)
		if !stepped {
			high = low
		}
	}

	return low, high, step
}

// Values are the values that the field at i names, when the framework parses text.
func Values(i int, text string) []int {
	var named [60]bool
	for item := range strings.SplitSeq(text, ",") {
		low, high, step := fields[i].span(item)
		for v := low; v <= high; v += step {
			named[v] = true
			// A step may pass the largest int.
			if step > high-v {
				break
			}
		}
	}
	var out []int
	for v, ok := range named {
		if ok {
			out = append(out, v)
		}
	}

	return out
}

// Split is Cron's: the expression's five fields, or its problem
// (schedule/cron.go:70-77, schedule/frequencies.go:37-45).
func Split(expr string) ([5]string, *Problem) {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return [5]string{}, &Problem{Kind: Fields, Expr: expr}
	}

	return [5]string(parts), nil
}

// ParseTime is the framework's parseTime (schedule/task.go:377-384): the
// minutes after midnight of a time such as 13:00, or its problem.
func ParseTime(text string) (int, *Problem) {
	at, err := time.Parse("15:04", text)
	if err != nil {
		return 0, &Problem{Kind: Time, Text: text}
	}

	return at.Hour()*60 + at.Minute(), nil
}
