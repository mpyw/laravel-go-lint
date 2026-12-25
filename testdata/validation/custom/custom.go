// Package custom holds the cases of a form's own rules whose Implicit or Bail
// method validation never calls, since it has a pointer receiver and the rule is
// a value, or another signature. The framework says nothing, so the wants are in
// our words. The oracle runs each case: it must fail only as its rules do
// without the method that the want names.
package custom

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a form's own rules on one field.
type Case = func(r *web.Request) (validation.Errors, error)

type post struct {
	Terms string `json:"terms"`
}

// failing is a rule that always fails.
type failing struct{}

func (failing) Validate(_ context.Context, f validation.Field) error { return f.Fail("No.") }

// other always fails too, with another message, since validation gives each once.
type other struct{}

func (other) Validate(_ context.Context, f validation.Field) error { return f.Fail("Other.") }

type agree struct{ failing }

func (*agree) Implicit() bool { return true }

type stop struct{ failing }

func (*stop) Bail() bool { return true }

type wrong struct{ failing }

func (wrong) Implicit() error { return nil }

type flag bool

type named struct{ failing }

func (named) Bail() flag { return true }

type pair struct{ failing }

func (*pair) Implicit() (bool, error) { return true, nil }

// checked shadows the Implicit of the rule that it embeds.
type checked struct{ rule.Check }

func (*checked) Implicit() bool { return true }

type both struct{ failing }

func (both) Implicit() (bool, error) { return true, nil }

type builder struct{ failing }

func (b builder) Implicit() validation.Rule { return b }

func (b builder) Bail(bool) builder { return b }

type configured struct{ failing }

func (configured) Implicit(bool) error { return nil }

type implicit struct{ failing }

func (implicit) Implicit() bool { return true }

type bailing struct{ failing }

func (bailing) Bail() bool { return true }

type wrapper struct{ implicit }

type generic[T any] struct{ failing }

func (*generic[T]) Implicit() bool { return true }

// made returns a form whose field is blank, or holds value.
func made() post { return post{} }

// Unseen are the rules whose method validation never calls.
var Unseen = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, agree{})) // want `^validation never calls the Implicit method of custom\.agree, since it has a pointer receiver and the rule is a value, so the rule is skipped on a blank field: give a pointer to the rule$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms,
				stop{}, // want `^validation never calls the Bail method of custom\.stop, since it has a pointer receiver and the rule is a value, so the other rules still run after a failure: give a pointer to the rule$`
				other{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, wrong{})) // want `^validation never calls the Implicit method of custom\.wrong, since it has another signature, so the rule is skipped on a blank field: declare it as Implicit\(\) bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms,
				named{}, // want `^validation never calls the Bail method of custom\.named, since it has another signature, so the other rules still run after a failure: declare it as Bail\(\) bool$`
				other{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, &both{})) // want `^validation never calls the Implicit method of custom\.both, since it has another signature, so the rule is skipped on a blank field: declare it as Implicit\(\) bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, rule.When(true, rule.Message(agree{}, "Accept.")))) // want `Implicit method of custom\.agree`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, generic[int]{})) // want `Implicit method of custom\.generic\[int\]`
	},
}

// Seen are the rules whose methods validation calls.
var Seen = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, &agree{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, implicit{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, bailing{}, other{}, failing{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, wrapper{}, other{}))
	},
}
