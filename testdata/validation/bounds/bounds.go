// Package bounds holds the cases of the rules whose constant arguments let no
// value pass. The framework says that the value must be between the two, or the
// like, so the wants are in our words. The oracle runs each case with a value in
// every field: a rule with a want must fail, and one without must pass.
package bounds

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a rule on one field.
type Case = func(r *web.Request) (validation.Errors, error)

const (
	least = 10
	most  = 1
)

type post struct {
	Age      int     `json:"age"`
	Ratio    float32 `json:"ratio"`
	Code     string  `json:"code"`
	ID       string  `json:"id"`
	Password string  `json:"password"`
}

// made returns a form with a value in every field.
func made() post {
	return post{Age: 6, Ratio: 1, Code: "1234", ID: "9b2f7f0e-2f4c-4c1a-8a57-0c1f4b9d2e11", Password: "abcdefgh"}
}

// Never are the rules that no value passes.
var Never = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Between(least, most))) // want `^rule\.Between fails for every value, since its min, 10, is more than its max, 1: swap them$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Between(8, 0))) // want `^rule\.Between fails for every value, since its min, 8, is more than its max, 0$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Between(-1, -10))) // want `^rule\.Between fails for every value, since its min, -1, is more than its max, -10$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Ratio, rule.Between(2, 0.5))) // want `^rule\.Between fails for every value, since its min, 2, is more than its max, 0\.5: swap them$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, rule.DecimalBetween(2, 0))) // want `^rule\.DecimalBetween fails for every value, since its min, 2, is more than its max, 0$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, DigitsBetween(6, 4))) // want `^rule\.DigitsBetween fails for every value, since its min, 6, is more than its max, 4: swap them$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, rule.DigitsBetween(0, 0))) // want `^rule\.DigitsBetween fails for every value, since it takes at least one digit$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, rule.DecimalBetween(3, 1))) // want `^rule\.DecimalBetween fails for every value, since its min, 3, is more than its max, 1: swap them$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.DecimalBetween(-2, -1))) // want `^rule\.DecimalBetween fails for every value, since no number has fewer than zero decimal places$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, rule.Digits(0))) // want `^rule\.Digits fails for every value, since it takes at least one digit$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, rule.MaxDigits(-1))) // want `^rule\.MaxDigits fails for every value, since it takes at least one digit$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Decimal(-1))) // want `^rule\.Decimal fails for every value, since no number has fewer than zero decimal places$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.MultipleOf(0.0))) // want `^rule\.MultipleOf fails for every value, since no number is a multiple of 0$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.ID, rule.UUIDVersion(16))) // want `^rule\.UUIDVersion fails for every value, since the version of a UUID is from 0 to 15$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.ID, rule.UUIDVersion(-1))) // want `^rule\.UUIDVersion fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Password.Min(12).Symbols().Max(8))) // want `^rule\.Password fails for every value, since it needs at least 12 characters, and Max allows 8: raise Max to 12 or more$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Message(rule.Password.Max(6), "No."))) // want `^rule\.Password fails for every value, since it needs at least 8 characters, and Max allows 6: raise Max to 8 or more$`
	},
}

// Passing are the same rules with arguments that some value passes.
var Passing = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Between(most, least), rule.Between(6, 6), rule.MultipleOf(2), rule.Decimal(0)),
			rule.Field(&f.Ratio, rule.Between[float32](1.00000001, 1)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Code, rule.DigitsBetween(0, 4), rule.DecimalBetween(0, 0), rule.Digits(4), rule.MaxDigits(4)),
			rule.Field(&f.ID, rule.UUIDVersion(4)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Password.Max(8), rule.Password.Min(-1).Max(10), rule.Password.Min(12).Max(0).Max(0).Min(4), rule.Password.Max(3).Max(20), rule.Password.Min(12).Min(4).Max(8)))
	},
	// The fixes of the reports on a password.
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Password = "abcdefgh-ijk"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Password, rule.Password.Min(12).Symbols().Max(12), rule.Message(rule.Password.Max(12), "No.")))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Age = -5
		return validation.Validate(r.Context(), &f, rule.Field(&f.Age, rule.Between(-10, -1)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Password = "abcd"
		return validation.Validate(r.Context(), &f, rule.Field(&f.Password, rule.Password.Max(6).Min(4)))
	},
}
