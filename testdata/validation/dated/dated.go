// Package dated holds the cases of the date rules, such as rule.Date and
// rule.After, on a field that never holds a date that the rule can read or
// compare, which they fail for every value. The framework says that the field
// must be a valid date, or a date after another, not that the types don't fit,
// so the wants are in our words. The oracle gives each case a request with a
// good value for every field: a rule with a want must fail all the same, and one
// without must pass. No rule here would fail for the dates themselves.
package dated

import (
	"errors"
	"net/netip"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a rule on one field.
type Case = func(r *web.Request) (validation.Errors, error)

type (
	// label is text.
	label string
	// day is another name of date.Date.
	day = date.Date
	// stamp and event are other types than time.Time.
	stamp time.Time
	event struct{ time.Time }
)

type place struct {
	ArrivesOn date.Date `json:"arrives_on"`
}

// trip is the form of the requests. Body gives its fields.
type trip struct {
	StartsOn  date.Date                       `json:"starts_on"`
	EndsOn    day                             `json:"ends_on"`
	Until     *date.Date                      `json:"until"`
	LeavesAt  time.Time                       `json:"leaves_at"`
	ReturnsAt time.Time                       `json:"returns_at"`
	Late      validation.Sometimes[time.Time] `json:"late"`
	Day       string                          `json:"day"`
	Moment    label                           `json:"moment"`
	Nights    int                             `json:"nights"`
	Home      place                           `json:"home"`
	Extra     any                             `json:"extra"`
	Stops     []date.Date                     `json:"stops"`
	Calls     []*time.Time                    `json:"calls"`
	Names     []string                        `json:"names"`
	Lists     [][]string                      `json:"lists"`
	Rooms     map[string]date.Date            `json:"rooms"`
}

// Body is the input of a request for a trip.
const Body = `{
	"starts_on": "2026-01-01", "ends_on": "2026-01-03", "until": "2026-01-03",
	"leaves_at": "2026-01-01T09:00:00Z", "returns_at": "2026-01-03T09:00:00Z", "late": "2026-01-03T10:00:00Z",
	"day": "2026-01-04", "moment": "2026-01-04T09:00:00Z", "nights": 2,
	"home": {"arrives_on": "2026-01-03"}, "extra": "2026-01-04",
	"stops": ["2026-01-02", "2026-01-03"], "calls": ["2026-01-02T09:00:00Z"],
	"names": ["2026-01-02"], "lists": [["2026-01-02"]], "rooms": {"a": "2026-01-02"}
}`

// plan is a form that is validated without a request, of types that no request
// gives a value.
type plan struct {
	Stamp   stamp
	Event   event
	Address netip.Addr
	Done    bool
	Count   int
	Raw     []byte
	Days    map[int]date.Date
	Home    place
	EndsOn  *date.Date
	At      time.Time
}

// linked has a time in a struct of another module.
type linked struct {
	Day  date.Date
	File storage.Metadata
}

// span is of dates of any kind.
type span[T any] struct {
	From T
	Till date.Date
}

var (
	// yes is a condition that the analyzer can't read.
	yes     = true
	starts  = date.Date{Year: 2026, Month: time.January, Day: 1}
	started = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
)

// sent returns the errors that a request's input has.
func sent(err error) (validation.Errors, error) {
	var input *web.InputError
	if errors.As(err, &input) {
		return input.Fields, nil
	}

	return nil, err
}

// refused returns no errors when the input has some, and otherwise one of its own.
func refused(errs validation.Errors, err error) (validation.Errors, error) {
	if err == nil && len(errs) == 0 {
		err = errors.New("the rule passes")
	}

	return nil, err
}

// Rules are the rules, and the ways to write one.
var Rules = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Date))) // want `rule\.Date on dated\.trip\.leaves_at fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.StartsOn, rule.DateTime))) // want `rule\.DateTime on dated\.trip\.starts_on fails for every value, since it checks a time\.Time or text, not date\.Date: use rule\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.StartsOn, rule.DateFormat("2006-01-02")))) // want `rule\.DateFormat on dated\.trip\.starts_on fails for every value, since the field is a date\.Date, not text: remove the rule$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.DateFormat(time.RFC3339)))) // want `rule\.DateFormat on dated\.trip\.leaves_at fails for every value, since the field is a time\.Time, not text: remove the rule$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.After(&f.LeavesAt)))) // want `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.AfterOrEqual(&f.LeavesAt)))) // want `rule\.AfterOrEqual on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Before(&f.EndsOn)))) // want `rule\.Before on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with ends_on, a date\.Date: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.BeforeOrEqual(&f.EndsOn)))) // want `rule\.BeforeOrEqual on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with ends_on, a date\.Date: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.DateEquals(&f.StartsOn)))) // want `rule\.DateEquals on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with starts_on, a date\.Date: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, Date))) // want `rule\.Date on dated\.trip\.leaves_at fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Date.Message("Wrong.")))) // want `rule\.Date on dated\.trip\.leaves_at fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.After(&f.LeavesAt).Message("Wrong.")))) // want `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Message(rule.After(&f.LeavesAt), "Wrong.")))) // want `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Required, rule.When(yes, rule.After(&f.LeavesAt))))) // want `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	// Both kinds of a rule with the right field pass.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.StartsOn, rule.Required, rule.Date)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Required, rule.DateTime)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.Required, rule.DateFormat("2006-01-02"))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Required, rule.After(&f.StartsOn), rule.AfterOrEqual(&f.StartsOn), rule.DateEquals(&f.Until))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Required, rule.Before(&f.ReturnsAt), rule.BeforeOrEqual(&f.ReturnsAt), rule.DateEquals(started))))
	},
}

// Fields are the fields that a rule is given to.
var Fields = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Until, rule.DateTime))) // want `rule\.DateTime on dated\.trip\.until fails for every value, since it checks a time\.Time or text, not date\.Date: use rule\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Late, rule.Date))) // want `rule\.Date on dated\.trip\.late fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Home.ArrivesOn, rule.After(&f.LeavesAt)))) // want `rule\.After on dated\.trip\.home\.arrives_on fails for every value, since it can't compare home\.arrives_on, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.Date))) // want `rule\.Date on dated\.trip\.nights fails for every value, since it checks a date\.Date or text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.DateTime))) // want `rule\.DateTime on dated\.trip\.nights fails for every value, since it checks a time\.Time or text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.DateFormat("2")))) // want `rule\.DateFormat on dated\.trip\.nights fails for every value, since it checks text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.After(&f.StartsOn)))) // want `rule\.After on dated\.trip\.nights fails for every value, since it checks a date\.Date, a time\.Time, or text, not int$`
	},
	// Text may be a date of either kind, and so may the value of an interface.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.Required, rule.Date, rule.After(&f.StartsOn), rule.After(starts))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Moment, rule.Required, rule.DateTime, rule.DateFormat(time.RFC3339), rule.After(&f.LeavesAt), rule.After(started))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Extra, rule.Required, rule.Date, rule.DateFormat("2006-01-02"), rule.After(&f.StartsOn))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Until, rule.Required, rule.Date), rule.Field(&f.Late, rule.Required, rule.DateTime)))
	},
}

// Limits are what a rule compares its field with.
var Limits = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.After(started)))) // want `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with a time\.Time: write date\.Of\(started\), the day in its time zone$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.BeforeOrEqual(time.Now().AddDate(500, 0, 0))))) // want `rule\.BeforeOrEqual on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with a time\.Time: write date\.Of\(time\.Now\(\)\.AddDate\(500, 0, 0\)\), the day in its time zone$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.ReturnsAt, rule.After(starts)))) // want `rule\.After on dated\.trip\.returns_at fails for every value, since it can't compare returns_at, a time\.Time, with a date\.Date: use rule\.AfterOrEqual with starts\.AddDays\(1\)\.In\(loc\), the midnight that ends the day$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.ReturnsAt, rule.AfterOrEqual(day{Year: 2026, Month: 1, Day: 1})))) // want `rule\.AfterOrEqual on dated\.trip\.returns_at fails for every value, since it can't compare returns_at, a time\.Time, with a date\.Date: write day\.In\(loc\), the midnight that starts the day$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Before(starts)))) // want `rule\.Before on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with a date\.Date: write starts\.In\(loc\), the midnight that starts the day$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.BeforeOrEqual(starts)))) // want `rule\.BeforeOrEqual on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with a date\.Date: use rule\.Before with starts\.AddDays\(1\)\.In\(loc\), the midnight that ends the day$`
	},
	// The day is two comparisons with a midnight, not one.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.DateEquals(starts)))) // want `rule\.DateEquals on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with a date\.Date$`
	},
	// The value of the field's kind. leaves_at is on the first day, at nine.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Required, rule.After(date.Of(started)))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return refused(sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.After(date.Of(started.AddDate(0, 0, 2)))))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Required, rule.AfterOrEqual(date.Of(started.AddDate(0, 0, 2))), rule.BeforeOrEqual(date.Of(started.AddDate(0, 0, 2))), rule.DateEquals(date.Of(started.AddDate(0, 0, 2))))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return refused(sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.AfterOrEqual(starts.AddDays(1).In(time.UTC))))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Required, rule.AfterOrEqual(starts.In(time.UTC)), rule.Before(starts.AddDays(1).In(time.UTC)))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return refused(sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Before(starts.In(time.UTC))))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Before(&f.Until)))) // want `rule\.Before on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with until, a date\.Date: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.StartsOn, rule.Before(&f.Late)))) // want `rule\.Before on dated\.trip\.starts_on fails for every value, since it can't compare starts_on, a date\.Date, with late, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.Before(&f.Home.ArrivesOn)))) // want `rule\.Before on dated\.trip\.leaves_at fails for every value, since it can't compare leaves_at, a time\.Time, with home\.arrives_on, a date\.Date: make both a date\.Date, or both a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.After(&f.Nights)))) // want `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with nights, an int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.After(&f.Nights)))) // want `rule\.After on dated\.trip\.day fails for every value, since it can't compare day, a string, with nights, an int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Before(&f.Stops)))) // want `rule\.Before on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with stops, a \[\]date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.EndsOn, rule.Required, rule.After(starts), rule.Before(&f.Day), rule.Before(&f.Extra))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.ReturnsAt, rule.Required, rule.After(started), rule.Before(&f.Moment), rule.Before(&f.Late))))
	},
}

// Texts are rules of one text, whose kind of date another rule of it settles.
var Texts = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.Date, rule.DateTime))) // want `rule\.DateTime on dated\.trip\.day fails for every value that rule\.Date passes, since it needs a time, which rule\.Date refuses$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Moment, rule.DateTime.Message("Wrong."), rule.Date))) // want `rule\.Date on dated\.trip\.moment fails for every value that rule\.DateTime passes, since it refuses a time, which rule\.DateTime needs$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.Date, rule.After(started)))) // want `rule\.After on dated\.trip\.day fails for every value that rule\.Date passes, since it can't compare a day with a time\.Time: write date\.Of\(started\), the day in its time zone$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.After(&f.LeavesAt), rule.Date))) // want `rule\.After on dated\.trip\.day fails for every value that rule\.Date passes, since it can't compare a day with leaves_at, a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Moment, rule.DateTime, rule.After(starts)))) // want `rule\.After on dated\.trip\.moment fails for every value that rule\.DateTime passes, since it can't compare a moment with a date\.Date: use rule\.AfterOrEqual with starts\.AddDays\(1\)\.In\(loc\), the midnight that ends the day$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Names, rule.Each(rule.Date, rule.Before(&f.ReturnsAt))))) // want `rule\.Before on dated\.trip\.names\.\* fails for every value that rule\.Date passes, since it can't compare a day with returns_at, a time\.Time$`
	},
	// The rules agree, or a text that passes both may exist.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.Required, rule.Date, rule.After(date.Of(started)), rule.After(&f.StartsOn), rule.AfterOrEqual(&f.Extra), rule.DateFormat("2006-01-02"))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Moment, rule.Required, rule.DateTime, rule.AfterOrEqual(starts.AddDays(1).In(time.UTC)), rule.After(&f.LeavesAt))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Moment, rule.Required, rule.When(yes, rule.DateTime), rule.When(!yes, rule.Date))))
	},
}

// noted is a form of a text alone, and of a day to compare it with.
type noted struct {
	At    string
	Until date.Date
}

// Layouts are rules of one text that a rule.DateFormat passes. The other rules read it by the
// layouts of that one.
var Layouts = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "10:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("15:04"), rule.After(starts))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a time of day with a date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "10:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.Before(started), rule.DateFormat("15:04", "15:04:05"))) // want `^rule\.Before on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a time of day with a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "03/01/2026"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("02/01/2006"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a day with a time\.Time: write date\.Of\(started\), the day in its time zone$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.Date, rule.DateFormat("2006-01-02"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a day with a time\.Time: write date\.Of\(started\), the day in its time zone$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03T10:00+01:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02T15:04Z07:00"), rule.After(starts))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a moment with a date\.Date: use rule\.AfterOrEqual with starts\.AddDays\(1\)\.In\(loc\), the midnight that ends the day$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03T10:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02T15:04"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a date and time without an offset with a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01"), rule.AfterOrEqual(starts))) // want `^rule\.AfterOrEqual on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare text without a whole date with a date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "Sat, 03 Jan 2026 10:00:00 UTC"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat(time.RFC1123), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare the name of a time zone with a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "10:00 +0100"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("15:04 -0700"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare an offset without a whole date with a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "10:00", Until: starts}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("15:04"), rule.Before(&f.Until))) // want `^rule\.Before on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a time of day with Until, a date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "10:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("15:04"), rule.AfterToday)) // want `^rule\.AfterToday on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a time of day with a day$`
	},
	// The texts are of two kinds, so what makes one comparable doesn't help the other.
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "10:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("15:04", "2006-01-02", "02/01/2006"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a time of day or a day with a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02", "15:04"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a day or a time of day with a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "03/01/2026"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02", "02/01/2006"), rule.After(started))) // want `^rule\.After on dated\.noted\.At fails for every value that rule\.DateFormat passes, since it can't compare a day with a time\.Time: write date\.Of\(started\), the day in its time zone$`
	},
	// The rules agree, or one of the layouts does.
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "03/01/2026"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("02/01/2006"), rule.After(date.Of(started))))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03T10:00+01:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02T15:04Z07:00"), rule.AfterOrEqual(starts.AddDays(1).In(time.UTC))))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("15:04", "2006-01-02"), rule.After(starts)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03T10:00:00Z"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02T15:04:05Z"), rule.After(started)))
	},
}

// Elements are lists of dates, and the rules of their elements.
var Elements = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.Date))) // want `rule\.Date on dated\.trip\.stops fails for every value, since it checks a date\.Date or text, not \[\]date\.Date: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.After(&f.StartsOn)))) // want `rule\.After on dated\.trip\.stops fails for every value, since it checks a date\.Date, a time\.Time, or text, not \[\]date\.Date: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Calls, rule.DateTime))) // want `rule\.DateTime on dated\.trip\.calls fails for every value, since it checks a time\.Time or text, not \[\]\*time\.Time: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Names, rule.DateFormat("2006-01-02")))) // want `rule\.DateFormat on dated\.trip\.names fails for every value, since it checks text, not \[\]string: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Rooms, rule.Date))) // want `rule\.Date on dated\.trip\.rooms fails for every value, since it checks a date\.Date or text, not map\[string\]date\.Date: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Lists, rule.Each(rule.Date)))) // want `rule\.Date on dated\.trip\.lists\.\* fails for every value, since it checks a date\.Date or text, not \[\]string: put it in rule\.Each$`
	},
	// The fix isn't named: the rule fails for the elements too.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Calls, rule.Date))) // want `rule\.Date on dated\.trip\.calls fails for every value, since it checks a date\.Date or text, not \[\]\*time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.After(&f.LeavesAt)))) // want `rule\.After on dated\.trip\.stops fails for every value, since it checks a date\.Date, a time\.Time, or text, not \[\]date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Lists, rule.Date))) // want `rule\.Date on dated\.trip\.lists fails for every value, since it checks a date\.Date or text, not \[\]\[\]string$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Calls, rule.Each(rule.Date)))) // want `rule\.Date on dated\.trip\.calls\.\* fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.Each(rule.After(&f.LeavesAt))))) // want `rule\.After on dated\.trip\.stops\.\* fails for every value, since it can't compare stops\.\*, a date\.Date, with leaves_at, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	// The fix of each.
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.Required, rule.Each(rule.Required, rule.Date, rule.After(&f.StartsOn)))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Calls, rule.Required, rule.Each(rule.Required, rule.DateTime))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Names, rule.Required, rule.Each(rule.Required, rule.DateFormat("2006-01-02")))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Rooms, rule.Required, rule.Each(rule.Required, rule.Date))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Lists, rule.Required, rule.Each(rule.Each(rule.Required, rule.Date)))))
	},
}

// Direct are forms that are validated without a request.
var Direct = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := plan{Stamp: stamp(started)}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Stamp, rule.DateTime)) // want `rule\.DateTime on dated\.plan\.Stamp fails for every value, since it checks a time\.Time or text, not dated\.stamp$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{Event: event{started}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Event, rule.DateTime)) // want `rule\.DateTime on dated\.plan\.Event fails for every value, since it checks a time\.Time or text, not dated\.event$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{Address: netip.IPv6Unspecified()}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Address, rule.Date)) // want `rule\.Date on dated\.plan\.Address fails for every value, since it checks a date\.Date or text, not netip\.Addr$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f plan
		return validation.Validate(r.Context(), &f, rule.Field(&f.Done, rule.Date)) // want `rule\.Date on dated\.plan\.Done fails for every value, since it checks a date\.Date or text, not bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f plan
		return validation.Validate(r.Context(), &f, rule.Field(&f.Count, rule.Date)) // want `rule\.Date on dated\.plan\.Count fails for every value, since it checks a date\.Date or text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{Raw: []byte("2026-01-01")}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Raw, rule.Date)) // want `rule\.Date on dated\.plan\.Raw fails for every value, since it checks a date\.Date or text, not \[\]uint8$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{Days: map[int]date.Date{1: starts}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Days, rule.Date)) // want `rule\.Date on dated\.plan\.Days fails for every value, since it checks a date\.Date or text, not map\[int\]date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{Home: place{ArrivesOn: starts}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Home, rule.Date)) // want `rule\.Date on dated\.plan\.Home fails for every value, since it checks a date\.Date or text, not dated\.place$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{EndsOn: &starts, At: started.AddDate(0, 0, -1)}
		return validation.Validate(r.Context(), &f, rule.Field(&f.EndsOn, rule.After(&f.At))) // want `rule\.After on dated\.plan\.EndsOn fails for every value, since it can't compare EndsOn, a date\.Date, with At, a time\.Time: make both a date\.Date, or both a time\.Time$`
	},
	// The user can't change one of the two fields.
	func(r *web.Request) (validation.Errors, error) {
		f := linked{Day: starts, File: storage.Metadata{LastModified: started.AddDate(0, 0, -1)}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Day, rule.After(&f.File.LastModified))) // want `rule\.After on dated\.linked\.Day fails for every value, since it can't compare Day, a date\.Date, with File\.LastModified, a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := linked{Day: starts, File: storage.Metadata{LastModified: started.AddDate(0, 0, -1)}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.File.LastModified, rule.Before(&f.Day))) // want `rule\.Before on dated\.linked\.File\.LastModified fails for every value, since it can't compare File\.LastModified, a time\.Time, with Day, a date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := span[time.Time]{From: started.AddDate(0, 0, -1), Till: starts}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Till, rule.After(&f.From))) // want `rule\.After on dated\.span\[time\.Time\]\.Till fails for every value, since it can't compare Till, a date\.Date, with From, a time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := plan{EndsOn: &starts, At: started}
		return validation.Validate(r.Context(), &f, rule.Field(&f.EndsOn, rule.Required, rule.Date), rule.Field(&f.At, rule.Required, rule.DateTime))
	},
}

// Skipped are rules of fields that have no value, which the framework doesn't
// check. The value that comes one day fails.
var Skipped = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f plan
		return validation.Validate(r.Context(), &f, rule.Field(&f.EndsOn, rule.DateTime)) // want `rule\.DateTime on dated\.plan\.EndsOn fails for every value, since it checks a time\.Time or text, not date\.Date: use rule\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f plan
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.Date)) // want `rule\.Date on dated\.plan\.At fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
	},
}

// Today are the rules that compare a date with today's. They take both kinds.
// One that reads a date asks for the application's clock.
var Today = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.AfterToday))) // want `rule\.AfterToday on dated\.trip\.nights fails for every value, since it checks a date\.Date, a time\.Time, or text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.TodayOrAfter))) // want `rule\.TodayOrAfter on dated\.trip\.nights fails for every value, since it checks a date\.Date, a time\.Time, or text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Nights, rule.BeforeToday))) // want `rule\.BeforeToday on dated\.trip\.nights fails for every value, since it checks a date\.Date, a time\.Time, or text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.TodayOrBefore))) // want `rule\.TodayOrBefore on dated\.trip\.stops fails for every value, since it checks a date\.Date, a time\.Time, or text, not \[\]date\.Date: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.StartsOn, rule.AfterToday)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.LeavesAt, rule.TodayOrAfter)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Day, rule.BeforeToday)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f trip
		return sent(r.ValidateInto(&f, rule.Field(&f.Stops, rule.Each(rule.TodayOrBefore))))
	},
	// Today's date is compared with one that has a time and no offset too.
	func(r *web.Request) (validation.Errors, error) {
		f := noted{At: "2026-01-03T10:00"}
		return validation.Validate(r.Context(), &f, rule.Field(&f.At, rule.DateFormat("2006-01-02T15:04"), rule.AfterToday))
	},
}

// later gives values that the framework refuses when the rule is built. A value
// of the wrong type is only that.
func later() {
	var f trip
	_ = validation.For(&f,
		rule.Field(&f.EndsOn, rule.After(stamp(started))), // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not dated\.stamp$`
		rule.Field(&f.EndsOn, rule.After(time.Time{})),    // want `rule\.after requires a non-zero time\.Time \(pass &f\.Field to compare against another field\)$` `rule\.After on dated\.trip\.ends_on fails for every value, since it can't compare ends_on, a date\.Date, with a time\.Time: write date\.Of\(time\.Time\{\}\), the day in its time zone$`
	)
}

// queried is a form of a query string.
func queried(r *web.Request) error {
	var f trip

	return r.QueryInto(&f, rule.Field(&f.LeavesAt, rule.Date)) // want `rule\.Date on dated\.trip\.leaves_at fails for every value, since it checks a date\.Date or text, not time\.Time: use rule\.DateTime$`
}
