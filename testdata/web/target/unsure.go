package target

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func bindOf[T any](r *web.Request, form T) {
	_ = r.BindInto(form)
	_ = r.ValidateInto(form)
	_ = r.ValidateInto(&form)
	_ = r.ValidateInto([]T{form})
	_, _ = r.Validate[T]()
}

func wrong() (Form, validation.FieldRules) { return Form{}, nil }

func bound(r *web.Request) (*web.Request, Form) { return r, Form{} }

// Unsure are calls that the analyzer leaves alone. The framework panics on each.
// The oracle doesn't run them.
var Unsure = []func(r *web.Request){
	// What the interface holds isn't known.
	func(r *web.Request) {
		var form any = Form{}
		_ = r.BindInto(form)
	},
	func(r *web.Request) { _ = r.ValidateInto(any(nil)) },
	// Nor is what the type parameter stands for.
	func(r *web.Request) { bindOf(r, Form{}) },
	// Nor whether the pointer is nil.
	func(r *web.Request) {
		var form *Form
		_ = r.ValidateInto(form)
	},
	// The arguments are one call of several results.
	func(r *web.Request) { _ = r.ValidateInto(wrong()) },
	func(r *web.Request) { _ = (*web.Request).BindInto(bound(r)) },
	// The words would name a type whose text isn't known.
	func(r *web.Request) {
		type row struct{ ID int }
		_ = r.BindInto(validation.Sometimes[row]{})
	},
	// The call doesn't name the function.
	func(r *web.Request) {
		bind := r.BindInto
		_ = bind(Form{})
	},
	// A call that validates without a request has words of its own.
	func(*web.Request) { _, _ = validation.Validate(context.Background(), (*Form)(nil)) },
}
