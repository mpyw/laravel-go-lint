// Package selfsame holds the cases of the rules that compare a field with
// itself, which fail for every value, or for none. The framework says that the
// two fields must match, or differ, not that they are one, so the wants are in
// our words. The oracle gives each case a request with a value in every field: a
// rule whose want says that it fails must fail, one whose want says that it
// never fails must pass, and one without a want must pass.
package selfsame

import (
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a rule on one field.
type Case = func(r *web.Request) (validation.Errors, error)

type post struct {
	Password string    `json:"password"`
	Confirm  string    `json:"confirm"`
	Low      int       `json:"low"`
	High     int       `json:"high"`
	Tags     []string  `json:"tags"`
	Active   bool      `json:"active"`
	At       time.Time `json:"at"`
	Due      date.Date `json:"due"`
}

// made returns a form with a value in every field.
func made() post {
	return post{
		Password: "secret", Confirm: "secret", Low: 1, High: 2, Tags: []string{"a"}, Active: true,
		At: time.Now(), Due: date.Date{Year: 2026, Month: 1, Day: 2},
	}
}

// Fails are the comparisons that fail for every value.
var Fails = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Different(&f.Password))) // want `^rule\.Different on selfsame\.post\.password fails for every value, since it compares the field with itself: give it a pointer to the other field$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Low, GT(&f.Low))) // want `^rule\.GT on selfsame\.post\.low fails for every value, since it compares the field with itself`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Tags, rule.Message(rule.LT(&f.Tags), "No."))) // want `^rule\.LT on selfsame\.post\.tags fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.GT(&f.Active))) // want `^rule\.GT on selfsame\.post\.active fails for every value: it needs a size, and bool has none$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.LTE(&f.Active))) // want `^rule\.LTE on selfsame\.post\.active fails for every value: it needs a size, and bool has none$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.At, rule.After(&f.At))) // want `^rule\.After on selfsame\.post\.at fails for every value, since it compares the field with itself`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Before(&f.Password).Message("No."))) // want `^rule\.Before on selfsame\.post\.password fails for every value, since it compares the field with itself`
	},
}

// Dateless is a comparison of dates on a field that has none, which the words of
// a date rule say more of.
var Dateless = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.After(&f.Active))) // want `^rule\.After on selfsame\.post\.active fails for every value: it checks a date\.Date, a time\.Time, or text, not bool$`
	},
}

// Never are the comparisons that fail for no value.
var Never = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Same(&f.Password))) // want `^rule\.Same on selfsame\.post\.password never fails, since it compares the field with itself: give it a pointer to the other field$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Low, rule.GTE(&f.Low))) // want `^rule\.GTE on selfsame\.post\.low never fails`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Tags, rule.LTE(&f.Tags))) // want `^rule\.LTE on selfsame\.post\.tags never fails`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.At, rule.AfterOrEqual(&f.At))) // want `^rule\.AfterOrEqual on selfsame\.post\.at never fails`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Due, rule.BeforeOrEqual(&f.Due), rule.DateEquals(&f.Due))) // want `^rule\.BeforeOrEqual on selfsame\.post\.due never fails` `^rule\.DateEquals on selfsame\.post\.due never fails`
	},
}

type ratio struct {
	Ratio float64 `json:"ratio"`
}

// NotFinite are comparisons on a NaN or an infinity that the application sets
// itself. No request gives one. A NaN isn't equal to itself, and neither has a size
// that rule.GTE reads, so each case does the opposite of what its want says of every
// other value.
var NotFinite = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := ratio{math.NaN()}
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Ratio, rule.Same(&f.Ratio))) // want `^rule\.Same on selfsame\.ratio\.ratio never fails`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := ratio{math.NaN()}
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Ratio, rule.Different(&f.Ratio))) // want `^rule\.Different on selfsame\.ratio\.ratio fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := ratio{math.NaN()}
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Ratio, rule.GTE(&f.Ratio))) // want `^rule\.GTE on selfsame\.ratio\.ratio never fails`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := ratio{math.Inf(1)}
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Ratio, rule.LTE(&f.Ratio))) // want `^rule\.LTE on selfsame\.ratio\.ratio never fails`
	},
}

// Bound binds a request to the form of NotFinite.
func Bound(r *web.Request) error {
	var f ratio

	return r.BindInto(&f)
}

// Passing compare a field with another, or with each of its own items.
var Passing = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Password, rule.Same(&f.Confirm)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Low, rule.LT(&f.High), rule.LTE(&f.High)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		// Each item is compared with the list, which no item is.
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.Each(rule.Different(&f.Tags))))
	},
}
