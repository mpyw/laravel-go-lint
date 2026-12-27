package dated

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	own "example.com/app/validation/own/rule"
	"example.com/app/validation/shared"
)

// looped points to itself, so the framework never gets out of it.
type looped *looped

type rare struct {
	StartsOn date.Date
	LeavesAt time.Time
	Extra    any
	Text     string
	Items    []any
	Loop     looped
	Boxes    []shared.Page[struct{ ID int }]
}

var (
	isDate     = rule.Date
	after      = rule.After
	some   any = started
)

// typed has a field whose type isn't known.
func typed[T ~struct{ Year int }]() validation.Rules {
	var f struct{ At T }

	return validation.For(&f, rule.Field(&f.At, rule.Date))
}

// given compares a field with a value whose type isn't known.
func given[T any](f *rare, limit T) validation.Rules {
	return validation.For(f, rule.Field(&f.StartsOn, rule.After(limit)))
}

// Unsure are calls that the analyzer leaves alone. In most of them the rule
// fails for every value. The oracle doesn't run them, and must not: one never
// returns.
func Unsure(f *rare) []validation.Rules {
	leaves := &f.LeavesAt

	return []validation.Rules{
		// The type isn't known.
		validation.For(f, rule.Field(&f.Extra, rule.Date)),
		validation.For(f, rule.Field(&f.Items, rule.Each(rule.Date))),
		validation.For(f, rule.Field(&f.Loop, rule.Date)),
		typed[struct{ Year int }](),
		// Its text isn't.
		validation.For(f, rule.Field(&f.Boxes, rule.Date)),
		// The field isn't.
		validation.For(f, rule.Field(leaves, rule.Date)),
		// What the rule compares it with isn't.
		validation.For(f, rule.Field(&f.StartsOn, rule.After(leaves))),
		validation.For(f, rule.Field(&f.StartsOn, rule.After(&f.Extra))),
		validation.For(f, rule.Field(&f.StartsOn, rule.After(some))),
		given(f, started),
		// The rule that settles the kind of date is on a condition, or reads other layouts.
		validation.For(f, rule.Field(&f.Text, rule.When(true, rule.Date), rule.After(started))),
		validation.For(f, rule.Field(&f.Text, rule.Date, rule.DateFormat("2006-01-02"), rule.After(started))),
		// The rule isn't written in the call.
		validation.For(f, rule.Field(&f.LeavesAt, isDate)),
		validation.For(f, rule.Field(&f.StartsOn, after(&f.LeavesAt))),
		// It isn't the framework's.
		validation.For(f, rule.Field(&f.StartsOn, own.After(&f.LeavesAt))),
		// The framework never gets it.
		validation.For(f, rule.Field(&f.LeavesAt, rule.When(false, rule.Date))),
		// It reads no date.
		validation.For(f, rule.Field(&f.LeavesAt, rule.Required, rule.Confirmed)),
	}
}
