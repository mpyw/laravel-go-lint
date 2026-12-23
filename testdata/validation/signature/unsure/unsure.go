// Package unsure holds calls that the analyzer leaves alone. The framework
// panics on most of them. The oracle doesn't run them, and must not: the walk
// of a tree ends the process.
package unsure

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Barred embeds a struct with an Authorize method.
type Barred struct {
	shared.Gate
}

// Rules gives another type than validation.Rules.
func (*Barred) Rules() []validation.Rule { return nil }

func validate(form *shared.Listed, rules ...validation.FieldRules) {
	_, _ = validation.Validate(ctx, form, rules...)
}

func validateParcel(form *shared.Parcel, rules ...validation.FieldRules) {
	_, _ = validation.Validate(ctx, form, rules...)
}

func validateOf[T any](r *web.Request) {
	_, _ = r.Validate[shared.Filter[T]]()
}

// Unsure are the calls.
var Unsure = []func(r *web.Request){
	// The list of rules may be empty.
	func(*web.Request) { validate(&shared.Listed{}) },
	func(*web.Request) { validateParcel(&shared.Parcel{}) },

	// The words name the type parameter, or a type whose text isn't known.
	func(r *web.Request) { validateOf[int](r) },
	func(r *web.Request) {
		type row struct{ ID int }
		_, _ = r.Validate[shared.Filter[row]]()
	},

	// The form isn't read.
	func(*web.Request) {
		_, _ = validation.Validator{}.Validate(ctx, validation.Input{Target: &shared.Listed{}})
	},

	// The request is authorized by the embedded struct, which the analyzer
	// doesn't follow.
	func(r *web.Request) { _, _ = r.Validate[Barred]() },
	// Nor does it tell a field from a method that it can't read.
	func(r *web.Request) { _, _ = r.Validate[shared.Permitted]() },

	// The framework walks the tree until the stack overflows, before it reads
	// the method.
	func(r *web.Request) { _, _ = r.Validate[shared.Branch]() },
}
